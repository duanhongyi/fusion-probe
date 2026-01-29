# Fusion Probe - 多源路由配置分发服务

Fusion Probe是一个高性能、可扩展的多源路由配置分发服务。它为客户端提供统一的API来获取路由策略和配置，支持动态配置管理和智能故障转移，同时提供CDN签名验证功能。

## 🚀 功能特性

- ✅ **动态路由配置分发** - 实时配置更新，无需重启服务
- ✅ **智能故障转移** - 支持多种故障检测和自动切换策略
- ✅ **高性能缓存** - 内置内存缓存，提升响应速度
- ✅ **CDN签名验证** - 支持SHA256签名和时间戳验证
- ✅ **自动签名生成** - 为CDN节点自动生成验证字符串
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
  sign_expires: 86400     # CDN签名过期时间，秒 (默认: 86400，即24小时)
  sign_secret_key: "your-secret-key-here" # CDN签名密钥 (必填)
```

#### CDN签名配置说明
- `sign_expires`: 定义CDN节点的签名有效期，以秒为单位
- `sign_secret_key`: 用于生成和验证CDN签名的密钥，必须保密且配置后无法为空
- 签名生成规则：SHA256(expires + sign_secret_key)
- 每次请求 `/api/v1/routing-config` 都会为所有节点自动生成新的签名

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

### CDN验证与签名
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
          "priority": 10,
          "extra": "expires=1769744287&sign=f6be0d81d5fa985da2f27ade512fc2ee282b34a4cc3169b440263c7106a352fb"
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

### 签名验证接口说明
- `GET /api/v1/sign?expires=<timestamp>&sign=<signature>` - CDN节点调用此接口验证签名
- 请求参数：
  - `expires`: 过期时间戳（Unix时间戳，秒）
  - `sign`: SHA256签名值，规则为 SHA256(expires + sign_secret_key)
- 返回结果：
  - `200`: 验证成功
  - `403`: 验证失败（缺少参数、签名错误、已过期）
- 验证规则：
  1. 检查 `expires` 和 `sign` 参数是否完整
  2. 检查当前时间是否超过 `expires`（已过期则返回403）
  3. 计算签名并与请求参数比对（不匹配则返回403）

### 签名验证成功
```json
{
  "status": "ok"
}
```

### 错误响应
```json
{
  "error": "missing expires or sign parameter"
}
```

常见错误：
- `missing expires or sign parameter` - 请求缺少必填参数
- `invalid expires parameter` - 时间戳格式错误
- `request expired` - 签名已过期
- `invalid signature` - 签名校验失败
- `sign_secret_key not configured` - 服务端未配置签名密钥

## 🚀 快速开始

### 本地开发

```bash
# 克隆仓库
git clone <repository-url>
cd fusion-probe

# 安装依赖
go mod download

# 编译项目（推荐方式）
make build
# 二进制文件生成于 _dist/fusion-probe

# 配置签名密钥（首次运行前必须配置）
# 编辑 config.yaml，设置 sign_secret_key
vim config.yaml

# 运行服务（极简命令）
make run
# 或直接运行二进制文件
./_dist/fusion-probe

# 或使用go run直接运行
go run ./cmd/fusion-probe/main.go
```

### 配置要求
- `sign_secret_key` 为必填项，服务启动时会进行验证
- 建议使用强随机密钥，至少32位字符
- 密钥泄露后应立即更换并重新部署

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
./_dist/fusion-probe --help

# 运行服务（极简命令）
./_dist/fusion-probe

# 指定配置文件
./_dist/fusion-probe --config custom.yaml

# 使用环境变量（推荐）
export FP_SERVER_PORT=8888
export FP_ROUTING_TTL=60
export FP_LOGGING_LEVEL=debug
./_dist/fusion-probe
```

✨ **极简设计**：只有一个参数 `--config`，其他配置都通过配置文件或环境变量管理。

## 🔧 环境变量

支持通过环境变量覆盖配置（推荐方式）：

