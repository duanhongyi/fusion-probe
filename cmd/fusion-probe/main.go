package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"fusion-probe/pkg/config"
	"fusion-probe/pkg/handler"
	"fusion-probe/pkg/service"
)

var (
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "fusion-probe",
		Short: "A multi-source routing configuration distribution service",
		Long: `Fusion Probe is a service for distributing multi-source routing configurations.
It provides a unified API for clients to fetch routing strategies and configurations.`,
		RunE: runServe,
	}
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Failed to execute command: %v", err)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "config.yaml", "config file path")
}

func runServe(cmd *cobra.Command, args []string) error {
	// 加载配置
	cfg, err := config.LoadConfig(cfgFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	
	// 设置日志（使用配置文件中的日志级别）
	setupLogger(cfg.Logging.Level)
	
	// 验证配置
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	
	// 初始化服务
	routingService := service.NewRoutingService(cfg)
	
	// 创建HTTP服务器
	srv := handler.NewServer(cfg, routingService)
	
	// 启动服务器
	go func() {
		slog.Info("Starting server", "port", cfg.Server.Port, "log_level", cfg.Logging.Level)
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()
	
	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	// 优雅关闭
	slog.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		return err
	}
	
	slog.Info("Server exited")
	return nil
}

func setupLogger(level string) {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)
}