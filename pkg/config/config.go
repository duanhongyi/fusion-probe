package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Routing    RoutingConfig    `mapstructure:"routing"`
	Logging    LoggingConfig    `mapstructure:"logging"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
}

// ServerConfig contains server-related configuration
type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// RoutingConfig contains routing-related configuration
type RoutingConfig struct {
	RequestIDPrefix string            `mapstructure:"request_id_prefix"`
	TTL             int               `mapstructure:"ttl"`
	Strategy        StrategyConfig    `mapstructure:"strategy"`
	Pools           []PoolConfig      `mapstructure:"pools"`
	Diagnostic      DiagnosticConfig  `mapstructure:"diagnostic"`
}

// StrategyConfig defines the failover strategy
type StrategyConfig struct {
	Failover  string       `mapstructure:"failover"`
	SwitchOn  []string     `mapstructure:"switch_on"`
	Retry     RetryConfig  `mapstructure:"retry"`
}

// RetryConfig defines retry behavior
type RetryConfig struct {
	PerHost   int      `mapstructure:"per_host"`
	BackoffMS []int    `mapstructure:"backoff_ms"`
}

// PoolConfig defines a pool of CDN endpoints
type PoolConfig struct {
	Type          string                 `mapstructure:"type"`
	Purpose       string                 `mapstructure:"purpose"`
	Items         []ItemConfig           `mapstructure:"items"`
}

// ItemConfig defines a single CDN endpoint
type ItemConfig struct {
	Host     string                 `mapstructure:"host"`
	Priority int                    `mapstructure:"priority"`
	Tags     []string               `mapstructure:"tags"`
	Health   string                 `mapstructure:"health"`
	Cap      map[string]interface{} `mapstructure:"cap"`
}

// DiagnosticConfig contains diagnostic information
type DiagnosticConfig struct {
	LiveOriginMode string `mapstructure:"live_origin_mode"`
	ActiveOrigin   string `mapstructure:"active_origin"`
	Note           string `mapstructure:"note"`
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// MonitoringConfig contains monitoring configuration
type MonitoringConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Address string `mapstructure:"address"`
}

// LoadConfig loads the application configuration from config.yaml
func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "config.yaml"
	}
	
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")
	
	// 设置环境变量前缀
	viper.SetEnvPrefix("FP")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 应用默认值
	cfg.applyDefaults()
	
	return &cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	
	if c.Server.ReadTimeout <= 0 {
		return fmt.Errorf("invalid read timeout: %v", c.Server.ReadTimeout)
	}
	
	if c.Server.WriteTimeout <= 0 {
		return fmt.Errorf("invalid write timeout: %v", c.Server.WriteTimeout)
	}
	
	if c.Routing.TTL <= 0 {
		return fmt.Errorf("invalid routing TTL: %d", c.Routing.TTL)
	}
	
	if len(c.Routing.Pools) == 0 {
		return fmt.Errorf("no routing pools configured")
	}
	
	for i, pool := range c.Routing.Pools {
		if pool.Type == "" {
			return fmt.Errorf("pool %d: type is required", i)
		}
		if pool.Purpose == "" {
			return fmt.Errorf("pool %d: purpose is required", i)
		}
		if len(pool.Items) == 0 {
			return fmt.Errorf("pool %d: no items configured", i)
		}
		
		for j, item := range pool.Items {
			if item.Host == "" {
				return fmt.Errorf("pool %d item %d: host is required", i, j)
			}
			if item.Priority < 0 {
				return fmt.Errorf("pool %d item %d: priority must be non-negative", i, j)
			}
		}
	}
	
	if c.Logging.Level != "" {
		validLevels := []string{"debug", "info", "warn", "error"}
		valid := false
		for _, level := range validLevels {
			if c.Logging.Level == level {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid log level: %s", c.Logging.Level)
		}
	}
	
	if c.Monitoring.Enabled && c.Monitoring.Address == "" {
		return fmt.Errorf("monitoring address is required when monitoring is enabled")
	}
	
	return nil
}

// applyDefaults applies default values to the configuration
func (c *Config) applyDefaults() {
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Server.IdleTimeout == 0 {
		c.Server.IdleTimeout = 60 * time.Second
	}
	
	if c.Routing.TTL == 0 {
		c.Routing.TTL = 30
	}
	if c.Routing.RequestIDPrefix == "" {
		c.Routing.RequestIDPrefix = "fp"
	}
	if c.Routing.Strategy.Failover == "" {
		c.Routing.Strategy.Failover = "client"
	}
	if len(c.Routing.Strategy.SwitchOn) == 0 {
		c.Routing.Strategy.SwitchOn = []string{"dns_error", "tcp_timeout", "http_5xx", "m3u8_stuck"}
	}
	if c.Routing.Strategy.Retry.PerHost == 0 {
		c.Routing.Strategy.Retry.PerHost = 1
	}
	if len(c.Routing.Strategy.Retry.BackoffMS) == 0 {
		c.Routing.Strategy.Retry.BackoffMS = []int{200, 500}
	}
	
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "json"
	}
	
	if c.Monitoring.Enabled && c.Monitoring.Address == "" {
		c.Monitoring.Address = ":9090"
	}
}

// GetServerAddress returns the server address in host:port format
func (c *Config) GetServerAddress() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

// IsDebugMode returns true if debug logging is enabled
func (c *Config) IsDebugMode() bool {
	return strings.EqualFold(c.Logging.Level, "debug")
}