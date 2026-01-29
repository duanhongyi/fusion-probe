package service

import (
	"strings"
	"testing"
	"time"

	"fusion-probe/pkg/config"
)

func createTestConfig() *config.Config {
	return &config.Config{
		Routing: config.RoutingConfig{
			RequestIDPrefix: "test",
			TTL:            1,
			SignExpires:    3600,
			SignSecretKey:  "test_secret",
			Strategy: config.StrategyConfig{
				Failover: "client",
				SwitchOn: []string{"http_5xx"},
				Retry: config.RetryConfig{
					PerHost:   1,
					BackoffMS: []int{100},
				},
			},
			Pools: []config.PoolConfig{
				{
					Type:    "vod",
					Purpose: "play",
					Items: []config.ItemConfig{
						{Host: "http://example.com", Priority: 10},
					},
				},
				// 无效的池配置测试用
				{
					Type: "",
					Purpose: "play",
				},
			},
			Diagnostic: config.DiagnosticConfig{
				LiveOriginMode: "gateway",
			},
		},
	}
}

func TestNewRoutingService(t *testing.T) {
	cfg := createTestConfig()
	svc := NewRoutingService(cfg)
	
	if svc == nil {
		t.Fatal("expected service instance, got nil")
	}
}

func TestGetRoutingConfig(t *testing.T) {
	cfg := createTestConfig()
	svc := NewRoutingService(cfg)
	
	// 第一次获取（生成新配置）
	resp1 := svc.GetRoutingConfig()
	
	if !strings.HasPrefix(resp1.RequestID, "test_") {
		t.Errorf("expected request_id prefix 'test_', got %s", resp1.RequestID)
	}
	
	if resp1.TTL != 1 {
		t.Errorf("expected ttl 1, got %d", resp1.TTL)
	}
	
	if len(resp1.Pools) != 1 {
		t.Errorf("expected 1 valid pool, got %d", len(resp1.Pools))
	}
	
	// 检查 Item Extra 字段
	if len(resp1.Pools[0].Items) > 0 {
		extra := resp1.Pools[0].Items[0].Extra
		if !strings.Contains(extra, "expires=") || !strings.Contains(extra, "sign=") {
			t.Errorf("expected extra contains expires and sign, got %s", extra)
		}
	}
	
	// 第二次获取（应该命中缓存）
	resp2 := svc.GetRoutingConfig()
	if resp1 != resp2 {
		t.Error("expected cached response")
	}
	
	// 等待缓存过期
	time.Sleep(1100 * time.Millisecond)
	
	// 第三次获取（重新生成）
	resp3 := svc.GetRoutingConfig()
	if resp1 == resp3 {
		t.Error("expected new response after cache expiration")
	}
}

func TestBuildDiagnostic(t *testing.T) {
	// 测试有诊断信息
	cfg := createTestConfig()
	svc := NewRoutingService(cfg)
	resp := svc.GetRoutingConfig()
	
	if resp.Diagnostic == nil {
		t.Error("expected diagnostic info, got nil")
	} else if resp.Diagnostic.LiveOriginMode != "gateway" {
		t.Errorf("expected mode gateway, got %s", resp.Diagnostic.LiveOriginMode)
	}
	
	// 测试无诊断信息
	cfgNoDiag := createTestConfig()
	cfgNoDiag.Routing.Diagnostic = config.DiagnosticConfig{}
	svcNoDiag := NewRoutingService(cfgNoDiag)
	respNoDiag := svcNoDiag.GetRoutingConfig()
	
	if respNoDiag.Diagnostic != nil {
		t.Error("expected nil diagnostic, got object")
	}
}

func TestRequestIDGenerator(t *testing.T) {
	gen := &requestIDGenerator{prefix: "test"}
	
	id1 := gen.generate()
	id2 := gen.generate()
	
	if id1 == id2 {
		t.Error("generated duplicate IDs")
	}
	
	if !strings.HasPrefix(id1, "test_") {
		t.Error("ID missing prefix")
	}
}

func TestGenerateExtra(t *testing.T) {
	cfg := createTestConfig()
	svc := NewRoutingService(cfg)
	
	extra := svc.generateExtra()
	if !strings.Contains(extra, "expires=") || !strings.Contains(extra, "sign=") {
		t.Errorf("invalid extra format: %s", extra)
	}
}
