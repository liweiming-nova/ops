package output

import (
	"context"
	"fmt"

	"github.com/BurntSushi/toml"
)

// Adapter 输出适配器接口
type Adapter interface {
	Output(ctx context.Context, stdouts []string) error
}

// OutputConfig 输出配置
type OutputConfig struct {
	Type string           `toml:"type"` // 输出类型：file, es 等
	File FileOutputConfig `toml:"file"` // 文件输出配置
	// ES     ESOutputConfig    `toml:"es"`     // ES 输出配置（未来扩展）
}

// GetAdapter 根据类型和配置文件创建适配器
func GetAdapter(outputType string, configFilePath string) (Adapter, error) {
	var config OutputConfig

	// 读取配置文件
	if configFilePath != "" {
		if _, err := toml.DecodeFile(configFilePath, &config); err != nil {
			return nil, fmt.Errorf("failed to decode config file: %w", err)
		}
	}

	// 如果命令行指定了类型，优先使用命令行参数
	if outputType != "" {
		config.Type = outputType
	}

	return NewAdapterFromConfig(config)
}

// NewAdapterFromConfig 根据配置创建适配器
func NewAdapterFromConfig(config OutputConfig) (Adapter, error) {
	// 根据类型创建适配器
	switch config.Type {
	case "file":
		return NewFileOutput(config.File)
	// case "es":
	// 	return NewESOutput(config.ES)
	default:
		return nil, fmt.Errorf("unsupported output type: %s", config.Type)
	}
}
