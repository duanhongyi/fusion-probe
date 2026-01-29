package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fusion-probe/pkg/config"
	"fusion-probe/pkg/model"
	"fusion-probe/pkg/service"
)

func createTestServer() *Server {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: 8080,
		},
		Routing: config.RoutingConfig{
			TTL: 30,
			SignExpires: 3600,
			SignSecretKey: "test_secret",
			Strategy: config.StrategyConfig{
				Failover: "client",
			},
			Pools: []config.PoolConfig{
				{
					Type:    "vod",
					Purpose: "play",
					Items: []config.ItemConfig{
						{Host: "http://example.com", Priority: 10},
					},
				},
			},
		},
		Logging: config.LoggingConfig{
			Level: "error",
		},
	}
	routingService := service.NewRoutingService(cfg)
	return NewServer(cfg, routingService)
}

func TestHealthHandler(t *testing.T) {
	server := createTestServer()
	
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("expected status ok, got %v", response["status"])
	}
}

func TestSignHandler(t *testing.T) {
	server := createTestServer()
	
	// 测试正常签名
	now := time.Now().Unix()
	expires := now + 3600
	secret := "test_secret"
	hashInput := fmt.Sprintf("%d%s", expires, secret)
	hash := sha256.Sum256([]byte(hashInput))
	expectedSign := hex.EncodeToString(hash[:])

	tests := []struct {
		name       string
		expires    string
		sign       string
		statusCode int
	}{
		{
			name:       "valid signature",
			expires:    fmt.Sprintf("%d", expires),
			sign:       expectedSign,
			statusCode: http.StatusOK,
		},
		{
			name:       "missing parameters",
			expires:    "",
			sign:       "",
			statusCode: http.StatusForbidden,
		},
		{
			name:       "invalid expires",
			expires:    "invalid",
			sign:       expectedSign,
			statusCode: http.StatusForbidden,
		},
		{
			name:       "expired timestamp",
			expires:    fmt.Sprintf("%d", now-100),
			sign:       expectedSign, // Sign doesn't match effectively for new timestamp, but check logic comes first
			statusCode: http.StatusForbidden,
		},
		{
			name:       "invalid signature",
			expires:    fmt.Sprintf("%d", expires),
			sign:       "invalid_signature",
			statusCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/api/v1/sign"
			if tt.expires != "" || tt.sign != "" {
				url += fmt.Sprintf("?expires=%s&sign=%s", tt.expires, tt.sign)
			}
			
			req, _ := http.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			if w.Code != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, w.Code)
			}
		})
	}
}

func TestGetRoutingConfigHandler(t *testing.T) {
	server := createTestServer()
	
	req, _ := http.NewRequest("GET", "/api/v1/routing-config", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response model.RoutingResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.RequestID == "" {
		t.Error("expected request_id to be present")
	}
	if len(response.Pools) != 1 {
		t.Errorf("expected 1 pool, got %d", len(response.Pools))
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	server := createTestServer()
	
	// 测试未提供 Request ID
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	
	if w.Header().Get("X-Request-ID") == "" {
		t.Error("expected generated X-Request-ID header")
	}

	// 测试自定义 Request ID
	customID := "custom-request-id"
	req, _ = http.NewRequest("GET", "/health", nil)
	req.Header.Set("X-Request-ID", customID)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	
	if w.Header().Get("X-Request-ID") != customID {
		t.Errorf("expected X-Request-ID %s, got %s", customID, w.Header().Get("X-Request-ID"))
	}
}
