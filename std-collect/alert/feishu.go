package alert

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"
)

// FeishuAlertConfig 飞书告警配置
type FeishuAlertConfig struct {
	WebhookURL string `toml:"webhook_url"` // 飞书 Webhook URL
	Secret     string `toml:"secret"`      // 飞书签名密钥（可选）
	Title      string `toml:"title"`       // 消息标题模板
	Template   string `toml:"template"`    // 消息内容模板
}

// FeishuAdapter 飞书告警适配器
type FeishuAdapter struct {
	config FeishuAlertConfig
	rules  []CompiledRule
	mu     sync.RWMutex
}

// NewFeishuAdapter 创建飞书告警适配器
func NewFeishuAdapter(config FeishuAlertConfig, rules []Rule) (*FeishuAdapter, error) {
	// 编译规则
	compiledRules := make([]CompiledRule, 0, len(rules))
	for _, rule := range rules {
		if rule.Pattern == "" {
			continue
		}

		regex, err := regexp.Compile(rule.Pattern)
		if err != nil {
			return nil, fmt.Errorf("编译正则表达式失败 [%s]: %w", rule.Name, err)
		}

		compiledRules = append(compiledRules, CompiledRule{
			Rule:  rule,
			Regex: regex,
		})
	}

	if len(compiledRules) == 0 {
		return nil, fmt.Errorf("没有有效的告警规则")
	}

	// TODO: 验证飞书配置有效性
	// if config.WebhookURL == "" {
	// 	return nil, fmt.Errorf("webhook_url is required")
	// }

	return &FeishuAdapter{
		config: config,
		rules:  compiledRules,
	}, nil
}

// Alert 处理告警，先匹配规则，匹配成功则发送飞书消息
func (f *FeishuAdapter) Alert(ctx context.Context, line string) (bool, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	// 使用正则表达式匹配规则
	for i := range f.rules {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
			if f.rules[i].Regex.MatchString(line) {
				// 更新匹配统计
				f.mu.RUnlock()
				f.mu.Lock()
				f.rules[i].LastMatched = time.Now()
				f.rules[i].MatchCount++
				matchedRule := f.rules[i]
				f.mu.Unlock()
				f.mu.RLock()

				// 匹配成功，发送飞书消息
				if err := f.sendFeishuMessage(ctx, matchedRule, line); err != nil {
					return true, fmt.Errorf("发送飞书消息失败: %w", err)
				}
				return true, nil
			}
		}
	}

	return false, nil
}

// sendFeishuMessage 发送飞书消息
func (f *FeishuAdapter) sendFeishuMessage(ctx context.Context, rule CompiledRule, line string) error {
	// TODO: 实现飞书消息发送逻辑
	// 1. 构建飞书消息内容（使用模板）
	// 2. 计算签名（如果配置了 secret）
	// 3. 发送 HTTP POST 请求到 Webhook URL

	// 临时实现：只打印日志
	fmt.Printf("[FEISHU-ALERT] [%s] %s: %s\n", rule.Rule.Level, rule.Rule.Name, line)
	if rule.Rule.Description != "" {
		fmt.Printf("  描述: %s\n", rule.Rule.Description)
	}
	fmt.Printf("  Webhook: %s\n", f.config.WebhookURL)
	return nil
}

// GetStats 获取告警统计信息
func (f *FeishuAdapter) GetStats() []RuleStats {
	f.mu.RLock()
	defer f.mu.RUnlock()

	stats := make([]RuleStats, len(f.rules))
	for i, rule := range f.rules {
		stats[i] = RuleStats{
			Name:        rule.Rule.Name,
			Level:       rule.Rule.Level,
			MatchCount:  rule.MatchCount,
			LastMatched: rule.LastMatched,
		}
	}
	return stats
}

// Close 关闭适配器
func (f *FeishuAdapter) Close() error {
	// 输出统计信息
	stats := f.GetStats()
	if len(stats) > 0 {
		fmt.Println("\n飞书告警统计:")
		for _, stat := range stats {
			if stat.MatchCount > 0 {
				fmt.Printf("  [%s] %s: 匹配 %d 次, 最后匹配: %s\n",
					stat.Level, stat.Name, stat.MatchCount, stat.LastMatched.Format(time.RFC3339))
			}
		}
	}
	// TODO: 清理资源
	return nil
}

