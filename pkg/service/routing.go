package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"fusion-probe/pkg/config"
	"fusion-probe/pkg/model"
)

// RoutingService handles routing configuration logic
type RoutingService struct {
	config     *config.Config
	cache      *routingCache
	requestID  *requestIDGenerator
}

// routingCache provides simple in-memory caching
type routingCache struct {
	mu      sync.RWMutex
	configs map[string]*model.RoutingResponse
}

// requestIDGenerator generates unique request IDs
type requestIDGenerator struct {
	prefix string
	mu     sync.Mutex
	counter uint64
}

// NewRoutingService creates a new routing service
func NewRoutingService(cfg *config.Config) *RoutingService {
	return &RoutingService{
		config: cfg,
		cache: &routingCache{
			configs: make(map[string]*model.RoutingResponse),
		},
		requestID: &requestIDGenerator{
			prefix: cfg.Routing.RequestIDPrefix,
		},
	}
}

// GetRoutingConfig returns the routing configuration
func (s *RoutingService) GetRoutingConfig() *model.RoutingResponse {
	cacheKey := "default"
	
	// 尝试从缓存获取
	if cached := s.cache.get(cacheKey); cached != nil {
		slog.Debug("Returning cached routing config")
		return cached
	}
	
	// 构建新的响应
	response := s.buildResponse(s.config.Routing.TTL)
	
	// 缓存响应
	s.cache.set(cacheKey, response, s.config.Routing.TTL)
	
	slog.Debug("Generated new routing config", "request_id", response.RequestID)
	return response
}

// buildResponse builds the routing response
func (s *RoutingService) buildResponse(ttl int) *model.RoutingResponse {
	return &model.RoutingResponse{
		RequestID:  s.requestID.generate(),
		ServerTime: time.Now().Unix(),
		TTL:        ttl,
		Strategy:   s.buildStrategy(),
		Pools:      s.buildPools(),
		Diagnostic: s.buildDiagnostic(),
	}
}

// buildStrategy builds the strategy configuration
func (s *RoutingService) buildStrategy() model.Strategy {
	return model.Strategy{
		Failover: s.config.Routing.Strategy.Failover,
		SwitchOn: s.config.Routing.Strategy.SwitchOn,
		Retry: &model.Retry{
			PerHost:   s.config.Routing.Strategy.Retry.PerHost,
			BackoffMS: s.config.Routing.Strategy.Retry.BackoffMS,
		},
	}
}

// buildPools converts config pools to response pools
func (s *RoutingService) buildPools() []model.Pool {
	pools := make([]model.Pool, 0, len(s.config.Routing.Pools))
	
	for _, poolCfg := range s.config.Routing.Pools {
		if !s.isPoolValid(poolCfg) {
			slog.Warn("Skipping invalid pool", "pool_type", poolCfg.Type)
			continue
		}
		
		items := s.buildPoolItems(poolCfg.Items)
		if len(items) == 0 {
			slog.Warn("Pool has no valid items", "pool_type", poolCfg.Type)
			continue
		}
		
		pool := model.Pool{
			Type:    poolCfg.Type,
			Purpose: poolCfg.Purpose,
			Items:   items,
		}
		
		pools = append(pools, pool)
	}
	
	return pools
}

// isPoolValid validates a pool configuration
func (s *RoutingService) isPoolValid(pool config.PoolConfig) bool {
	if pool.Type == "" || pool.Purpose == "" {
		return false
	}
	return true
}

// buildPoolItems builds pool items from configuration
func (s *RoutingService) buildPoolItems(itemsCfg []config.ItemConfig) []model.Item {
	items := make([]model.Item, 0, len(itemsCfg))
	
	for _, itemCfg := range itemsCfg {
		if !s.isItemValid(itemCfg) {
			continue
		}
		
		items = append(items, model.Item{
			Host:     itemCfg.Host,
			Priority: itemCfg.Priority,
			Extra:    s.generateExtra(),
		})
	}
	
	return items
}

// isItemValid validates an item configuration
func (s *RoutingService) isItemValid(item config.ItemConfig) bool {
	if item.Host == "" || item.Priority < 0 {
		return false
	}
	return true
}

// buildDiagnostic converts config diagnostic to response diagnostic
func (s *RoutingService) buildDiagnostic() *model.Diagnostic {
	if s.config.Routing.Diagnostic.LiveOriginMode == "" && 
	   s.config.Routing.Diagnostic.ActiveOrigin == "" && 
	   s.config.Routing.Diagnostic.Note == "" {
		return nil
	}
	
	return &model.Diagnostic{
		LiveOriginMode: s.config.Routing.Diagnostic.LiveOriginMode,
		ActiveOrigin:   s.config.Routing.Diagnostic.ActiveOrigin,
		Note:           s.config.Routing.Diagnostic.Note,
	}
}

// 缓存方法

func (c *routingCache) get(key string) *model.RoutingResponse {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.configs[key]
}

func (c *routingCache) set(key string, config *model.RoutingResponse, ttl int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.configs[key] = config
	
	// 设置过期时间后清理缓存
	go func() {
		time.Sleep(time.Duration(ttl) * time.Second)
		c.mu.Lock()
		delete(c.configs, key)
		c.mu.Unlock()
	}()
}

// 请求ID生成器方法

func (g *requestIDGenerator) generate() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	g.counter++
	timestamp := time.Now().UnixNano()
	
	bytes := make([]byte, 4)
	rand.Read(bytes)
	
	return fmt.Sprintf("%s_%x_%d_%x", g.prefix, timestamp, g.counter, bytes)
}

// generateExtra 生成 expires 和 sign 并拼成 extra 字符串
func (s *RoutingService) generateExtra() string {
	now := time.Now().Unix()
	expires := now + s.config.Routing.SignExpires
	hashInput := fmt.Sprintf("%d%s", expires, s.config.Routing.SignSecretKey)
	hash := sha256.Sum256([]byte(hashInput))
	sign := hex.EncodeToString(hash[:])
	return fmt.Sprintf("expires=%d&sign=%s", expires, sign)
}