```bash
# 使用环境变量配置服务
export FP_SERVER_PORT=8888
export FP_ROUTING_TTL=60
export FP_LOGGING_LEVEL=debug
export FP_ROUTING_SIGN_EXPIRES=3600
export FP_ROUTING_SIGN_SECRET_KEY="your-secret-key-here"

# 运行服务
./_dist/fusion-probe
```

环境变量命名规则：
- 配置路径使用 `_` 分隔，例如：`routing.sign_expires` → `FP_ROUTING_SIGN_EXPIRES`
- 环境变量优先级高于配置文件，适合容器化部署

## 🧪 测试指南

### 本地测试
```bash
# 1. 启动服务
make run
# 或者
./_dist/fusion-probe

# 2. 测试健康检查端点
curl http://localhost:8080/health

# 3. 测试路由配置获取
curl http://localhost:8080/api/v1/routing-config | jq '.pools[0].items[0].extra'

# 4. 测试签名验证接口（需要先获取签名）
# 从步骤3获取 expires 和 sign，然后验证
expires=1769744287
sign=f6be0d81d5fa985da2f27ade512fc2ee282b34a4cc3169b440263c7106a352fb
curl http://localhost:8080/api/v1/sign?expires=${expires}&sign=${sign}

# 5. 测试过期签名验证
curl http://localhost:8080/api/v1/sign?expires=1234567890&sign=invalid

# 6. 测试缺少参数验证
curl http://localhost:8080/api/v1/sign?expires=1769744287
```

### 签名生成测试
```bash
# 使用Go脚本生成签名进行测试
cat > test_sign.go << 'EOF'
package main

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
)

func main() {
    expires := "1769744287"
    secret := "5bV8gC2dY9hJ3mQ6nP1cK4xW7rA0tE3uB6yG9sZ2qX5vN8kL1R4jM7wT0zH3fS6p"
    hashInput := fmt.Sprintf("%s%s", expires, secret)
    hash := sha256.Sum256([]byte(hashInput))
    sign := hex.EncodeToString(hash[:])
    fmt.Printf("expires=%s&sign=%s\n", expires, sign)
}
EOF
go run test_sign.go
```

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

## � 部署指南

### 本地部署
```bash
# 1. 准备配置文件
cp config.yaml.example config.yaml
vim config.yaml  # 设置 sign_secret_key
make build

# 3. 启动服务
./_dist
# 3. 启动服务
./fusion-probe

# 4. 验证服务运行状态
curl http://localhost:8080/health
```

### Docker部署生产环境
```bash
# 1. 构建镜像
docker build -t registry.drycc.cc/fusion-probe:latest .

# 2. 推送镜像到私有仓库
docker push registry.drycc.cc/fusion-probe:latest

# 3. 准备生产环境配置文件
cp config.yaml.prod config.yaml
vim config.yaml  # 设置生产环境的签名密钥

# 4. 运行容器
docker run -d \
  --name fusion-probe \
  --restart unless-stopped \
  -p 8080:8080 \
  -v /path/to/config.yaml:/app/config.yaml:ro \
  registry.drycc.cc/fusion-probe:latest

# 5. 使用环境变量配置签名密钥（推荐）
docker run -d \
  --name fusion-probe \
  --restart unless-stopped \
  -p 8080:8080 \
  -e FP_ROUTING_SIGN_SECRET_KEY="your-production-secret-key" \
  -e FP_ROUTING_SIGN_EXPIRES=86400 \
  registry.drycc.cc/fusion-probe:latest
```

### Docker Compose部署
```bash
# 1. 准备配置文件
cp config.yaml.prod config.yaml

# 2. 启动服务
docker-compose up -d

# 3. 查看日志
docker-compose logs -f fusion-probe

# 4. 扩缩容
docker-compose up -d --scale fusion-probe=3
```

