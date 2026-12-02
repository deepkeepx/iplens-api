# iplens-api

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://go.dev/) [![Docker Pulls](https://img.shields.io/docker/pulls/deepkeepx/iplens-api?style=flat-square)](https://hub.docker.com/r/deepkeepx/iplens-api) [![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg?style=flat-square)](LICENSE) [![Architecture](https://img.shields.io/badge/arch-amd64%20%7C%20arm64-blue?style=flat-square)](https://hub.docker.com/r/deepkeepx/iplens-api)

**English** | [简体中文](README.zh-CN.md)

`iplens-api` is a lightweight, high-performance, and fully offline IP geolocation HTTP API microservice built with **Go**. It resolves IP addresses into detailed geographic locations, administrative division codes, postal codes, and inferred network types with blazing-fast speed.

> 💡 **Docker Image**: [https://hub.docker.com/r/deepkeepx/iplens-api](https://hub.docker.com/r/deepkeepx/iplens-api)

### ✨ Features
- **Blazing Fast**: Loads the entire database into memory, delivering microsecond-level query speeds.
- **Zero Configuration**: The database is pre-packaged inside the Docker image. No mounts or external downloads are required. Just pull and run.
- **100% Offline**: No external API calls, ensuring maximum privacy and no rate limits.
- **Rich Data**: Returns full addresses, administrative division codes, postal codes, and inferred network types.
- **Multi-Architecture**: Native support for `linux/amd64` and `linux/arm64`, ready for standard servers and Apple Silicon (M-series).
- **Lightweight & Secure**: Optimized multi-stage Alpine build (minimal footprint), running as a non-root user.

### 📍 Accuracy Notice
- **High Accuracy in Mainland China**: Provides province, city, district, administrative codes, and postal codes with excellent precision.
- **Limited Accuracy for International IPs**: Foreign IPs are generally resolved to the country and city level only. Administrative division codes and postal codes are not available for international IPs.

---

### 🚀 Quick Start

Since the database is already built into the image, you don't need to configure any data volumes or download external files.

#### 1. Run with Docker Compose
Create a `docker-compose.yml` file:

```yaml
services:
    iplens-api:
        image: deepkeepx/iplens-api:v1.0.0
        container_name: iplens-api
        restart: always
        ports:
            - "8080:8080"
        environment:
            - PORT=8080
        healthcheck:
            test: [ "CMD", "curl", "-f", "http://127.0.0.1:8080/health" ]
            interval: 10s
            timeout: 5s
            retries: 3
            start_period: 30s
```

Start the service:
```bash
docker compose up -d
```

#### 2. Or Run with a single `docker run` command
```bash
docker run -d \
    --name iplens-api \
    --restart always \
    -p 8080:8080 \
    -e PORT=8080 \
    deepkeepx/iplens-api:v1.0.0
```

---

### 🔌 API Usage

#### 1. IP Geolocation Query
**Endpoint**: `GET /info?ip={ip_address}`

*Note: Only `GET` requests are supported. Invalid IP formats will return an error.*

**Request Example:**
```bash
curl "http://localhost:8080/info?ip=114.114.114.114"
```

**Success Response (HTTP 200):**
```json
{
    "code": 0,
    "data": {
        "ip": "114.114.114.114",
        "country": "中国",
        "country_code": "CN",
        "province": "江苏省",
        "province_code": "320000",
        "city": "南京市",
        "city_code": "320100",
        "district": "玄武区",
        "district_code": "320102",
        "address": "中国江苏省南京市玄武区",
        "postal_code": "210018",
        "isp": "中国电信",
        "network_type": "Broadband"
    },
    "msg": "success",
    "success": true
}
```

**Error Response (e.g., Invalid IP):**
```json
{
    "code": 1,
    "data": null,
    "msg": "Invalid IP address format",
    "success": false
}
```

#### 2. Health Check
**Endpoint**: `GET /health`
Used for container orchestration (e.g., Kubernetes liveness probes). Returns plain text `ok`.

### ⚙️ Environment Variables

| Variable | Description | Default |
| :--- | :--- | :--- |
| `PORT` | The HTTP port to listen on | `8080` |

### 🔄 How to update the Database?
Because the database is embedded within the image, to get the latest IP data, you simply need to pull the latest image version and recreate the container:

```bash
docker compose pull
docker compose up -d
```

---
## 📄 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
Copyright 2026 DeepkeepX.