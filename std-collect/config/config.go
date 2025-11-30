package config

import (
	"fmt"

	"collet/alert"
	"collet/output"

	"github.com/BurntSushi/toml"
)

// Config 统一配置结构
type Config struct {
	Output output.OutputConfig `toml:"output"` // 输出配置
	Alert  alert.AlertConfig   `toml:"alert"`  // 告警配置
}

// LoadConfig 从文件加载配置
func LoadConfig(configFilePath string) (*Config, error) {
	var config Config

	if configFilePath == "" {
		return &config, nil
	}

	if _, err := toml.DecodeFile(configFilePath, &config); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	return &config, nil
}
