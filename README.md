# Fusion Probe - 多源路由配置分发服务

Fusion Probe是一个高性能、可扩展的多源路由配置分发服务。它为客户端提供统一的API来获取路由策略和配置，支持动态配置管理和智能故障转移。

## 🚀 功能特性

- ✅ **动态路由配置分发** - 实时配置更新，无需重启服务
- ✅ **智能故障转移** - 支持多种故障检测和自动切换策略
- ✅ **高性能缓存** - 内置内存缓存，提升响应速度
- ✅ **结构化日志** - 基于slog的结构化日志系统
- ✅ **优雅关闭** - 支持优雅重启和关闭
- ✅ **配置验证** - 完整的配置验证和默认值处理
- ✅ **健康检查** - 多层次健康检查和就绪检查
- ✅ **Docker支持** - 多阶段构建，最小化镜像大小
- ✅ **极简设计** - 专注于核心功能，无多余依赖
- ✅ **简单易用** - 简化的命令行接口，直接运行
- ✅ **扁平架构** - 代码结构简洁，易于理解和维护
- ✅ **环境变量支持** - 灵活的配置覆盖机制

## 🏗️ 架构设计

服务采用极简、扁平化架构：

```
cmd/fusion-probe/      # 应用程序入口（简化CLI）
└── main.go          # 主程序入口

pkg/                   # 可复用的包（对外暴露）
├── config/          # 配置管理
│   └── config.go    # 配置加载、验证和默认值处理
├── handler/         # HTTP处理器
│   └── handler.go   # 路由、中间件和HTTP服务器
├── model/           # 数据模型
│   └── response.go  # API响应结构
└── service/         # 业务逻辑
    └── routing.go   # 路由配置服务
```

## ⚙️ 配置管理

支持YAML配置文件和环境变量覆盖。

### 核心配置项

#### 服务器配置
```yaml
server:
  port: 8080              # 监听端口 (默认: 8080)
  read_timeout: 30s       # HTTP读取超时 (默认: 30s)
  write_timeout: 30s      # HTTP写入超时 (默认: 30s)
  idle_timeout: 60s       # HTTP空闲超时 (默认: 60s)
```

#### 路由配置
```yaml
routing:
  request_id_prefix: "fp" # 请求ID前缀 (默认: "fp")
  ttl: 30                 # 配置缓存时间，秒 (默认: 30)
  strategy:
    failover: "client"    # 故障转移策略 (默认: "client")
    switch_on: ["dns_error", "tcp_timeout", "http_5xx", "m3u8_stuck"]
    retry:
      per_host: 1          # 每个主机重试次数 (默认: 1)
      backoff_ms: [200, 500] # 退避间隔毫秒数
```

#### 日志配置
```yaml
logging:
  level: "info"           # 日志级别: debug, info, warn, error
  format: "json"          # 日志格式: json, text
```



## 🌐 API端点

### 健康检查
- `GET /health` - 服务健康状态

### 配置获取
- `GET /api/v1/routing-config` - 获取路由配置

### CDN验证
- `GET /api/v1/sign` - CDN签名验证接口

当前服务专注于核心功能，保持简洁的API设计。
- `GET /api/v1/sign` - CDN签名验证接口

## 📊 响应格式

### 成功响应
```json
{
  "request_id": "fp_17f3a2b4c5d6",
  "server_time": 1706432000,
  "ttl": 30,
  "strategy": {
    "failover": "client",
    "switch_on": ["dns_error", "tcp_timeout", "http_5xx", "m3u8_stuck"],
    "retry": {
      "per_host": 1,
      "backoff_ms": [200, 500]
    }
  },
  "pools": [
    {
      "type": "vod_domain",
      "purpose": "play",
      "items": [
        {
          "host": "https://v1.example.com",
          "priority": 10
        }
      ]
    }
  ],
  "diagnostic": {
    "live_origin_mode": "gateway",
    "active_origin": "A",
    "note": "client should switch domain on network failures"
  }
}
```

### 错误响应
```json
{
  "error": "Invalid TTL parameter",
  "request_id": "req_1234567890"
}
```

## 🚀 快速开始

### 本地开发

```bash
# 克隆仓库
git clone <repository-url>
cd fusion-probe

# 安装依赖
go mod download

# 编译项目（推荐方式）
go build -o fusion-probe ./cmd/fusion-probe

# 运行服务（极简命令）
./fusion-probe

# 或使用go run直接运行
go run ./cmd/fusion-probe
```

### Docker部署

```bash
# 构建镜像
docker build -t fusion-probe:latest .

# 运行容器
docker run -d \
  --name fusion-probe \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  fusion-probe:latest
```

### Docker Compose（推荐）

```bash
# 启动服务
docker-compose up -d
```

查看服务状态：
```bash
docker-compose ps
docker-compose logs -f fusion-probe
```

## 🛠️ 命令行使用

```bash
# 显示帮助信息
./fusion-probe --help

# 运行服务（极简命令）
./fusion-probe

# 指定配置文件
./fusion-probe --config custom.yaml

# 使用环境变量（推荐）
export FP_SERVER_PORT=8888
export FP_ROUTING_TTL=60
export FP_LOGGING_LEVEL=debug
./fusion-probe
```

✨ **极简设计**：只有一个参数 `--config`，其他配置都通过配置文件或环境变量管理。

## 🔧 环境变量

支持通过环境变量覆盖配置（推荐方式）：

```bash
# 使用环境变量配置服务
export FP_SERVER_PORT=8888
export FP_ROUTING_TTL=60
export FP_LOGGING_LEVEL=debug

# 运行服务
./fusion-probe
```

环境变量优先级高于配置文件，适合容器化部署。

## 📈 性能优化

### 缓存机制
- 内置内存缓存，TTL过期自动清理
- 支持自定义TTL参数
- 并发安全的缓存实现

### 日志优化
- 结构化JSON日志，便于日志分析
- 可配置的日志级别
- 请求追踪和性能监控

### 资源管理
- 优雅的服务器关闭
- 内存使用优化

## 🔍 监控和调试

### 健康检查
```bash
# 测试健康检查端点
curl http://localhost:8080/health

# 查看服务日志
docker-compose logs -f fusion-probe
```

### Docker 部署验证
```bash
# 查看容器状态
docker-compose ps

# 查看服务日志
docker-compose logs -f fusion-probe

# 测试健康检查
curl http://localhost:8080/health

# 测试路由配置API
curl http://localhost:8080/api/v1/routing-config
```

### 日志查看
```bash
# 查看实时日志
docker-compose logs -f fusion-probe

# 本地运行查看指定级别日志
./fusion-probe --log-level debug 2>&1 | grep -E "(ERROR|WARN)"
```



## 🧪 开发指南

### 代码结构
- 遵循标准Go项目布局
- 使用依赖注入和接口解耦
- 完善的错误处理和日志记录

### 配置验证
所有配置都经过严格的验证，包括：
- 端口范围验证
- 超时时间验证
- 必填字段检查
- 枚举值验证

### 错误处理
- 统一的错误响应格式
- 分层的错误处理
- 详细的错误日志

## 🤝 贡献指南

1. Fork 此仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 📄 许可证

MIT许可证 - 详见 [LICENSE](LICENSE) 文件

## 🔗 相关链接

- [Go](https://golang.org/) - Go编程语言
- [Gin Web Framework](https://github.com/gin-gonic/gin) - HTTP Web框架
- [Cobra](https://github.com/spf13/cobra) - CLI库
- [Viper](https://github.com/spf13/viper) - 配置管理库