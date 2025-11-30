package alert

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"
)

// EmailAlertConfig 邮箱告警配置
type EmailAlertConfig struct {
	SMTPHost  string   `toml:"smtp_host"`  // SMTP 服务器地址
	SMTPPort  int      `toml:"smtp_port"`  // SMTP 服务器端口
	Username  string   `toml:"username"`   // 发件人邮箱
	Password  string   `toml:"password"`   // 发件人密码或授权码
	From      string   `toml:"from"`       // 发件人地址
	To        []string `toml:"to"`         // 收件人地址列表
	Subject   string   `toml:"subject"`    // 邮件主题模板
	Template  string   `toml:"template"`   // 邮件内容模板
	EnableTLS bool     `toml:"enable_tls"` // 是否启用 TLS
}

// EmailAdapter 邮箱告警适配器
type EmailAdapter struct {
	config EmailAlertConfig
	rules  []CompiledRule
	mu     sync.RWMutex
}

// NewEmailAdapter 创建邮箱告警适配器
func NewEmailAdapter(config EmailAlertConfig, rules []Rule) (*EmailAdapter, error) {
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

	// TODO: 验证邮箱配置有效性
	// if config.SMTPHost == "" {
	// 	return nil, fmt.Errorf("smtp_host is required")
	// }
	// if config.From == "" {
	// 	return nil, fmt.Errorf("from is required")
	// }
	// if len(config.To) == 0 {
	// 	return nil, fmt.Errorf("to is required")
	// }

	return &EmailAdapter{
		config: config,
		rules:  compiledRules,
	}, nil
}

// Alert 处理告警，先匹配规则，匹配成功则发送邮件
func (e *EmailAdapter) Alert(ctx context.Context, line string) (bool, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// 使用正则表达式匹配规则
	for i := range e.rules {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
			if e.rules[i].Regex.MatchString(line) {
				// 更新匹配统计
				e.mu.RUnlock()
				e.mu.Lock()
				e.rules[i].LastMatched = time.Now()
				e.rules[i].MatchCount++
				matchedRule := e.rules[i]
				e.mu.Unlock()
				e.mu.RLock()

				// 匹配成功，发送邮件告警
				if err := e.sendEmail(ctx, matchedRule, line); err != nil {
					return true, fmt.Errorf("发送邮件失败: %w", err)
				}
				return true, nil
			}
		}
	}

	return false, nil
}

// sendEmail 发送邮件告警
func (e *EmailAdapter) sendEmail(ctx context.Context, rule CompiledRule, line string) error {
	// TODO: 实现邮件发送逻辑
	// 1. 构建邮件内容（使用模板）
	// 2. 连接 SMTP 服务器
	// 3. 发送邮件

	// 临时实现：只打印日志
	fmt.Printf("[EMAIL-ALERT] [%s] %s: %s\n", rule.Rule.Level, rule.Rule.Name, line)
	if rule.Rule.Description != "" {
		fmt.Printf("  描述: %s\n", rule.Rule.Description)
	}
	fmt.Printf("  收件人: %v\n", e.config.To)
	return nil
}

// GetStats 获取告警统计信息
func (e *EmailAdapter) GetStats() []RuleStats {
	e.mu.RLock()
	defer e.mu.RUnlock()

	stats := make([]RuleStats, len(e.rules))
	for i, rule := range e.rules {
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
func (e *EmailAdapter) Close() error {
	// 输出统计信息
	stats := e.GetStats()
	if len(stats) > 0 {
		fmt.Println("\n邮箱告警统计:")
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
