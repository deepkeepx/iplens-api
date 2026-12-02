# iplens-api

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://go.dev/) [![Docker Pulls](https://img.shields.io/docker/pulls/deepkeepx/iplens-api?style=flat-square)](https://hub.docker.com/r/deepkeepx/iplens-api) [![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg?style=flat-square)](LICENSE) [![Architecture](https://img.shields.io/badge/arch-amd64%20%7C%20arm64-blue?style=flat-square)](https://hub.docker.com/r/deepkeepx/iplens-api)

**简体中文** | [English](README.md)

`iplens-api` 是一个基于 **Go** 语言打造的高性能、完全离线的 IP 地址定位 API 微服务。通过极简的 HTTP API，即可快速将 IP 地址转换为详细的地理位置、行政区划编码、邮政编码以及网络类型，完美支持 **IPv4** 与 **IPv6**。

> 💡 **Docker 镜像地址**: [https://hub.docker.com/r/deepkeepx/iplens-api](https://hub.docker.com/r/deepkeepx/iplens-api)

### ✨ 核心特性
- **⚡ 极速响应**：将数据库全量加载至内存，提供微秒级的极速查询体验。
- **📦 开箱即用**：数据库已预打包至镜像内部，无需挂载目录、无需额外下载数据文件，拉取后直接启动运行。
- **🔒 完全离线**：无需调用任何第三方 API，数据完全在本地处理，保护隐私且没有 QPS 限制。
- **📊 数据丰富**：返回包含完整地址、各级行政区划代码、邮政编码，并自动推断网络类型。
- **🏗️ 多架构支持**：原生支持 `linux/amd64` 与 `linux/arm64`，完美适配普通服务器及苹果 M 系列芯片。
- **🐳 轻量安全**：采用 Alpine 多阶段构建（体积小），非 Root 用户安全运行。

### 📍 准确度声明
- **中国大陆地区（精度高）**：可精准提供省、市、区县、行政区划编码以及邮政编码。
- **海外国家地区（精度有限）**：仅支持解析到国家和城市级别，无行政区划编码与邮编。

---

### 🚀 快速开始

由于数据已打包进镜像，你无需进行任何数据准备或卷挂载。

#### 1. 使用 Docker Compose 启动
创建 `docker-compose.yml` 文件：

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

启动服务：
```bash
docker compose up -d
```

#### 2. 或者使用单行 `docker run` 启动
```bash
docker run -d \
    --name iplens-api \
    --restart always \
    -p 8000:8000 \
    -e PORT=8000 \
    deepkeepx/iplens-api:v1.0.0
```

---

### 🔌 接口说明

#### 1. 查询 IP 归属地
**请求路径**：`GET /info?ip={ip_address}`

*注意：接口仅支持 `GET` 请求，且 `ip` 参数必须为合法的 IPv4 或 IPv6 格式。*

**请求示例：**
```bash
curl "http://localhost:8000/info?ip=114.114.114.114"
```

**成功返回 (HTTP 200)：**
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

**失败返回 (例如 IP 格式错误)：**
```json
{
    "code": 1,
    "data": null,
    "msg": "Invalid IP address format",
    "success": false
}
```

#### 2. 健康检查
**请求路径**：`GET /health`
用于容器编排（如 Kubernetes）存活探针，正常返回纯文本 `ok`。

### ⚙️ 环境变量配置

| 变量名 | 描述 | 默认值 |
| :--- | :--- | :--- |
| `PORT` | HTTP 服务监听端口 | `8080` |

### 🔄 如何更新 IP 库？
由于数据库直接内嵌在镜像中，更新数据非常简单，只需拉取最新镜像并重启容器即可：

```bash
docker compose pull
docker compose up -d
```

---
## 📄 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
Copyright 2026 DeepkeepX.