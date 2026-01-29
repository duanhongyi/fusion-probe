package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// 创建临时配置文件
	tempDir, err := os.MkdirTemp("", "config_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configContent := `
server:
  port: 8081
  read_timeout: 10s
  write_timeout: 10s
  idle_timeout: 30s 

routing:
  ttl: 60
  strategy:
    failover: "server"
    switch_on: ["http_5xx"]
    retry:
      per_host: 2
      backoff_ms: [100, 300]
  pools:
    - type: "vod_domain"
      purpose: "play"
      items:
        - host: "https://test.example.com"
          priority: 10
  diagnostic:
    live_origin_mode: "gateway"
    active_origin: "A"
    note: "test note"
  sign_expires: 3600
  sign_secret_key: "test_secret"

logging:
  level: "debug"
  format: "text"
`
	configPath := filepath.Join(tempDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	// 测试加载配置
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// 验证配置值
	if cfg.Server.Port != 8081 {
		t.Errorf("expected port 8081, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 10*time.Second {
		t.Errorf("expected read timeout 10s, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Routing.TTL != 60 {
		t.Errorf("expected ttl 60, got %d", cfg.Routing.TTL)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
	
	// 验证Debug模式
	if !cfg.IsDebugMode() {
		t.Error("expected debug mode to be true")
	}

	// 验证服务器地址
	if addr := cfg.GetServerAddress(); addr != ":8081" {
		t.Errorf("expected server address :8081, got %s", addr)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	// 创建空的临时配置文件
	tempDir, err := os.MkdirTemp("", "config_defaults_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configContent := `
routing:
  pools:
    - type: "vod_domain"
      purpose: "play"
      items:
        - host: "https://test.example.com"
          priority: 10
  sign_secret_key: "test_secret"
`
	configPath := filepath.Join(tempDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// 验证默认值
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Routing.TTL != 30 {
		t.Errorf("expected default ttl 30, got %d", cfg.Routing.TTL)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("expected default log level info, got %s", cfg.Logging.Level)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				Server: ServerConfig{
					Port:         8080,
					ReadTimeout:  time.Second,
					WriteTimeout: time.Second,
				},
				Routing: RoutingConfig{
					TTL: 30,
					Pools: []PoolConfig{
						{
							Type:    "vod",
							Purpose: "play",
							Items: []ItemConfig{
								{Host: "http://example.com", Priority: 1},
							},
						},
					},
					SignSecretKey: "secret",
				},
				Logging: LoggingConfig{Level: "info"},
			},
			wantErr: false,
		},
		{
			name: "invalid port",
			config: Config{
				Server: ServerConfig{Port: 70000},
			},
			wantErr: true,
		},
		{
			name: "missing pools",
			config: Config{
				Server: ServerConfig{
					Port:         8080,
					ReadTimeout:  time.Second,
					WriteTimeout: time.Second,
				},
				Routing: RoutingConfig{TTL: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			config: Config{
				Server: ServerConfig{
					Port:         8080,
					ReadTimeout:  time.Second,
					WriteTimeout: time.Second,
				},
				Routing: RoutingConfig{
					TTL: 30,
					Pools: []PoolConfig{
						{
							Type:    "vod",
							Purpose: "play",
							Items: []ItemConfig{
								{Host: "http://example.com", Priority: 1},
							},
						},
					},
					SignSecretKey: "secret",
				},
				Logging: LoggingConfig{Level: "invalid"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
