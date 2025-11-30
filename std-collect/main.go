package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"collet/alert"
	"collet/config"
	"collet/output"

	"github.com/spf13/cobra"
)

var (
	configPath string
	outputType string
)

var rootCmd = &cobra.Command{
	Use:   "std-collect",
	Short: "收集 stdout 和 stderr 输出并适配到不同输出",
	Long:  `std-collect 是一个用于收集程序的标准输出和标准错误输出，并通过适配器模式输出到不同目标（文件、ES等）的工具。`,
	RunE:  run,
}

func init() {
	// 定义 PersistentFlags
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "配置文件路径 (toml格式)")
	rootCmd.PersistentFlags().StringVarP(&outputType, "type", "t", "", "输出类型 (file, es等)")
}

func run(cmd *cobra.Command, args []string) error {
	// 如果没有指定要执行的命令，返回错误
	if len(args) == 0 {
		return fmt.Errorf("请指定要执行的命令")
	}

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}

	// 如果命令行指定了类型，覆盖配置
	if outputType != "" {
		cfg.Output.Type = outputType
	}

	// 创建输出适配器
	outputAdapter, err := output.NewAdapterFromConfig(cfg.Output)
	if err != nil {
		return fmt.Errorf("创建输出适配器失败: %w", err)
	}

	// 创建告警适配器
	alertAdapter, err := alert.NewAdapterFromConfig(cfg.Alert)
	if err != nil {
		return fmt.Errorf("创建告警适配器失败: %w", err)
	}

	// 创建上下文，支持优雅退出
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 启动命令
	command := exec.CommandContext(ctx, args[0], args[1:]...)

	// 获取命令的 stdout 和 stderr
	stdoutPipe, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建 stdout 管道失败: %w", err)
	}

	stderrPipe, err := command.StderrPipe()
	if err != nil {
		return fmt.Errorf("创建 stderr 管道失败: %w", err)
	}

	// 启动命令
	if err := command.Start(); err != nil {
		return fmt.Errorf("启动命令失败: %w", err)
	}

	// 创建收集通道
	stdoutLines := make(chan string, 100)
	stderrLines := make(chan string, 100)
	done := make(chan error, 2)

	// 收集 stdout
	go collectOutput(stdoutPipe, stdoutLines, done, "stdout")

	// 收集 stderr
	go collectOutput(stderrPipe, stderrLines, done, "stderr")

	// 处理输出，合并 stdout 和 stderr，并创建原始行通道用于告警
	outputLines := make(chan string, 200)
	originalLines := make(chan string, 200) // 原始行内容，用于告警匹配

	// 合并和分发模块
	go func() {
		defer close(outputLines)
		defer close(originalLines)
		for {
			select {
			case <-ctx.Done():
				return
			case line, ok := <-stdoutLines:
				if !ok {
					stdoutLines = nil
				} else if line != "" {
					formattedLine := fmt.Sprintf("[STDOUT] %s", line)
					outputLines <- formattedLine
					originalLines <- line // 发送原始行给告警模块
				}
			case line, ok := <-stderrLines:
				if !ok {
					stderrLines = nil
				} else if line != "" {
					formattedLine := fmt.Sprintf("[STDERR] %s", line)
					outputLines <- formattedLine
					originalLines <- line // 发送原始行给告警模块
				}
			}
			if stdoutLines == nil && stderrLines == nil {
				return
			}
		}
	}()

	// 使用 WaitGroup 协调输出和告警两个模块
	var wg sync.WaitGroup

	// 输出处理模块
	wg.Add(1)
	go func() {
		defer wg.Done()
		batch := make([]string, 0, 10)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// 输出剩余批次
				if len(batch) > 0 {
					outputAdapter.Output(ctx, batch)
				}
				return
			case line, ok := <-outputLines:
				if !ok {
					// 输出剩余批次
					if len(batch) > 0 {
						outputAdapter.Output(ctx, batch)
					}
					return
				}
				batch = append(batch, line)
				if len(batch) >= 10 {
					outputAdapter.Output(ctx, batch)
					batch = batch[:0]
				}
			case <-ticker.C:
				// 定时输出批次
				if len(batch) > 0 {
					outputAdapter.Output(ctx, batch)
					batch = batch[:0]
				}
			}
		}
	}()

	// 告警处理模块（并行处理）
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case line, ok := <-originalLines:
				if !ok {
					return
				}
				// 检查告警
				if _, err := alertAdapter.Alert(ctx, line); err != nil {
					fmt.Fprintf(os.Stderr, "告警处理错误: %v\n", err)
				}
			}
		}
	}()

	// 等待命令完成或收到信号
	cmdDone := make(chan error, 1)
	go func() {
		cmdDone <- command.Wait()
	}()

	select {
	case <-sigChan:
		fmt.Fprintf(os.Stderr, "\n收到退出信号，正在停止...\n")
		cancel()
		command.Process.Kill()
		<-cmdDone
	case err := <-cmdDone:
		if err != nil {
			return fmt.Errorf("命令执行失败: %w", err)
		}
	}

	// 等待收集完成
	<-done
	<-done

	// 等待输出和告警模块完成
	wg.Wait()

	// 关闭输出适配器
	if closer, ok := outputAdapter.(interface{ Close() error }); ok {
		if err := closer.Close(); err != nil {
			return fmt.Errorf("关闭输出适配器失败: %w", err)
		}
	}

	// 关闭告警适配器
	if err := alertAdapter.Close(); err != nil {
		return fmt.Errorf("关闭告警适配器失败: %w", err)
	}

	return nil
}

// collectOutput 收集输出
func collectOutput(reader io.Reader, lines chan<- string, done chan<- error, prefix string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines <- line
		}
	}
	if err := scanner.Err(); err != nil {
		done <- fmt.Errorf("%s 扫描错误: %w", prefix, err)
	} else {
		done <- nil
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
