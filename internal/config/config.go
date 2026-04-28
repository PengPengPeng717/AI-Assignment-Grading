package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server           ServerConfig           `yaml:"server"`
	Database         DatabaseConfig         `yaml:"database"`
	ExternalServices ExternalServicesConfig `yaml:"external_services"`
	Retry            RetryConfig            `yaml:"retry"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	DBName       string `yaml:"dbname"`
	Charset      string `yaml:"charset"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type ExternalServicesConfig struct {
	BaseURL    string `yaml:"base_url"`
	LayoutQPS  int    `yaml:"layout_qps"`
	OCRQPS     int    `yaml:"ocr_qps"`
	SolveQPS   int    `yaml:"solve_qps"`
	GradeQPS   int    `yaml:"grade_qps"`
	TimeoutSec int    `yaml:"timeout_seconds"`
	MaxRetries int    `yaml:"max_retries"`
}

type RetryConfig struct {
	BackoffBaseMs int `yaml:"backoff_base_ms"`
	MaxRetries    int `yaml:"max_retries"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}
