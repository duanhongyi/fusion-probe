package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"fusion-probe/pkg/config"
	"fusion-probe/pkg/service"
)

// Server represents the HTTP server
type Server struct {
	router *gin.Engine
	config *config.Config
	srv    *http.Server
}

// NewServer creates a new HTTP server
func NewServer(cfg *config.Config, routingService *service.RoutingService) *Server {
	if !cfg.IsDebugMode() {
		gin.SetMode(gin.ReleaseMode)
	}
	
	router := gin.New()
	
	// 添加中间件
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware())
	router.Use(requestIDMiddleware())
	
	// 健康检查端点
	router.GET("/health", healthHandler)
	
	// API路由组
	apiV1 := router.Group("/api/v1")
	{
		apiV1.GET("/sign", signHandler(cfg))
		apiV1.GET("/routing-config", getRoutingConfigHandler(routingService))
	}
	
	srv := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
	
	return &Server{
		router: router,
		config: cfg,
		srv:    srv,
	}
}



// Start starts the HTTP server
func (s *Server) Start() error {
	slog.Info("Starting HTTP server", "address", s.srv.Addr)
	return s.srv.ListenAndServe()
}

// Shutdown gracefully shuts down the HTTP server
func (s *Server) Shutdown(ctx context.Context) error {
	slog.Info("Shutting down HTTP server")
	return s.srv.Shutdown(ctx)
}

// 中间件
func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		
		c.Next()
		
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		
		if raw != "" {
			path = path + "?" + raw
		}
		
		slog.Info("HTTP request",
			"client_ip", clientIP,
			"method", method,
			"path", path,
			"status", statusCode,
			"latency", latency,
			"user_agent", c.Request.UserAgent(),
		)
	}
}

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("req_%d", time.Now().UnixNano())
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// 处理器函数
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"message": "Fusion Probe service is running",
		"timestamp": time.Now().Unix(),
	})
}

func getRoutingConfigHandler(service *service.RoutingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		config := service.GetRoutingConfig()
		// 使用 JSON 序列化器，并设置 EscapeHTML: false 避免对 & 字符进行转义
		c.PureJSON(http.StatusOK, config)
	}
}

func signHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		expiresStr := c.Query("expires")
		signStr := c.Query("sign")

		if expiresStr == "" || signStr == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "missing expires or sign parameter"})
			return
		}

		expires, err := strconv.ParseInt(expiresStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid expires parameter"})
			return
		}

		now := time.Now().Unix()
		if now > expires {
			c.JSON(http.StatusForbidden, gin.H{"error": "request expired"})
			return
		}

		if cfg.Routing.SignSecretKey == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "sign_secret_key not configured"})
			return
		}

		hashInput := fmt.Sprintf("%d%s", expires, cfg.Routing.SignSecretKey)
		hash := sha256.Sum256([]byte(hashInput))
		expectedSign := hex.EncodeToString(hash[:])

		if signStr != expectedSign {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid signature"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}