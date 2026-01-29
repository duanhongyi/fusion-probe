package model

import (
	"encoding/json"
	"testing"
)

func TestRoutingResponseJSON(t *testing.T) {
	resp := RoutingResponse{
		RequestID: "req_123",
		ServerTime: 1234567890,
		TTL: 30,
		Strategy: Strategy{
			Failover: "client",
			SwitchOn: []string{"error"},
			Retry: &Retry{
				PerHost: 1,
				BackoffMS: []int{100},
			},
		},
		Pools: []Pool{
			{
				Type: "vod",
				Purpose: "play",
				Items: []Item{
					{Host: "h1", Priority: 10, Extra: "e1"},
				},
			},
		},
		Diagnostic: &Diagnostic{
			Note: "test",
		},
	}

	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded RoutingResponse
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.RequestID != resp.RequestID {
		t.Errorf("expected %s, got %s", resp.RequestID, decoded.RequestID)
	}
	if decoded.Strategy.Retry == nil {
		t.Error("expected retry config, got nil")
	}
}

func TestRoutingResponseOmitEmpty(t *testing.T) {
	resp := RoutingResponse{
		RequestID: "req_123",
		ServerTime: 1234567890,
		TTL: 30,
	}
	// Retry 和 Diagnostic 未设置，应为 nil

	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	jsonStr := string(b)
	if contains(jsonStr, "retry") {
		t.Error("expected retry to be omitted")
	}
	if contains(jsonStr, "diagnostic") {
		t.Error("expected diagnostic to be omitted")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && len(s)-len(substr) >= 0 && 
		// 简单模拟 strings.Contains
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}()
}
