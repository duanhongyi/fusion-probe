package model

// RoutingResponse represents the API response structure for routing configuration
type RoutingResponse struct {
	RequestID  string       `json:"request_id" yaml:"request_id"`
	ServerTime int64        `json:"server_time" yaml:"server_time"`
	TTL        int          `json:"ttl" yaml:"ttl"`
	Strategy   Strategy     `json:"strategy" yaml:"strategy"`
	Pools      []Pool       `json:"pools" yaml:"pools"`
	Diagnostic *Diagnostic  `json:"diagnostic,omitempty" yaml:"diagnostic,omitempty"`
}

// Strategy defines the failover strategy
type Strategy struct {
	Failover  string  `json:"failover" yaml:"failover"`
	SwitchOn  []string `json:"switch_on" yaml:"switch_on"`
	Retry     *Retry   `json:"retry,omitempty" yaml:"retry,omitempty"`
}

// Retry defines retry behavior
type Retry struct {
	PerHost   int   `json:"per_host" yaml:"per_host"`
	BackoffMS []int `json:"backoff_ms" yaml:"backoff_ms"`
}

// Pool defines a pool of CDN endpoints
type Pool struct {
	Type         string                 `json:"type" yaml:"type"`
	Purpose      string                 `json:"purpose" yaml:"purpose"`
	Items        []Item                 `json:"items" yaml:"items"`
	Query        map[string]interface{} `json:"query,omitempty" yaml:"query,omitempty"`
}

// Item defines a single CDN endpoint
type Item struct {
	Host     string `json:"host" yaml:"host"`
	Priority int    `json:"priority" yaml:"priority"`
}

// Diagnostic contains diagnostic information
type Diagnostic struct {
	LiveOriginMode string `json:"live_origin_mode" yaml:"live_origin_mode"`
	ActiveOrigin   string `json:"active_origin" yaml:"active_origin"`
	Note           string `json:"note" yaml:"note"`
}