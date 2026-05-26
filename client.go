package parseable

import (
	"net/http"
	"time"
)

type Config struct {
	URL      string
	Username string
	Password string
	Timeout  time.Duration // optional, default 10s
}

type Client struct {
	config     Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}
