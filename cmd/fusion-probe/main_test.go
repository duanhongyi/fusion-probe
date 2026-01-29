package main

import (
	"log/slog"
	"os"
	"testing"
)

func TestSetupLogger(t *testing.T) {
	tests := []struct {
		level    string
		expected slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
		{"invalid", slog.LevelInfo}, // Default fallback
	}

	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			setupLogger(tt.level)
			// 这里很难直接验证全局 logger 的级别，
			// 但我们可以确保函数运行不会 panic
			// 实际项目中可能需要更复杂的 mocking 或检查 os.Stdout
		})
	}
}

func TestMainInit(t *testing.T) {
	// 验证 init 函数是否正确注册了 flag
	flag := rootCmd.PersistentFlags().Lookup("config")
	if flag == nil {
		t.Error("expected config flag to be registered")
	}
	if flag.DefValue != "config.yaml" {
		t.Errorf("expected default value config.yaml, got %s", flag.DefValue)
	}
}

func TestRunServeFail(t *testing.T) {
	// 指向一个不存在的配置文件，验证是否报错
	cfgFile = "non_existent_config.yaml"
	err := runServe(rootCmd, []string{})
	if err == nil {
		t.Error("expected error when loading non-existent config")
	}
}

func TestMainExec(t *testing.T) {
	// 保存原始 args
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	
	// 设置 args 以触发帮助命令，避免真实运行
	os.Args = []string{"fusion-probe", "--help"}
	
	// 在测试中运行 main 通常是不推荐的，因为它会调用 os.Exit
	// 但我们可以调用 rootCmd.Execute
	if err := rootCmd.Execute(); err != nil {
		t.Errorf("expected no error for help command, got %v", err)
	}
}
