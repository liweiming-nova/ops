# std-collect

一个用于收集程序的标准输出（stdout）和标准错误输出（stderr），并通过适配器模式输出到不同目标（文件、ES等）的工具。

## 功能特性

- ✅ 收集程序的 stdout 和 stderr 输出
- ✅ 使用适配器模式支持多种输出类型（目前实现文件输出）
- ✅ 通过类型和配置文件初始化适配器
- ✅ 使用 cobra 和 PersistentFlags 管理命令行参数
- ✅ 使用 TOML 配置文件解析
- ✅ 使用 lumberjack 实现文件轮转
- ✅ 支持优雅退出和资源清理
- ✅ **告警适配器模块**：支持正则表达式规则匹配，对符合规则的输出进行告警处理
- ✅ **并行处理**：输出模块和告警模块异步并行处理，使用 WaitGroup 协调

## 安装

```bash
cd std-collect
go build -o std-collect .
```

## 使用方法

### 基本用法

```bash
# 使用命令行参数指定输出类型
./std-collect --type file --config config.toml <command>

# 或者使用短参数
./std-collect -t file -c config.toml <command>
```

### 配置文件示例

创建 `config.toml` 文件：

```toml
# 输出配置
[output]
type = "file"

[output.file]
filename = "./logs/output.log"
max_size = 100      # MB
max_backups = 3
max_age = 28       # 天
compress = true

# 告警配置
[alert]
enabled = true

# 告警规则列表
[[alert.rules]]
name = "错误检测"
pattern = "(?i)(error|exception|failed|failure)"
description = "检测错误关键词"
level = "error"

[[alert.rules]]
name = "警告检测"
pattern = "(?i)(warning|warn|caution)"
description = "检测警告关键词"
level = "warning"

[[alert.rules]]
name = "关键错误"
pattern = "(?i)(fatal|critical|panic)"
description = "检测关键错误"
level = "critical"
```

### 使用示例

```bash
# 收集 ls 命令的输出
./std-collect -t file -c config.toml ls -la

# 收集 Python 脚本的输出
./std-collect -t file -c config.toml python script.py

# 收集带错误输出的命令
./std-collect -t file -c config.toml sh -c "echo 'stdout'; echo 'stderr' >&2"
```

## 命令行参数

- `--config, -c`: 配置文件路径（TOML 格式）
- `--type, -t`: 输出类型（file, es 等）

## 配置文件说明

### 输出配置

#### 文件输出配置 (`[output.file]`)

- `filename`: 日志文件路径（必需）
- `max_size`: 单个文件最大大小，单位 MB（默认：100）
- `max_backups`: 保留的旧文件数量（默认：3）
- `max_age`: 保留天数（默认：28）
- `compress`: 是否压缩旧文件（默认：false）

### 告警配置 (`[alert]`)

- `enabled`: 是否启用告警（默认：false）
- `type`: 告警类型，可选值：
  - `regex`（默认）：仅打印告警信息到控制台
  - `email`：发送邮件告警
  - `feishu`：发送飞书消息告警

#### 告警规则 (`[[alert.rules]]`)

**所有告警类型都使用同一套正则表达式规则进行匹配，只有匹配成功的输出才会触发告警。**

每个告警规则包含以下字段：

- `name`: 规则名称（必需）
- `pattern`: 正则表达式模式（必需）
- `description`: 规则描述（可选）
- `level`: 告警级别，可选值：`info`, `warning`, `error`, `critical`（可选，默认：`info`）

**示例规则：**

```toml
[[alert.rules]]
name = "错误检测"
pattern = "(?i)(error|exception|failed|failure)"  # (?i) 表示不区分大小写
description = "检测错误关键词"
level = "error"
```

#### 邮箱告警配置 (`[alert.email]`)

当 `type = "email"` 时使用：

- `smtp_host`: SMTP 服务器地址（必需）
- `smtp_port`: SMTP 服务器端口（默认：587）
- `username`: 发件人邮箱（必需）
- `password`: 发件人密码或授权码（必需）
- `from`: 发件人地址（必需）
- `to`: 收件人地址列表（必需）
- `subject`: 邮件主题模板（可选）
- `template`: 邮件内容模板（可选）
- `enable_tls`: 是否启用 TLS（默认：false）

#### 飞书告警配置 (`[alert.feishu]`)

当 `type = "feishu"` 时使用：

- `webhook_url`: 飞书 Webhook URL（必需）
- `secret`: 飞书签名密钥，用于签名验证（可选）
- `title`: 消息标题模板（可选）
- `template`: 消息内容模板（可选）

## 输出格式

程序会在每行输出前添加前缀标识：
- `[STDOUT]`: 标准输出
- `[STDERR]`: 标准错误输出

## 架构设计

### 模块化设计

程序采用模块化设计，主要包含两个独立的处理模块：

1. **输出模块**：负责将收集到的输出写入目标（文件、ES等）
2. **告警模块**：负责对输出进行正则表达式匹配，触发告警

两个模块**异步并行处理**，使用 `sync.WaitGroup` 进行协调，确保：
- 两个模块独立运行，互不阻塞
- 程序退出前等待两个模块都完成处理
- 正确关闭所有资源

### 数据流

```
子进程输出
    ↓
[收集层] stdout/stderr 管道
    ↓
[分发层] fan-out 模式分发到两个通道
    ├─→ [输出模块] 格式化并批量写入文件
    └─→ [告警模块] 正则匹配并触发告警
```

## 项目结构

```
std-collect/
├── main.go              # 主程序入口
├── dto.go               # 数据传输对象（预留）
├── config/              # 配置管理
│   └── config.go        # 统一配置结构
├── output/              # 输出适配器包
│   ├── adapter.go       # 适配器接口和工厂函数
│   └── file.go          # 文件输出适配器
├── alert/               # 告警适配器包
│   ├── adapter.go       # 告警适配器接口和工厂函数
│   ├── regex.go         # 正则表达式告警适配器
│   └── noop.go          # 空操作适配器（告警未启用时）
├── go.mod               # Go 模块依赖
└── config/              # 配置文件目录
    └── config.demo.toml # 配置文件示例
```

