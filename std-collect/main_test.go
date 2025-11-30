package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestFileOutputIntegration 测试文件输出集成测试
func TestFileOutputIntegration(t *testing.T) {
	// 创建临时目录和文件
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_output.log")
	configFile := filepath.Join(tmpDir, "test_config.toml")

	// 创建测试配置文件
	configContent := fmt.Sprintf(`
[output]
type = "file"

[output.file]
filename = "%s"
max_size = 100
max_backups = 3
max_age = 28
compress = false

[alert]
enabled = false
`, outputFile)

	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("创建配置文件失败: %v", err)
	}

	// 构建 std-collect 程序路径
	collectBin := filepath.Join(tmpDir, "std-collect")
	if err := exec.Command("go", "build", "-o", collectBin, ".").Run(); err != nil {
		t.Fatalf("编译程序失败: %v", err)
	}

	// 创建测试脚本，用于输出日志
	testScript := filepath.Join(tmpDir, "test_script.sh")
	scriptContent := `#!/bin/bash
for i in {1..5}; do
  echo "stdout line $i"
  echo "stderr line $i" >&2
  sleep 0.1
done
`
	if err := os.WriteFile(testScript, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("创建测试脚本失败: %v", err)
	}

	// 使用 WaitGroup 协调两个协程
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 协程1: 启动 std-collect 程序
	wg.Add(1)
	go func() {
		defer wg.Done()
		cmd := exec.CommandContext(ctx, collectBin, "-c", configFile, "-t", "file", "bash", testScript)
		cmd.Dir = tmpDir

		// 捕获程序输出（用于调试）
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			// 忽略超时错误，因为可能是正常的
			if ctx.Err() == context.DeadlineExceeded {
				t.Logf("程序执行超时（可能是正常的）")
			} else {
				t.Logf("std-collect 程序执行错误: %v", err)
				t.Logf("stdout: %s", stdout.String())
				t.Logf("stderr: %s", stderr.String())
			}
		}
	}()

	// 等待程序完成
	wg.Wait()

	// 等待文件写入完成
	time.Sleep(500 * time.Millisecond)

	// 验证输出文件是否存在
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("输出文件不存在: %s", outputFile)
	}

	// 读取并验证文件内容
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("读取输出文件失败: %v", err)
	}

	contentStr := string(content)
	t.Logf("输出文件内容:\n%s", contentStr)

	// 验证内容
	expectedLines := []string{
		"[STDOUT] stdout line 1",
		"[STDERR] stderr line 1",
		"[STDOUT] stdout line 2",
		"[STDERR] stderr line 2",
		"[STDOUT] stdout line 3",
		"[STDERR] stderr line 3",
		"[STDOUT] stdout line 4",
		"[STDERR] stderr line 4",
		"[STDOUT] stdout line 5",
		"[STDERR] stderr line 5",
	}

	for _, expected := range expectedLines {
		if !strings.Contains(contentStr, expected) {
			t.Errorf("输出文件中缺少预期内容: %s", expected)
		}
	}

	// 验证行数
	lines := strings.Split(strings.TrimSpace(contentStr), "\n")
	if len(lines) < len(expectedLines) {
		t.Errorf("输出行数不足，期望至少 %d 行，实际 %d 行", len(expectedLines), len(lines))
	}
}

