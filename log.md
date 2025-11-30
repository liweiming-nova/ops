# 修改日志

## 2024年修改记录

### std-collect 程序开发

#### 1. 更新 go.mod 添加依赖
- 添加 `github.com/BurntSushi/toml v1.3.2` - 用于解析 TOML 配置文件
- 添加 `github.com/natefinch/lumberjack v2.0.0+incompatible` - 用于文件轮转
- 添加 `github.com/spf13/cobra v1.8.0` - 用于命令行参数解析

#### 2. 实现文件输出适配器 (output/file.go)
- 创建 `FileOutputConfig` 结构体，包含文件输出配置项：
  - `filename`: 日志文件路径
  - `max_size`: 单个文件最大大小（MB）
  - `max_backups`: 保留的旧文件数量
  - `max_age`: 保留天数
  - `compress`: 是否压缩旧文件
- 实现 `FileOutput` 结构体，使用 lumberjack 实现文件轮转
- 实现 `NewFileOutput` 函数创建文件输出适配器，设置默认值
- 实现 `Output` 方法，支持批量输出内容到文件
- 实现 `Write` 方法，实现 io.Writer 接口
- 实现 `Close` 方法，用于关闭文件输出

#### 3. 实现适配器工厂函数 (output/adapter.go)
- 修复函数名拼写错误：`GetAdaper` -> `GetAdapter`
- 创建 `OutputConfig` 结构体，用于解析 TOML 配置文件
- 实现 `GetAdapter` 函数：
  - 支持从配置文件读取配置
  - 支持命令行参数覆盖配置
  - 根据输出类型创建对应的适配器（目前支持 file 类型）

#### 4. 实现主程序 (main.go)
- 使用 cobra 框架创建命令行应用
- 使用 PersistentFlags 定义全局参数：
  - `--config, -c`: 配置文件路径（TOML 格式）
  - `--type, -t`: 输出类型（file, es 等）
- 实现 stdout 和 stderr 收集逻辑：
  - 使用管道捕获子进程的标准输出和标准错误
  - 使用 goroutine 并发收集输出
  - 区分 stdout 和 stderr，添加前缀标识
- 实现批量输出机制：
  - 批量收集输出行（每 10 行或每 100ms）
  - 通过适配器批量输出，提高性能
- 实现优雅退出：
  - 监听系统信号（SIGINT, SIGTERM）
  - 等待输出收集完成后再退出
  - 正确关闭适配器资源

#### 5. 功能特性
- ✅ 收集程序的 stdout 和 stderr 输出
- ✅ 使用适配器模式支持多种输出类型（目前实现文件输出）
- ✅ 通过类型和配置文件初始化适配器
- ✅ 使用 cobra 和 PersistentFlags 管理命令行参数
- ✅ 使用 TOML 配置文件解析
- ✅ 使用 lumberjack 实现文件轮转
- ✅ 支持优雅退出和资源清理

#### 6. 代码优化
- 优化批量输出逻辑，使用 `time.Ticker` 替代手动 ticker 实现
- 改进资源管理，确保 ticker 正确停止

#### 7. 文档和示例
- 创建 `README.md` 使用说明文档
- 创建 `config.example.toml` 配置文件示例

### 告警适配器模块开发

#### 1. 创建告警适配器模块 (alert/)
- 创建 `alert/adapter.go`：
  - 定义 `Adapter` 接口，包含 `Alert` 和 `Close` 方法
  - 定义 `AlertConfig` 结构体，包含启用状态和规则列表
  - 定义 `Rule` 结构体，包含规则名称、正则表达式模式、描述和级别
  - 实现 `GetAdapter` 和 `NewAdapterFromConfig` 工厂函数
- 创建 `alert/regex.go`：
  - 实现 `RegexAdapter` 正则表达式告警适配器
  - 支持多个告警规则，每个规则使用正则表达式匹配
  - 实现匹配统计功能（匹配次数、最后匹配时间）
  - 实现告警处理逻辑（当前输出到控制台，可扩展为发送到告警系统）
- 创建 `alert/noop.go`：
  - 实现 `NoOpAdapter` 空操作适配器，用于告警未启用时

#### 2. 统一配置管理 (config/config.go)
- 创建统一配置结构 `Config`，包含输出配置和告警配置
- 实现 `LoadConfig` 函数，从 TOML 文件加载统一配置
- 修改输出适配器和告警适配器，支持从配置结构创建

