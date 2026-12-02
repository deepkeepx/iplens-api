// Copyright 2026 DeepkeepX.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
	"github.com/oschwald/maxminddb-golang"
)

// ApiResponse represents the standard HTTP JSON response structure.
type ApiResponse struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Msg     string `json:"msg"`
	Success bool   `json:"success"`
}

// Result represents the complete geolocation data returned to the client.
type Result struct {
	IP           string `json:"ip"`
	Country      string `json:"country"`
	CountryCode  string `json:"country_code"` // ISO 3166-1 alpha-2 country code
	Province     string `json:"province"`
	ProvinceCode string `json:"province_code"`
	City         string `json:"city"`
	CityCode     string `json:"city_code"`
	District     string `json:"district"`
	DistrictCode string `json:"district_code"`
	Address      string `json:"address"`
	PostalCode   string `json:"postal_code"`
	
	ISP          string `json:"isp"`
	NetworkType  string `json:"network_type"`
	Region       string `json:"region,omitempty"` // Raw region string from ip2region
}

// Region corresponds to the tree structure in regionCN.json.
type Region struct {
	Level      string   `json:"level"`
	Name       string   `json:"name"`
	Code       string   `json:"code"`
	PostalCode string   `json:"postal_code"`
	Children   []Region `json:"children"`
}

// RegionInfo represents the flattened detailed information including postal codes.
type RegionInfo struct {
	Province       string
	ProvinceCode   string
	ProvincePostal string

	City       string
	CityCode   string
	CityPostal string

	District       string
	DistrictCode   string
	DistrictPostal string
}

var (
	v4Searcher  *xdb.Searcher
	v6Searcher  *xdb.Searcher
	geocnReader *maxminddb.Reader
	regionMap   = make(map[string]RegionInfo)
)

// Mapping of common countries' Chinese names to ISO codes (used as ip2region fallback).
var countryCodeMap = map[string]string{
	"中国": "CN", "美国": "US", "日本": "JP", "韩国": "KR", "俄罗斯": "RU", 
	"英国": "GB", "法国": "FR", "德国": "DE", "意大利": "IT", "西班牙": "ES",
	"加拿大": "CA", "澳大利亚": "AU", "新西兰": "NZ", "新加坡": "SG", "马来西亚": "MY",
	"泰国": "TH", "越南": "VN", "印度": "IN", "印度尼西亚": "ID", "菲律宾": "PH",
	"荷兰": "NL", "瑞士": "CH", "瑞典": "SE", "巴西": "BR", "阿根廷": "AR",
	"南非": "ZA", "埃及": "EG", "土耳其": "TR", "阿联酋": "AE", "沙特阿拉伯": "SA",
	"台湾": "TW", "香港": "HK", "澳门": "MO",
}

func loadXdb(path string, version *xdb.Version) (*xdb.Searcher, error) {
	buf, err := xdb.LoadContentFromFile(path)
	if err != nil {
		return nil, err
	}
	return xdb.NewWithBuffer(version, buf)
}

// loadRegionJson reads and parses regionCN.json, flattens the structure, and builds a detailed dictionary.
func loadRegionJson(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var regions []Region
	if err := json.Unmarshal(data, &regions); err != nil {
		return err
	}

	var buildMap func(items []Region, pProv, pProvCode, pProvPostal, pCity, pCityCode, pCityPostal string)
	buildMap = func(items []Region, pProv, pProvCode, pProvPostal, pCity, pCityCode, pCityPostal string) {
		for _, item := range items {
			prov := pProv
			provCode := pProvCode
			provPostal := pProvPostal

			city := pCity
			cityCode := pCityCode
			cityPostal := pCityPostal

			dist := ""
			distCode := ""
			distPostal := ""

			switch item.Level {
			case "province":
				prov = item.Name
				provCode = item.Code
				provPostal = item.PostalCode
				city = ""
				cityCode = ""
				cityPostal = ""
			case "city":
				city = item.Name
				cityCode = item.Code
				cityPostal = item.PostalCode
			case "district":
				dist = item.Name
				distCode = item.Code
				distPostal = item.PostalCode
			}

			// Avoid generic names like "Municipal District" or "County"
			if city == "市辖区" || city == "县" {
				city = prov
			}

			if item.Code != "" {
				regionMap[item.Code] = RegionInfo{
					Province:       prov,
					ProvinceCode:   provCode,
					ProvincePostal: provPostal,
					City:           city,
					CityCode:       cityCode,
					CityPostal:     cityPostal,
					District:       dist,
					DistrictCode:   distCode,
					DistrictPostal: distPostal,
				}
			}

			if len(item.Children) > 0 {
				buildMap(item.Children, prov, provCode, provPostal, city, cityCode, cityPostal)
			}
		}
	}

	buildMap(regions, "", "", "", "", "", "")
	log.Printf("Region JSON loaded: %d codes mapped", len(regionMap))
	return nil
}

