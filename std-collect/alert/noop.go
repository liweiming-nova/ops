package alert

import "context"

// NoOpAdapter 空操作适配器（告警未启用时使用）
type NoOpAdapter struct{}

// NewNoOpAdapter 创建空操作适配器
func NewNoOpAdapter() *NoOpAdapter {
	return &NoOpAdapter{}
}

// Alert 不执行任何操作
func (n *NoOpAdapter) Alert(ctx context.Context, line string) (bool, error) {
	return false, nil
}

// Close 不执行任何操作
func (n *NoOpAdapter) Close() error {
	return nil
}