### Kubernetes部署
```yaml
# fusion-probe-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fusion-probe
spec:
  replicas: 2
  selector:
    matchLabels:
      app: fusion-probe
  template:
    metadata:
      labels:
        app: fusion-probe
    spec:
      containers:
      - name: fusion-probe
        image: registry.drycc.cc/fusion-probe:latest
        ports:
        - containerPort: 8080
        env:
        - name: FP_ROUTING_SIGN_SECRET_KEY
          valueFrom:
            secretKeyRef:
              name: fusion-probe-secrets
              key: sign-secret-key
        - name: FP_ROUTING_SIGN_EXPIRES
          value: "86400"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 3
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: fusion-probe
spec:
  selector:
    app: fusion-probe
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

部署步骤：
```bash
# 1. 创建Kubernetes Secret
kubectl create secret generic fusion-probe-secrets \
  --from-literal=sign-secret-key="your-production-secret-key"

# 2. 部署应用
kubectl apply -f fusion-probe-deployment.yaml

# 3. 验证部署
kubectl get pods -l app=fusion-probe
kubectl logs -f deployment/fusion-probe
```

## �🔍 监控和调试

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
./_dist/fusion-probe --log-level debug 2>&1 | grep -E "(ERROR|WARN)"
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
- `sign_secret_key` 必填验证
- 枚举值验证

### 错误处理
- 统一的错误响应格式
- 分层的错误处理
- 详细的错误日志

### 开发工作流
```bash
# 1. 创建功能分支
git checkout -b feature/cdn-sign-verification

# 2. 进行开发
vim pkg/service/routing.go
make build
make run

# 4. 运行测试
make test
# 4. 运行测试
./test_sign_validation.sh

# 5. 提交代码
git add .
git commit -m "feat: add CDN signature validation"

# 6. 推送到远程
git push origin feature/cdn-sign-verification

# 7. 创建Pull Request
```

### 调试技巧
```bash
# _dist/启用调试模式查看详细日志
export FP_LOGGING_LEVEL=debug
./fusion-probe

# 使用curl测试签名验证接口
curl -v "http://localhost:8080/api/v1/sign?expires=1769744287&sign=f6be0d81d5fa985da2f27ade512fc2ee282b34a4cc3169b440263c7106a352fb"

# 测试边界情况
# - 缺少参数
curl "http://localhost:8080/api/v1/sign?expires=1769744287"
# - 过期签名
curl "http://localhost:8080/api/v1/sign?expires=1234567890&sign=f6be0d81d5fa985da2f27ade512fc2ee282b34a4cc3169b440263c7106a352fb"
# - 错误签名
curl "http://localhost:8080/api/v1/sign?expires=1769744287&sign=wrongsign"
```

## 🔒 安全最佳实践

### 签名密钥管理
1. **密钥生成**：使用强随机密钥，建议长度至少32位
   ```bash
   # 生成安全密钥
   openssl rand -hex 32
   ```

2. **密钥存储**：
   - 永远不要将密钥硬编码在代码中
   - 使用 Kubernetes Secrets 或 Docker Secrets 管理密钥
   - 定期轮换密钥（建议每3-6个月）

3. **密钥泄露处理**：
   - 检测到密钥泄露时立即更换
   - 重启服务使新密钥生效
   - 通知所有依赖的CDN节点

4. **访问控制**：
   - 限制 `/api/v1/sign` 接口的访问来源
   - 使用 CDN 源站 IP 白名单
   - 配置防火墙规则

### 网络安全
```bash
# 使用Nginx反向代理并添加访问控制
location /api/v1/sign {
    allow 10.0.0.0/8;  # CDN节点网段
    allow 192.168.0.0/16;  # 内网
    deny all;
    proxy_pass http://fusion-probe:8080;
}
```

## 🔍 监控和日志

### 日志监控
```bash
# 实时监控签名验证错误
docker-compose logs -f fusion-probe | grep "sign"

# 统计验证失败次数
docker-compose logs fusion-probe | grep -c "invalid signature"

# 监控过期请求
docker-compose logs -f fusion-probe | grep "request expired"
```

### Prometheus监控（可选）
如需Prometheus监控，可集成第三方库：

```go
github.com/prometheus/client_golang
```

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