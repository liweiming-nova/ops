package output

import (
	"context"
	"fmt"
	"sync"

	"gopkg.in/natefinch/lumberjack.v2"
)

// FileOutputConfig 文件输出配置
type FileOutputConfig struct {
	Filename   string `toml:"filename"`    // 日志文件路径
	MaxSize    int    `toml:"max_size"`    // 单个文件最大大小（MB）
	MaxBackups int    `toml:"max_backups"` // 保留的旧文件数量
	MaxAge     int    `toml:"max_age"`     // 保留天数
	Compress   bool   `toml:"compress"`    // 是否压缩旧文件
}

// FileOutput 文件输出适配器
type FileOutput struct {
	writer *lumberjack.Logger
	mu     sync.Mutex
}

// NewFileOutput 创建文件输出适配器
func NewFileOutput(config FileOutputConfig) (*FileOutput, error) {
	if config.Filename == "" {
		return nil, fmt.Errorf("filename is required")
	}

	// 设置默认值
	if config.MaxSize == 0 {
		config.MaxSize = 100 // 默认 100MB
	}
	if config.MaxBackups == 0 {
		config.MaxBackups = 3 // 默认保留 3 个备份
	}
	if config.MaxAge == 0 {
		config.MaxAge = 28 // 默认保留 28 天
	}

	lj := &lumberjack.Logger{
		Filename:   config.Filename,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}

	return &FileOutput{
		writer: lj,
	}, nil
}

// Output 输出内容到文件
func (f *FileOutput) Output(ctx context.Context, stdouts []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, line := range stdouts {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if _, err := fmt.Fprintln(f.writer, line); err != nil {
				return fmt.Errorf("failed to write to file: %w", err)
			}
		}
	}
	return nil
}

// Write 实现 io.Writer 接口，用于直接写入
func (f *FileOutput) Write(p []byte) (n int, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.writer.Write(p)
}

// Close 关闭文件输出
func (f *FileOutput) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.writer.Close()
}