// resolveDivision looks up full information from the in-memory dictionary based on the 6-digit code.
func resolveDivision(code string) RegionInfo {
	if info, ok := regionMap[code]; ok {
		return info
	}
	if len(code) >= 4 && strings.HasSuffix(code, "00") {
		code4 := code[:4] + "00"
		if info, ok := regionMap[code4]; ok {
			return info
		}
	}
	if len(code) >= 2 && strings.HasSuffix(code, "0000") {
		code2 := code[:2] + "0000"
		if info, ok := regionMap[code2]; ok {
			return info
		}
	}
	return RegionInfo{}
}

// getCountryCode converts a Chinese country name to its ISO code.
func getCountryCode(countryName string) string {
	if code, ok := countryCodeMap[countryName]; ok {
		return code
	}
	return "" // Return empty for unknown countries
}

// normalizeISP standardizes ISP names.
func normalizeISP(isp string) string {
	isp = strings.TrimSpace(isp)
	if isp == "" || isp == "0" {
		return "Unknown"
	}
	
	lowerIsp := strings.ToLower(isp)
	
	// --- Complete Chinese ISP abbreviations ---
	if strings.Contains(lowerIsp, "移动") && !strings.Contains(isp, "中国") {
		return "中国移动"
	}
	if strings.Contains(lowerIsp, "联通") && !strings.Contains(isp, "中国") {
		return "中国联通"
	}
	if strings.Contains(lowerIsp, "电信") && !strings.Contains(isp, "中国") {
		return "中国电信"
	}
	if strings.Contains(lowerIsp, "教育") || strings.Contains(lowerIsp, "edu") {
		return "教育网"
	}
	if strings.Contains(lowerIsp, "铁通") {
		return "中国铁通"
	}
	if strings.Contains(lowerIsp, "广电") {
		return "中国广电"
	}
	
	// --- Complete common Chinese secondary ISPs ---
	if strings.Contains(lowerIsp, "长城") || strings.Contains(lowerIsp, "gwbn") {
		return "长城宽带"
	}
	if strings.Contains(lowerIsp, "歌华") {
		return "歌华有线"
	}
	if strings.Contains(lowerIsp, "鹏博士") || strings.Contains(lowerIsp, "drpeng") {
		return "鹏博士宽带"
	}
	if strings.Contains(lowerIsp, "天威") || strings.Contains(lowerIsp, "topway") {
		return "天威视讯"
	}

	// --- Optimize common foreign ISPs ---
	if strings.Contains(lowerIsp, "amazon") { return "Amazon AWS" }
	if strings.Contains(lowerIsp, "google") { return "Google Cloud" }
	if strings.Contains(lowerIsp, "microsoft") || strings.Contains(lowerIsp, "azure") { return "Microsoft Azure" }
	if strings.Contains(lowerIsp, "cloudflare") { return "Cloudflare" }
	if strings.Contains(lowerIsp, "akamai") { return "Akamai" }
	if strings.Contains(lowerIsp, "digitalocean") { return "DigitalOcean" }
	if strings.Contains(lowerIsp, "linode") { return "Linode" }
	if strings.Contains(lowerIsp, "ovh") { return "OVH" }

	// Return the original name for unrecognized foreign ISPs
	return isp
}

