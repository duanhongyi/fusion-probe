package main_test

import (
"os"
"path/filepath"
"testing"

"fusion-probe/pkg/config"
"fusion-probe/pkg/service"
)

// 集成测试：端到端验证
func TestIntegration(t *testing.T) {
// 1. 创建临时配置文件
tempDir, err := os.MkdirTemp("", "integration_test")
if err != nil {
t.Fatalf("failed to create temp dir: %v", err)
}
defer os.RemoveAll(tempDir)

configContent := `
server:
  port: 0  # 随机端口
  read_timeout: 1s
  write_timeout: 1s
  idle_timeout: 1s

routing:
  ttl: 30
  strategy:
    failover: "client"
    switch_on: ["http_5xx"]
    retry:
      per_host: 1
      backoff_ms: [100]
  pools:
    - type: "vod"
      purpose: "play"
      items:
        - host: "http://vod.example.com"
          priority: 10
  sign_expires: 3600
  sign_secret_key: "integration_secret"

logging:
  level: "error"
`
configPath := filepath.Join(tempDir, "config.yaml")
if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
t.Fatalf("failed to write config file: %v", err)
}

// 2. 加载配置并初始化应用
cfg, err := config.LoadConfig(configPath)
if err != nil {
t.Fatalf("failed to load config: %v", err)
}

routingService := service.NewRoutingService(cfg)

// 3. 验证服务层逻辑集成
resp := routingService.GetRoutingConfig()

if resp.TTL != 30 {
t.Errorf("expected ttl 30, got %d", resp.TTL)
}

if len(resp.Pools) != 1 {
t.Errorf("expected 1 pool, got %d", len(resp.Pools))
}

if resp.Pools[0].Type != "vod" {
t.Errorf("expected pool type vod, got %s", resp.Pools[0].Type)
}

// 验证 Item Extra 生成
item := resp.Pools[0].Items[0]
if item.Extra == "" {
t.Error("expected extra to be generated")
}

// 验证缓存的一致性
resp2 := routingService.GetRoutingConfig()
if resp.RequestID != resp2.RequestID {
t.Errorf("expected cached response with same ID, got %s vs %s", resp.RequestID, resp2.RequestID)
}
}

// TestConfigToServiceFlow 验证从配置文件加载到服务生成的完整流程
func TestConfigToServiceFlow(t *testing.T) {
// 1. 模拟配置文件
content := `
routing:
  ttl: 10
  sign_secret_key: "flow_test"
  pools:
    - type: "live"
      purpose: "play"
      items:
        - host: "h1"
          priority: 1
`
tmpfile, err := os.CreateTemp("", "config.yaml")
if err != nil {
t.Fatal(err)
}
defer os.Remove(tmpfile.Name())

if _, err := tmpfile.Write([]byte(content)); err != nil {
t.Fatal(err)
}
if err := tmpfile.Close(); err != nil {
t.Fatal(err)
}

// 2. 加载
cfg, err := config.LoadConfig(tmpfile.Name())
if err != nil {
t.Fatalf("LoadConfig: %v", err)
}

// 3. 服务初始化
svc := service.NewRoutingService(cfg)

// 4. 获取配置
resp := svc.GetRoutingConfig()

// 5. 验证关键数据流
if resp.TTL != 10 {
t.Errorf("TTL mismatch: want 10, got %d", resp.TTL)
}
if len(resp.Pools) != 1 || resp.Pools[0].Type != "live" {
t.Errorf("Pool mismatch")
}

// 6. 验证签名密钥是否生效 (间接验证)
if resp.Pools[0].Items[0].Extra == "" {
t.Error("Extra field missing")
}
}
