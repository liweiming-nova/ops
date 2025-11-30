package alert

import (
	"context"
	"fmt"

	"github.com/BurntSushi/toml"
)

// Adapter 告警适配器接口
type Adapter interface {
	// Alert 处理告警，返回是否匹配到告警规则
	Alert(ctx context.Context, line string) (bool, error)
	// Close 关闭适配器
	Close() error
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled bool              `toml:"enabled"` // 是否启用告警
	Type    string            `toml:"type"`    // 告警类型：email, feishu 等
	Rules   []Rule            `toml:"rules"`   // 告警规则列表
	Email   EmailAlertConfig  `toml:"email"`   // 邮箱告警配置
	Feishu  FeishuAlertConfig `toml:"feishu"`  // 飞书告警配置
}

// Rule 告警规则
type Rule struct {
	Name        string `toml:"name"`        // 规则名称
	Pattern     string `toml:"pattern"`     // 正则表达式模式
	Description string `toml:"description"` // 规则描述
	Level       string `toml:"level"`       // 告警级别：info, warning, error, critical
}

// GetAdapter 根据配置文件创建告警适配器
func GetAdapter(configFilePath string) (Adapter, error) {
	var config AlertConfig

	// 读取配置文件
	if configFilePath != "" {
		if _, err := toml.DecodeFile(configFilePath, &config); err != nil {
			return nil, fmt.Errorf("failed to decode alert config: %w", err)
		}
	}

	return NewAdapterFromConfig(config)
}

// NewAdapterFromConfig 根据配置创建告警适配器
func NewAdapterFromConfig(config AlertConfig) (Adapter, error) {
	// 如果未启用告警，返回空适配器
	if !config.Enabled {
		return NewNoOpAdapter(), nil
	}

	// 根据类型创建适配器
	switch config.Type {
	case "email":
		return NewEmailAdapter(config.Email, config.Rules)
	case "feishu":
		return NewFeishuAdapter(config.Feishu, config.Rules)
	case "regex", "":
		// 默认使用正则表达式告警适配器（兼容旧配置）
		return NewRegexAdapter(config.Rules)
	default:
		return nil, fmt.Errorf("unsupported alert type: %s", config.Type)
	}
}