#### 3. 主程序改造 (main.go)
- 使用统一配置加载机制
- 实现输出模块和告警模块并行处理：
  - 使用 fan-out 模式，将输出行分发到两个独立的通道
  - 输出模块：处理格式化后的输出行，批量写入文件
  - 告警模块：处理原始输出行，进行正则表达式匹配
- 使用 `sync.WaitGroup` 协调两个模块：
  - 确保两个模块都完成处理后再退出
  - 正确关闭两个适配器的资源

#### 4. 配置文件更新
- 更新配置文件结构，支持输出和告警两个独立配置块
- 告警配置支持：
  - `enabled`: 是否启用告警
  - `rules`: 告警规则列表，每个规则包含：
    - `name`: 规则名称
    - `pattern`: 正则表达式模式
    - `description`: 规则描述
    - `level`: 告警级别（info, warning, error, critical）

#### 5. 设计优势
- ✅ 输出和告警模块完全解耦，独立处理
- ✅ 使用 WaitGroup 确保两个模块正确协调
- ✅ 使用 fan-out 模式避免数据竞争
- ✅ 支持多个告警规则，灵活配置
- ✅ 支持告警统计，便于监控和分析
- ✅ 可扩展性强，告警处理逻辑可轻松扩展为发送到钉钉、企业微信等

### 告警类型支持

#### 1. 告警类型系统
- 修改 `AlertConfig` 结构，添加 `Type` 字段支持多种告警类型
- 支持告警类型：`regex`（默认，仅打印）、`email`（邮箱）、`feishu`（飞书）
- 所有告警类型共享同一套正则表达式规则配置

#### 2. 邮箱告警适配器 (alert/email.go)
- 创建 `EmailAlertConfig` 配置结构：
  - `smtp_host`: SMTP 服务器地址
  - `smtp_port`: SMTP 服务器端口
  - `username`: 发件人邮箱
  - `password`: 发件人密码或授权码
  - `from`: 发件人地址
  - `to`: 收件人地址列表
  - `subject`: 邮件主题模板
  - `template`: 邮件内容模板
  - `enable_tls`: 是否启用 TLS
- 实现 `EmailAdapter`：
  - 使用 `CompiledRule` 进行正则表达式规则匹配
  - 只有匹配成功的输出才发送邮件告警
  - 支持匹配统计功能
  - 预留邮件发送逻辑接口（TODO）

#### 3. 飞书告警适配器 (alert/feishu.go)
- 创建 `FeishuAlertConfig` 配置结构：
  - `webhook_url`: 飞书 Webhook URL
  - `secret`: 飞书签名密钥（可选）
  - `title`: 消息标题模板
  - `template`: 消息内容模板
- 实现 `FeishuAdapter`：
  - 使用 `CompiledRule` 进行正则表达式规则匹配
  - 只有匹配成功的输出才发送飞书消息
  - 支持匹配统计功能
  - 预留飞书消息发送逻辑接口（TODO）

#### 4. 设计特点
- ✅ 所有告警类型统一使用正则表达式规则进行匹配
- ✅ 只有符合规则的输出才会触发告警
- ✅ 规则匹配逻辑复用，代码结构清晰
- ✅ 支持匹配统计，便于监控和分析
- ✅ 预留发送逻辑接口，便于后续完善

### 单元测试

#### 1. 文件输出集成测试 (main_test.go)
- 创建 `TestFileOutputIntegration` 测试：
  - 使用临时目录和文件进行测试
  - 创建测试配置文件和脚本
  - 使用 goroutine 启动 std-collect 程序
  - 验证输出文件是否正确生成
  - 验证文件内容是否包含预期的 stdout 和 stderr 输出
- 创建 `TestFileOutputWithRealCommand` 测试：
  - 测试使用真实命令的文件输出功能
  - 验证 stdout 和 stderr 都能正确收集
- 创建 `TestFileOutputConcurrent` 测试：
  - 测试并发输出场景
  - 验证大量日志输出的正确性
  - 统计 stdout 和 stderr 的行数

#### 2. 测试特点
- ✅ 使用 `t.TempDir()` 创建临时目录，测试后自动清理
- ✅ 使用 `sync.WaitGroup` 协调 goroutine
- ✅ 使用 `context.WithTimeout` 控制超时
- ✅ 验证文件存在性和内容正确性
- ✅ 支持并发测试场景