// inferNetworkType infers the network type based on ISP keywords.
func inferNetworkType(isp string) string {
	if isp == "" || isp == "Unknown" {
		return "Unknown"
	}
	lowerIsp := strings.ToLower(isp)
	
	// 1. IDC / Cloud Providers
	if strings.Contains(lowerIsp, "阿里云") || strings.Contains(lowerIsp, "腾讯云") || strings.Contains(lowerIsp, "华为云") || 
	   strings.Contains(lowerIsp, "云") || strings.Contains(lowerIsp, "idc") || strings.Contains(lowerIsp, "数据中心") || 
	   strings.Contains(lowerIsp, "amazon") || strings.Contains(lowerIsp, "aws") || strings.Contains(lowerIsp, "google") || 
	   strings.Contains(lowerIsp, "azure") || strings.Contains(lowerIsp, "microsoft") || strings.Contains(lowerIsp, "cloudflare") || 
	   strings.Contains(lowerIsp, "akamai") || strings.Contains(lowerIsp, "digitalocean") || strings.Contains(lowerIsp, "linode") || 
	   strings.Contains(lowerIsp, "ovh") || strings.Contains(lowerIsp, "hosting") || strings.Contains(lowerIsp, "server") {
		return "IDC/Cloud"
	}
	
	// 2. Cellular Networks
	if strings.Contains(lowerIsp, "移动") || strings.Contains(lowerIsp, "mobile") || strings.Contains(lowerIsp, "cellular") || 
	   strings.Contains(lowerIsp, "t-mobile") || strings.Contains(lowerIsp, "vodafone") || strings.Contains(lowerIsp, "orange") || 
	   strings.Contains(lowerIsp, "verizon wireless") || strings.Contains(lowerIsp, "at&t mobility") {
		return "Cellular"
	}
	
	// 3. Broadband / Fixed-line Networks
	if strings.Contains(lowerIsp, "联通") || strings.Contains(lowerIsp, "电信") || strings.Contains(lowerIsp, "宽带") || 
	   strings.Contains(lowerIsp, "铁通") || strings.Contains(lowerIsp, "广电") || strings.Contains(lowerIsp, "长城") || 
	   strings.Contains(lowerIsp, "歌华") || strings.Contains(lowerIsp, "鹏博士") || strings.Contains(lowerIsp, "天威") || 
	   strings.Contains(lowerIsp, "comcast") || strings.Contains(lowerIsp, "xfinity") || strings.Contains(lowerIsp, "verizon") || 
	   strings.Contains(lowerIsp, "spectrum") || strings.Contains(lowerIsp, "at&t") || strings.Contains(lowerIsp, "bt") || 
	   strings.Contains(lowerIsp, "virgin media") {
		return "Broadband"
	}
	
	// 4. Education Networks
	if strings.Contains(lowerIsp, "教育") || strings.Contains(lowerIsp, "edu") || strings.Contains(lowerIsp, "university") || 
	   strings.Contains(lowerIsp, "college") {
		return "Education"
	}
	
	// 5. Corporate Networks
	if strings.Contains(lowerIsp, "企业") || strings.Contains(lowerIsp, "专线") || strings.Contains(lowerIsp, "corporate") || 
	   strings.Contains(lowerIsp, "enterprise") {
		return "Corporate"
	}
	
	// Unknown type, fallback to generic ISP
	return "ISP"
}

// buildAddress constructs the full address string.
func buildAddress(country, province, city, district string) string {
	var sb strings.Builder
	if country != "" && country != "0" { sb.WriteString(country) }
	if province != "" && province != "0" { sb.WriteString(province) }
	if city != "" && city != "0" && city != province { sb.WriteString(city) }
	if district != "" && district != "0" { sb.WriteString(district) }
	return sb.String()
}

func parseRegion(region, ip string) Result {
	parts := strings.Split(region, "|")
	for len(parts) < 5 {
		parts = append(parts, "")
	}

	isp := normalizeISP(parts[4])
	province := parts[2]
	city := parts[3]
	country := parts[0]
	if province == "0" { province = "" }
	if city == "0" { city = "" }

	return Result{
		IP:           ip,
		Country:      country,
		CountryCode:  getCountryCode(country),
		Province:     province,
		ProvinceCode: "",
		City:         city,
		CityCode:     "",
		District:     "",
		DistrictCode: "",
		Address:      buildAddress(country, province, city, ""),
		PostalCode:   "", 
		ISP:          isp,
		NetworkType:  inferNetworkType(isp),
		Region:       region,
	}
}

