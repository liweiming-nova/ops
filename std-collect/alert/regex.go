package alert

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"
)

// RegexAdapter 正则表达式告警适配器
type RegexAdapter struct {
	rules []CompiledRule
	mu    sync.RWMutex
}

// CompiledRule 编译后的规则
type CompiledRule struct {
	Rule        Rule
	Regex       *regexp.Regexp
	LastMatched time.Time
	MatchCount  int64
}

// NewRegexAdapter 创建正则表达式告警适配器
func NewRegexAdapter(rules []Rule) (*RegexAdapter, error) {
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

	return &RegexAdapter{
		rules: compiledRules,
	}, nil
}

// Alert 检查行是否匹配告警规则
func (r *RegexAdapter) Alert(ctx context.Context, line string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := range r.rules {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
			if r.rules[i].Regex.MatchString(line) {
				// 更新匹配统计
				r.mu.RUnlock()
				r.mu.Lock()
				r.rules[i].LastMatched = time.Now()
				r.rules[i].MatchCount++
				r.mu.Unlock()
				r.mu.RLock()

				// 处理告警（这里可以扩展为发送到告警系统）
				r.handleAlert(r.rules[i], line)
				return true, nil
			}
		}
	}

	return false, nil
}

// handleAlert 处理告警
func (r *RegexAdapter) handleAlert(rule CompiledRule, line string) {
	// 这里可以实现具体的告警处理逻辑
	// 例如：发送到钉钉、企业微信、邮件、日志文件等
	fmt.Printf("[ALERT] [%s] %s: %s\n", rule.Rule.Level, rule.Rule.Name, line)
	if rule.Rule.Description != "" {
		fmt.Printf("  描述: %s\n", rule.Rule.Description)
	}
}

// GetStats 获取告警统计信息
func (r *RegexAdapter) GetStats() []RuleStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := make([]RuleStats, len(r.rules))
	for i, rule := range r.rules {
		stats[i] = RuleStats{
			Name:        rule.Rule.Name,
			Level:       rule.Rule.Level,
			MatchCount:  rule.MatchCount,
			LastMatched: rule.LastMatched,
		}
	}
	return stats
}

// RuleStats 规则统计信息
type RuleStats struct {
	Name        string
	Level       string
	MatchCount  int64
	LastMatched time.Time
}

// Close 关闭适配器
func (r *RegexAdapter) Close() error {
	// 可以在这里输出统计信息
	stats := r.GetStats()
	if len(stats) > 0 {
		fmt.Println("\n告警统计:")
		for _, stat := range stats {
			if stat.MatchCount > 0 {
				fmt.Printf("  [%s] %s: 匹配 %d 次, 最后匹配: %s\n",
					stat.Level, stat.Name, stat.MatchCount, stat.LastMatched.Format(time.RFC3339))
			}
		}
	}
	return nil
}