// TestFileOutputWithRealCommand 测试使用真实命令的文件输出
func TestFileOutputWithRealCommand(t *testing.T) {
	// 创建临时目录和文件
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_output.log")
	configFile := filepath.Join(tmpDir, "test_config.toml")

	// 创建测试配置文件
	configContent := fmt.Sprintf(`
[output]
type = "file"

[output.file]
filename = "%s"
max_size = 100
max_backups = 3
max_age = 28
compress = false

[alert]
enabled = false
`, outputFile)

	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("创建配置文件失败: %v", err)
	}

	// 构建 std-collect 程序路径
	collectBin := filepath.Join(tmpDir, "std-collect")
	if err := exec.Command("go", "build", "-o", collectBin, ".").Run(); err != nil {
		t.Fatalf("编译程序失败: %v", err)
	}

	// 使用 WaitGroup 协调
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 协程1: 启动 std-collect 程序，执行 echo 命令
	wg.Add(1)
	go func() {
		defer wg.Done()
		// 创建测试脚本
		testScript := filepath.Join(tmpDir, "echo_test.sh")
		scriptContent := `#!/bin/bash
echo 'test stdout 1'
echo 'test stderr 1' >&2
echo 'test stdout 2'
echo 'test stderr 2' >&2
`
		if err := os.WriteFile(testScript, []byte(scriptContent), 0755); err != nil {
			t.Errorf("创建测试脚本失败: %v", err)
			return
		}

		cmd := exec.CommandContext(ctx, collectBin, "-c", configFile, "-t", "file", "bash", testScript)
		cmd.Dir = tmpDir

		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				t.Logf("程序执行超时（可能是正常的）")
			} else {
				t.Logf("std-collect 程序执行错误: %v", err)
				t.Logf("stdout: %s", stdout.String())
				t.Logf("stderr: %s", stderr.String())
			}
		}
	}()

	// 等待程序完成
	wg.Wait()

	// 等待文件写入完成
	time.Sleep(500 * time.Millisecond)

	// 验证输出文件
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("输出文件不存在: %s", outputFile)
	}

	// 读取并验证文件内容
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("读取输出文件失败: %v", err)
	}

	contentStr := string(content)
	t.Logf("输出文件内容:\n%s", contentStr)

	// 验证包含预期的输出
	if !strings.Contains(contentStr, "[STDOUT]") {
		t.Error("输出文件中缺少 STDOUT 标记")
	}
	if !strings.Contains(contentStr, "[STDERR]") {
		t.Error("输出文件中缺少 STDERR 标记")
	}
	if !strings.Contains(contentStr, "test stdout") {
		t.Error("输出文件中缺少 stdout 内容")
	}
	if !strings.Contains(contentStr, "test stderr") {
		t.Error("输出文件中缺少 stderr 内容")
	}
}

// TestFileOutputConcurrent 测试并发输出
func TestFileOutputConcurrent(t *testing.T) {
	// 创建临时目录和文件
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_output.log")
	configFile := filepath.Join(tmpDir, "test_config.toml")

	// 创建测试配置文件
	configContent := fmt.Sprintf(`
[output]
type = "file"

[output.file]
filename = "%s"
max_size = 100
max_backups = 3
max_age = 28
compress = false

[alert]
enabled = false
`, outputFile)

	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("创建配置文件失败: %v", err)
	}

	// 构建 std-collect 程序路径
	collectBin := filepath.Join(tmpDir, "std-collect")
	if err := exec.Command("go", "build", "-o", collectBin, ".").Run(); err != nil {
		t.Fatalf("编译程序失败: %v", err)
	}

	// 创建测试脚本，输出大量日志
	testScript := filepath.Join(tmpDir, "test_script.sh")
	scriptContent := `#!/bin/bash
for i in {1..20}; do
  echo "stdout message $i"
  echo "stderr message $i" >&2
done
`
	if err := os.WriteFile(testScript, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("创建测试脚本失败: %v", err)
	}

	// 使用 WaitGroup 协调
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 协程1: 启动 std-collect 程序
	wg.Add(1)
	go func() {
		defer wg.Done()
		cmd := exec.CommandContext(ctx, collectBin, "-c", configFile, "-t", "file", "bash", testScript)
		cmd.Dir = tmpDir

		if err := cmd.Run(); err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				t.Logf("程序执行超时（可能是正常的）")
			} else {
				t.Logf("std-collect 程序执行错误: %v", err)
			}
		}
	}()

	// 等待程序完成
	wg.Wait()

	// 等待文件写入完成
	time.Sleep(500 * time.Millisecond)

	// 验证输出文件
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("输出文件不存在: %s", outputFile)
	}

	// 读取并验证文件内容
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("读取输出文件失败: %v", err)
	}

	contentStr := string(content)

	// 验证行数（应该有 40 行：20 个 stdout + 20 个 stderr）
	lines := strings.Split(strings.TrimSpace(contentStr), "\n")
	expectedMinLines := 20
	if len(lines) < expectedMinLines {
		t.Errorf("输出行数不足，期望至少 %d 行，实际 %d 行", expectedMinLines, len(lines))
	}

	// 验证包含预期的内容
	stdoutCount := strings.Count(contentStr, "[STDOUT]")
	stderrCount := strings.Count(contentStr, "[STDERR]")

	if stdoutCount < 20 {
		t.Errorf("STDOUT 行数不足，期望至少 20 行，实际 %d 行", stdoutCount)
	}
	if stderrCount < 20 {
		t.Errorf("STDERR 行数不足，期望至少 20 行，实际 %d 行", stderrCount)
	}

	t.Logf("成功收集 %d 行 STDOUT 和 %d 行 STDERR", stdoutCount, stderrCount)
}