func returnError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ApiResponse{Code: 1, Data: nil, Msg: msg, Success: false})
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		returnError(w, "Method not allowed, only GET is supported")
		return
	}

	ipStr := strings.TrimSpace(r.URL.Query().Get("ip"))
	if ipStr == "" {
		returnError(w, "IP parameter is required")
		return
	}

	parsedIP := net.ParseIP(ipStr)
	if parsedIP == nil {
		returnError(w, "Invalid IP address format")
		return
	}

	// --- 1. Prioritize GeoCN (Domestic IPs) ---
	if geocnReader != nil {
		var record map[string]any
		err := geocnReader.Lookup(parsedIP, &record)
		if err == nil && len(record) > 0 {
			var divCode string
			if val, ok := record["division_code"]; ok {
				divCode = fmt.Sprintf("%v", val)
			} else if val, ok := record["divisionCode"]; ok {
				divCode = fmt.Sprintf("%v", val)
			}

			if divCode != "" {
				info := resolveDivision(divCode)

				ispRaw := ""
				if val, ok := record["isp"]; ok {
					ispRaw = fmt.Sprintf("%v", val)
				}
				
				// Fallback to ip2region if GeoCN does not have ISP info
				if ispRaw == "" || ispRaw == "Unknown" {
					var s *xdb.Searcher
					if parsedIP.To4() != nil { s = v4Searcher } else { s = v6Searcher }
					if s != nil {
						if reg, err := s.Search(ipStr); err == nil {
							parts := strings.Split(reg, "|")
							if len(parts) >= 5 {
								ispRaw = parts[4]
							}
						}
					}
				}

				isp := normalizeISP(ispRaw)

				// Smart postal code inference: prioritize district, then city, then province
				postalCode := info.DistrictPostal
				if postalCode == "" {
					postalCode = info.CityPostal
				}
				if postalCode == "" {
					postalCode = info.ProvincePostal
				}

				respData := Result{
					IP:           ipStr,
					Country:      "中国",
					CountryCode:  "CN", 
					Province:     info.Province,
					ProvinceCode: info.ProvinceCode,
					City:         info.City,
					CityCode:     info.CityCode,
					District:     info.District,
					DistrictCode: info.DistrictCode,
					Address:      buildAddress("中国", info.Province, info.City, info.District),
					PostalCode:   postalCode,
					ISP:          isp,
					NetworkType:  inferNetworkType(isp),
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				json.NewEncoder(w).Encode(ApiResponse{Code: 0, Data: respData, Msg: "success", Success: true})
				return
			}
		}
	}

	// --- 2. Fallback to ip2region (Foreign IPs) ---
	var searcher *xdb.Searcher
	if parsedIP.To4() != nil {
		searcher = v4Searcher
	} else {
		searcher = v6Searcher
	}
	if searcher == nil {
		returnError(w, "Database for this IP version is not loaded")
		return
	}

	region, err := searcher.Search(ipStr)
	if err != nil {
		returnError(w, "Failed to search IP location")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(ApiResponse{Code: 0, Data: parseRegion(region, ipStr), Msg: "success", Success: true})
}

func main() {
	var err error

	regionPath := getEnv("REGION_JSON_PATH", "/app/data/regionCN.json")
	if err := loadRegionJson(regionPath); err != nil {
		log.Printf("Warning: Failed to load region JSON (%s): %v. District names will be empty.", regionPath, err)
	}

	dbV4Path := getEnv("XDB_V4_PATH", "/app/data/ip2region_v4.xdb")
	dbV6Path := getEnv("XDB_V6_PATH", "/app/data/ip2region_v6.xdb")

	log.Printf("Loading IPv4 database from: %s", dbV4Path)
	v4Searcher, err = loadXdb(dbV4Path, xdb.IPv4)
	if err != nil {
		log.Fatalf("Failed to load IPv4 DB: %v", err)
	}

	log.Printf("Loading IPv6 database from: %s", dbV6Path)
	if _, err := os.Stat(dbV6Path); err == nil {
		v6Searcher, err = loadXdb(dbV6Path, xdb.IPv6)
		if err != nil {
			log.Fatalf("Failed to load IPv6 DB: %v", err)
		}
	} else {
		log.Println("IPv6 database not found, IPv6 queries will be skipped.")
	}

	geocnPath := getEnv("GEOCN_PATH", "/app/data/GeoCN.mmdb")
	if _, err := os.Stat(geocnPath); err == nil {
		geocnReader, err = maxminddb.Open(geocnPath)
		if err != nil {
			log.Printf("Failed to load GeoCN database: %v", err)
		} else {
			log.Printf("GeoCN database loaded: %s", geocnPath)
		}
	}

	http.HandleFunc("/info", infoHandler)
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	port := getEnv("PORT", "8080")
	log.Printf("DeepkeepX iplens-api service started on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}