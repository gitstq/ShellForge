<p align="center">
  <a href="#简体中文">简体中文</a> &nbsp;|&nbsp;
  <a href="#繁體中文">繁體中文</a> &nbsp;|&nbsp;
  <a href="#english">English</a>
</p>

---

<h1 id="简体中文" align="center">
  <img src="https://img.shields.io/badge/Go-1.18+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/Version-1.0.0-4CAF50?style=flat-square" alt="Version">
  <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="License">
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey?style=flat-square" alt="Platform">
</h1>

<p align="center">
  <strong>ShellForge</strong> — 轻量级 YAML 驱动的 Shell 命令编排引擎
</p>

<p align="center">
  用 YAML 定义你的常用命令，告别重复敲击终端。支持子命令、环境变量、钩子、并行执行、模糊搜索、模板系统等。
</p>

---

## 目录

- [特性一览](#-特性一览)
- [安装](#-安装)
- [快速上手](#-快速上手)
- [命令参考](#-命令参考)
- [配置文件详解](#-配置文件详解)
- [核心概念](#-核心概念)
- [内置模板](#-内置模板)
- [Shell 补全](#-shell-补全)
- [参数展开](#-参数展开)
- [设计理念](#-设计理念)
- [路线图](#-路线图)
- [许可证](#-许可证)
- [贡献](#-贡献)

---

## ✨ 特性一览

| 特性 | 说明 |
|------|------|
| 🎯 **YAML 驱动** | 在简洁的 YAML 配置文件中定义命令，告别散落各处的脚本 |
| 🌳 **子命令支持** | 支持嵌套命令组，如 `docker ps`、`git status` |
| 🔄 **Pre/Post/OnFail 钩子** | 在命令执行前后自动运行脚本，失败时触发告警 |
| ⚡ **并行执行** | 多条命令可并发运行，大幅提升效率 |
| 🔍 **模糊搜索** | 智能匹配算法，快速定位目标命令 |
| 🏷️ **标签与分组** | 通过标签和分组灵活组织命令 |
| 📦 **内置模板** | 开箱即用的 Docker、Git、项目、服务器、网络命令模板 |
| 🌍 **跨平台** | 单一二进制文件，支持 Linux、macOS、Windows |
| 🔧 **环境配置** | 为 dev / staging / prod 加载不同的环境变量 |
| 🎨 **Shell 补全** | 完整支持 Bash、Zsh、Fish、PowerShell |
| 💉 **参数展开** | 支持 `$0`、`$1`、`$@`、`$#`、`{{variables}}`、`${env}` |
| ✏️ **CLI 管理** | 直接从命令行添加、删除、编辑命令 |

---

## 📦 安装

### 下载预编译二进制

```bash
# Linux (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-amd64 -o shellforge && chmod +x shellforge

# Linux (arm64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-arm64 -o shellforge && chmod +x shellforge

# macOS (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-darwin-amd64 -o shellforge && chmod +x shellforge

# Windows
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-windows-amd64.exe -o shellforge.exe
```

### 从源码编译

```bash
git clone https://github.com/gitstq/shellforge.git
cd shellforge
go build -o shellforge ./cmd/shellforge/
```

### 全局安装（推荐）

```bash
# 编译后移动到 PATH 目录
sudo mv shellforge /usr/local/bin/
```

---

## 🚀 快速上手

```bash
# 1. 初始化配置（包含所有内置模板）
shellforge init --all

# 2. 查看所有可用命令
shellforge list

# 3. 运行命令
shellforge run git status
shellforge run docker ps
shellforge run server disk

# 4. 模糊搜索命令
shellforge search docker
shellforge search 网络

# 5. 查看命令详情
shellforge show docker

# 6. 直接通过命令行添加新命令
shellforge add deploy --run="kubectl apply -f k8s/" --desc="部署应用" --tag=deploy --group=ops

# 7. 在编辑器中打开配置文件
shellforge edit
```

---

## 📖 命令参考

### `shellforge init [--all] [template]`

初始化配置文件。

```bash
# 创建最小化配置
shellforge init

# 创建包含所有内置模板的配置
shellforge init --all

# 从指定模板创建
shellforge init docker
shellforge init git
```

可用模板：`docker`、`git`、`project`、`server`、`network`

### `shellforge list [-v] [--group=G] [--tag=T]`

列出所有已定义的命令。

```bash
# 列出全部命令
shellforge list

# 详细模式（显示标签、别名等）
shellforge list -v

# 按分组筛选
shellforge list --group=devops

# 按标签筛选
shellforge list --tag=docker
```

### `shellforge run <name> [args] [-v] [-n] [--env=name]`

执行指定命令。

```bash
# 执行命令
shellforge run git status

# 传递参数
shellforge run docker logs my-container

# 详细输出模式
shellforge run deploy -v

# 模拟运行（不实际执行）
shellforge run deploy -n

# 加载指定环境配置
shellforge run deploy --env=production
```

### `shellforge search <query>`

模糊搜索命令。

```bash
# 关键词搜索
shellforge search docker
shellforge search deploy

# 详细模式
shellforge search docker -v

# JSON 格式输出
shellforge search docker --json
```

### `shellforge show <name>`

显示命令的完整详情。

```bash
shellforge show docker
shellforge show git
```

### `shellforge add <name>`

通过命令行添加新命令。

```bash
shellforge add build --run="go build -o app ./cmd/" --desc="编译项目" --tag=build --group=dev
shellforge add lint --run="golangci-lint run" --run="go vet ./..." --desc="代码检查" --parallel
```

### `shellforge remove <name>`

删除指定命令。

```bash
shellforge remove build
```

### `shellforge edit`

在系统默认编辑器中打开配置文件。

```bash
shellforge edit
```

### `shellforge completion <shell>`

生成 Shell 补全脚本。

```bash
shellforge completion bash
shellforge completion zsh
shellforge completion fish
shellforge completion powershell
```

### `shellforge version`

显示版本信息。

```bash
shellforge version
```

---

## ⚙️ 配置文件详解

配置文件默认路径为 `~/.config/shellforge/commands.yaml`（Linux/macOS）或 `%APPDATA%/ShellForge/commands.yaml`（Windows）。

### 完整配置示例

```yaml
version: "1.0"

# 全局 Shell 设置（留空则使用系统默认 Shell）
shell: ""

# 全局工作目录（留空则使用当前目录）
workdir: ""

# 全局环境变量
env:
  APP_ENV: development
  LOG_LEVEL: info

# 命名变量（在命令中通过 {{var}} 引用）
variables:
  project: myapp
  registry: ghcr.io/myorg

# 命令定义
commands:
  # 简单命令
  hello:
    desc: "👋 示例命令"
    run: ["echo 'Hello from ShellForge!'"]
    tags: [example]

  # 带钩子的部署命令
  deploy:
    desc: "🚀 部署应用"
    run: ["kubectl apply -f k8s/"]
    tags: [deploy, k8s]
    group: ops
    hooks:
      pre: ["echo '开始部署...'", "kubectl version --client"]
      post: ["echo '部署完成！'", "kubectl get pods"]
      on_fail: ["echo '部署失败！'", "kubectl get events --sort-by=.metadata.creationTimestamp"]

  # 并行执行的测试命令
  test:
    desc: "🧪 运行测试"
    run: ["go test ./...", "go vet ./..."]
    parallel: true
    timeout: 300

  # 带子命令的命令组
  docker:
    desc: "🐳 Docker 命令集合"
    tags: [docker, devops]
    group: devops
    subcommands:
      ps:
        desc: "查看运行中的容器"
        run: ["docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'"]
      build:
        desc: "构建镜像"
        run: ["docker build -t $1 ."]
      logs:
        desc: "查看容器日志"
        run: ["docker logs --tail 100 -f $1"]

  # 使用变量的命令
  publish:
    desc: "📤 发布镜像"
    run: ["docker build -t {{registry}}/{{project}}:latest .", "docker push {{registry}}/{{project}}:latest"]
    tags: [docker, publish]
    group: ops

  # 带条件判断的命令
  deploy-staging:
    desc: "🟡 部署到预发布环境"
    run: ["kubectl apply -f k8s/staging/"]
    condition: "kubectl config current-context | grep -q staging"
    env:
      KUBECONFIG: ~/.kube/staging-config
```

### 配置字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `version` | string | 配置文件版本号 |
| `shell` | string | 全局 Shell 路径，留空使用系统默认 |
| `workdir` | string | 全局工作目录，留空使用当前目录 |
| `env` | map | 全局环境变量 |
| `variables` | map | 命名变量，在命令中通过 `{{key}}` 引用 |
| `commands` | map | 命令定义集合 |

### 命令字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `desc` | string | 命令描述 |
| `run` | []string | 要执行的命令列表 |
| `tags` | []string | 标签列表，用于分类和筛选 |
| `group` | string | 所属分组 |
| `aliases` | []string | 命令别名 |
| `parallel` | bool | 是否并行执行多条命令 |
| `timeout` | int | 超时时间（秒），0 表示不限制 |
| `workdir` | string | 命令专属工作目录 |
| `shell` | string | 命令专属 Shell |
| `env` | map | 命令专属环境变量 |
| `condition` | string | 执行条件（Shell 表达式） |
| `hooks.pre` | []string | 前置钩子（命令执行前运行） |
| `hooks.post` | []string | 后置钩子（命令成功后运行） |
| `hooks.on_fail` | []string | 失败钩子（命令失败时运行） |
| `subcommands` | map | 子命令定义 |

---

## 🧠 核心概念

### 子命令

ShellForge 支持嵌套的子命令结构，让你可以像使用专业工具一样组织命令：

```yaml
commands:
  docker:
    desc: "🐳 Docker 命令集合"
    subcommands:
      ps:
        desc: "查看容器"
        run: ["docker ps"]
      build:
        desc: "构建镜像"
        run: ["docker build -t $1 ."]
```

使用方式：

```bash
shellforge run docker ps
shellforge run docker build myapp
```

### 钩子系统

钩子让你可以在命令生命周期的关键节点自动执行脚本：

```yaml
commands:
  deploy:
    run: ["kubectl apply -f k8s/"]
    hooks:
      pre: ["echo '开始部署'", "run-tests.sh"]
      post: ["echo '部署完成'", "notify-slack.sh"]
      on_fail: ["echo '部署失败'", "alert-oncall.sh"]
```

执行流程：`pre 钩子` → `主命令` → `post 钩子`（成功）/ `on_fail 钩子`（失败）

### 并行执行

设置 `parallel: true` 可让多条命令同时运行：

```yaml
commands:
  test:
    run: ["go test ./...", "go vet ./...", "golangci-lint run"]
    parallel: true
    timeout: 300
```

### 环境配置

通过 `--env` 参数加载不同的环境变量文件：

```bash
# 加载 ~/.config/shellforge/envs/production.yaml
shellforge run deploy --env=production
```

环境文件格式：

```yaml
env:
  KUBECONFIG: ~/.kube/production-config
  APP_ENV: production
  DB_HOST: prod-db.internal
```

---

## 📦 内置模板

ShellForge 提供了五组开箱即用的命令模板：

| 模板 | 说明 | 包含命令 |
|------|------|----------|
| `docker` | Docker 容器管理 | ps, psa, logs, build, up, down, clean, shell |
| `git` | Git 版本控制 | status, log, diff, branch, push, pull, stash, pop, clean |
| `project` | 项目管理 | init-py, init-node, init-go, tree, count |
| `server` | 服务器运维 | ports, disk, mem, top-proc, uptime, who |
| `network` | 网络诊断 | ping, dns, curl, trace, myip, ports |

```bash
# 初始化所有模板
shellforge init --all

# 只初始化指定模板
shellforge init docker
shellforge init git
```

---

## 🎨 Shell 补全

ShellForge 为主流 Shell 提供了完整的补全支持：

### Bash

```bash
# 临时启用
eval "$(shellforge completion bash)"

# 永久启用（添加到 ~/.bashrc）
echo 'eval "$(shellforge completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

### Zsh

```bash
# 临时启用
eval "$(shellforge completion zsh)"

# 永久启用（添加到 ~/.zshrc）
echo 'eval "$(shellforge completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

### Fish

```bash
# 临时启用
shellforge completion fish | source

# 永久启用
shellforge completion fish > ~/.config/fish/completions/shellforge.fish
```

### PowerShell

```powershell
# 临时启用
shellforge completion powershell | Out-String | Invoke-Expression
```

---

## 💉 参数展开

ShellForge 支持多种参数展开方式，让命令定义更加灵活：

| 语法 | 说明 | 示例 |
|------|------|------|
| `$0` | 命令名 | `echo $0` |
| `$1`, `$2`... | 位置参数 | `docker logs $1` |
| `$@` | 所有参数 | `gcc $@ -o output` |
| `$*` | 所有参数（单字符串） | `echo $*` |
| `$#` | 参数个数 | `echo "共 $# 个参数"` |
| `{{var}}` | 命名变量 | `docker build -t {{registry}}/{{project}} .` |
| `${var}` | 命名变量（备选语法） | `cd ${project}` |
| `${ENV}` | 系统环境变量 | `echo ${HOME}` |

使用示例：

```bash
# 定义命令
shellforge add greet --run="echo 'Hello, $1!'" --desc="打招呼"

# 使用命令
shellforge run greet World
# 输出: Hello, World!
```

---

## 🏗️ 设计理念

- **零运行时依赖** — 单一二进制文件分发，无需安装额外运行时
- **约定优于配置** — 合理的默认值，开箱即用
- **开发者体验优先** — 模糊搜索、Shell 补全、详细输出模式，提升日常效率
- **可扩展性** — 模板系统、钩子机制、环境配置，满足各种场景需求

---

## 🗺️ 路线图

- [ ] Web UI 命令管理界面
- [ ] 命令执行历史与统计分析
- [ ] 远程配置同步（基于 Git）
- [ ] 插件系统，支持自定义命令类型
- [ ] 社区模板仓库

---

## 📄 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 发起 Pull Request

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/gitstq">gitstq</a>
</p>

---
---

<h1 id="繁體中文" align="center">
  <img src="https://img.shields.io/badge/Go-1.18+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/Version-1.0.0-4CAF50?style=flat-square" alt="Version">
  <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="License">
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey?style=flat-square" alt="Platform">
</h1>

<p align="center">
  <strong>ShellForge</strong> — 輕量級 YAML 驅動的 Shell 命令編排引擎
</p>

<p align="center">
  用 YAML 定義你的常用命令，告別重複敲擊終端。支援子命令、環境變數、鉤子、平行執行、模糊搜尋、模板系統等。
</p>

---

## 目錄

- [功能一覽](#-功能一覽-1)
- [安裝](#-安裝-1)
- [快速上手](#-快速上手-1)
- [命令參考](#-命令參考-1)
- [設定檔詳解](#-設定檔詳解)
- [核心概念](#-核心概念-1)
- [內建模板](#-內建模板)
- [Shell 補全](#-shell-補全-1)
- [參數展開](#-參數展開-1)
- [設計理念](#-設計理念-1)
- [路線圖](#-路線圖-1)
- [授權條款](#-授權條款)
- [貢獻](#-貢獻-1)

---

## ✨ 功能一覽

| 功能 | 說明 |
|------|------|
| 🎯 **YAML 驅動** | 在簡潔的 YAML 設定檔中定義命令，告別散落各處的腳本 |
| 🌳 **子命令支援** | 支援巢狀命令群組，如 `docker ps`、`git status` |
| 🔄 **Pre/Post/OnFail 鉤子** | 在命令執行前後自動執行腳本，失敗時觸發告警 |
| ⚡ **平行執行** | 多條命令可並行運行，大幅提升效率 |
| 🔍 **模糊搜尋** | 智慧匹配演算法，快速定位目標命令 |
| 🏷️ **標籤與分組** | 透過標籤與分組靈活組織命令 |
| 📦 **內建模板** | 開箱即用的 Docker、Git、專案、伺服器、網路命令模板 |
| 🌍 **跨平台** | 單一二進位檔案，支援 Linux、macOS、Windows |
| 🔧 **環境設定** | 為 dev / staging / prod 載入不同的環境變數 |
| 🎨 **Shell 補全** | 完整支援 Bash、Zsh、Fish、PowerShell |
| 💉 **參數展開** | 支援 `$0`、`$1`、`$@`、`$#`、`{{variables}}`、`${env}` |
| ✏️ **CLI 管理** | 直接從命令列新增、刪除、編輯命令 |

---

## 📦 安裝

### 下載預編譯二進位檔

```bash
# Linux (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-amd64 -o shellforge && chmod +x shellforge

# Linux (arm64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-arm64 -o shellforge && chmod +x shellforge

# macOS (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-darwin-amd64 -o shellforge && chmod +x shellforge

# Windows
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-windows-amd64.exe -o shellforge.exe
```

### 從原始碼編譯

```bash
git clone https://github.com/gitstq/shellforge.git
cd shellforge
go build -o shellforge ./cmd/shellforge/
```

### 全域安裝（推薦）

```bash
# 編譯後移動到 PATH 目錄
sudo mv shellforge /usr/local/bin/
```

---

## 🚀 快速上手

```bash
# 1. 初始化設定（包含所有內建模板）
shellforge init --all

# 2. 查看所有可用命令
shellforge list

# 3. 執行命令
shellforge run git status
shellforge run docker ps
shellforge run server disk

# 4. 模糊搜尋命令
shellforge search docker
shellforge search 網路

# 5. 查看命令詳情
shellforge show docker

# 6. 直接透過命令列新增命令
shellforge add deploy --run="kubectl apply -f k8s/" --desc="部署應用" --tag=deploy --group=ops

# 7. 在編輯器中開啟設定檔
shellforge edit
```

---

## 📖 命令參考

### `shellforge init [--all] [template]`

初始化設定檔。

```bash
# 建立最小化設定
shellforge init

# 建立包含所有內建模板的設定
shellforge init --all

# 從指定模板建立
shellforge init docker
shellforge init git
```

可用模板：`docker`、`git`、`project`、`server`、`network`

### `shellforge list [-v] [--group=G] [--tag=T]`

列出所有已定義的命令。

```bash
# 列出全部命令
shellforge list

# 詳細模式（顯示標籤、別名等）
shellforge list -v

# 依分組篩選
shellforge list --group=devops

# 依標籤篩選
shellforge list --tag=docker
```

### `shellforge run <name> [args] [-v] [-n] [--env=name]`

執行指定命令。

```bash
# 執行命令
shellforge run git status

# 傳遞參數
shellforge run docker logs my-container

# 詳細輸出模式
shellforge run deploy -v

# 模擬執行（不實際執行）
shellforge run deploy -n

# 載入指定環境設定
shellforge run deploy --env=production
```

### `shellforge search <query>`

模糊搜尋命令。

```bash
# 關鍵字搜尋
shellforge search docker
shellforge search deploy

# 詳細模式
shellforge search docker -v

# JSON 格式輸出
shellforge search docker --json
```

### `shellforge show <name>`

顯示命令的完整詳情。

```bash
shellforge show docker
shellforge show git
```

### `shellforge add <name>`

透過命令列新增命令。

```bash
shellforge add build --run="go build -o app ./cmd/" --desc="編譯專案" --tag=build --group=dev
shellforge add lint --run="golangci-lint run" --run="go vet ./..." --desc="程式碼檢查" --parallel
```

### `shellforge remove <name>`

刪除指定命令。

```bash
shellforge remove build
```

### `shellforge edit`

在系統預設編輯器中開啟設定檔。

```bash
shellforge edit
```

### `shellforge completion <shell>`

產生 Shell 補全腳本。

```bash
shellforge completion bash
shellforge completion zsh
shellforge completion fish
shellforge completion powershell
```

### `shellforge version`

顯示版本資訊。

```bash
shellforge version
```

---

## ⚙️ 設定檔詳解

設定檔預設路徑為 `~/.config/shellforge/commands.yaml`（Linux/macOS）或 `%APPDATA%/ShellForge/commands.yaml`（Windows）。

### 完整設定範例

```yaml
version: "1.0"

# 全域 Shell 設定（留空則使用系統預設 Shell）
shell: ""

# 全域工作目錄（留空則使用當前目錄）
workdir: ""

# 全域環境變數
env:
  APP_ENV: development
  LOG_LEVEL: info

# 命名變數（在命令中透過 {{var}} 引用）
variables:
  project: myapp
  registry: ghcr.io/myorg

# 命令定義
commands:
  # 簡單命令
  hello:
    desc: "👋 範例命令"
    run: ["echo 'Hello from ShellForge!'"]
    tags: [example]

  # 帶鉤子的部署命令
  deploy:
    desc: "🚀 部署應用"
    run: ["kubectl apply -f k8s/"]
    tags: [deploy, k8s]
    group: ops
    hooks:
      pre: ["echo '開始部署...'", "kubectl version --client"]
      post: ["echo '部署完成！'", "kubectl get pods"]
      on_fail: ["echo '部署失敗！'", "kubectl get events --sort-by=.metadata.creationTimestamp"]

  # 平行執行的測試命令
  test:
    desc: "🧪 執行測試"
    run: ["go test ./...", "go vet ./..."]
    parallel: true
    timeout: 300

  # 帶子命令的命令群組
  docker:
    desc: "🐳 Docker 命令集合"
    tags: [docker, devops]
    group: devops
    subcommands:
      ps:
        desc: "查看運行中的容器"
        run: ["docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'"]
      build:
        desc: "建構映像檔"
        run: ["docker build -t $1 ."]
      logs:
        desc: "查看容器日誌"
        run: ["docker logs --tail 100 -f $1"]

  # 使用變數的命令
  publish:
    desc: "📤 發布映像檔"
    run: ["docker build -t {{registry}}/{{project}}:latest .", "docker push {{registry}}/{{project}}:latest"]
    tags: [docker, publish]
    group: ops

  # 帶條件判斷的命令
  deploy-staging:
    desc: "🟡 部署到預發布環境"
    run: ["kubectl apply -f k8s/staging/"]
    condition: "kubectl config current-context | grep -q staging"
    env:
      KUBECONFIG: ~/.kube/staging-config
```

### 設定欄位說明

| 欄位 | 類型 | 說明 |
|------|------|------|
| `version` | string | 設定檔版本號 |
| `shell` | string | 全域 Shell 路徑，留空使用系統預設 |
| `workdir` | string | 全域工作目錄，留空使用當前目錄 |
| `env` | map | 全域環境變數 |
| `variables` | map | 命名變數，在命令中透過 `{{key}}` 引用 |
| `commands` | map | 命令定義集合 |

### 命令欄位說明

| 欄位 | 類型 | 說明 |
|------|------|------|
| `desc` | string | 命令描述 |
| `run` | []string | 要執行的命令清單 |
| `tags` | []string | 標籤清單，用於分類與篩選 |
| `group` | string | 所屬分組 |
| `aliases` | []string | 命令別名 |
| `parallel` | bool | 是否平行執行多條命令 |
| `timeout` | int | 逾時時間（秒），0 表示不限制 |
| `workdir` | string | 命令專屬工作目錄 |
| `shell` | string | 命令專屬 Shell |
| `env` | map | 命令專屬環境變數 |
| `condition` | string | 執行條件（Shell 運算式） |
| `hooks.pre` | []string | 前置鉤子（命令執行前運行） |
| `hooks.post` | []string | 後置鉤子（命令成功後運行） |
| `hooks.on_fail` | []string | 失敗鉤子（命令失敗時運行） |
| `subcommands` | map | 子命令定義 |

---

## 🧠 核心概念

### 子命令

ShellForge 支援巢狀的子命令結構，讓你可以像使用專業工具一樣組織命令：

```yaml
commands:
  docker:
    desc: "🐳 Docker 命令集合"
    subcommands:
      ps:
        desc: "查看容器"
        run: ["docker ps"]
      build:
        desc: "建構映像檔"
        run: ["docker build -t $1 ."]
```

使用方式：

```bash
shellforge run docker ps
shellforge run docker build myapp
```

### 鉤子系統

鉤子讓你可以在命令生命週期的關鍵節點自動執行腳本：

```yaml
commands:
  deploy:
    run: ["kubectl apply -f k8s/"]
    hooks:
      pre: ["echo '開始部署'", "run-tests.sh"]
      post: ["echo '部署完成'", "notify-slack.sh"]
      on_fail: ["echo '部署失敗'", "alert-oncall.sh"]
```

執行流程：`pre 鉤子` → `主命令` → `post 鉤子`（成功）/ `on_fail 鉤子`（失敗）

### 平行執行

設定 `parallel: true` 可讓多條命令同時運行：

```yaml
commands:
  test:
    run: ["go test ./...", "go vet ./...", "golangci-lint run"]
    parallel: true
    timeout: 300
```

### 環境設定

透過 `--env` 參數載入不同的環境變數檔案：

```bash
# 載入 ~/.config/shellforge/envs/production.yaml
shellforge run deploy --env=production
```

環境檔案格式：

```yaml
env:
  KUBECONFIG: ~/.kube/production-config
  APP_ENV: production
  DB_HOST: prod-db.internal
```

---

## 📦 內建模板

ShellForge 提供了五組開箱即用的命令模板：

| 模板 | 說明 | 包含命令 |
|------|------|----------|
| `docker` | Docker 容器管理 | ps, psa, logs, build, up, down, clean, shell |
| `git` | Git 版本控制 | status, log, diff, branch, push, pull, stash, pop, clean |
| `project` | 專案管理 | init-py, init-node, init-go, tree, count |
| `server` | 伺服器運維 | ports, disk, mem, top-proc, uptime, who |
| `network` | 網路診斷 | ping, dns, curl, trace, myip, ports |

```bash
# 初始化所有模板
shellforge init --all

# 只初始化指定模板
shellforge init docker
shellforge init git
```

---

## 🎨 Shell 補全

ShellForge 為主流 Shell 提供了完整的補全支援：

### Bash

```bash
# 暫時啟用
eval "$(shellforge completion bash)"

# 永久啟用（新增到 ~/.bashrc）
echo 'eval "$(shellforge completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

### Zsh

```bash
# 暫時啟用
eval "$(shellforge completion zsh)"

# 永久啟用（新增到 ~/.zshrc）
echo 'eval "$(shellforge completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

### Fish

```bash
# 暫時啟用
shellforge completion fish | source

# 永久啟用
shellforge completion fish > ~/.config/fish/completions/shellforge.fish
```

### PowerShell

```powershell
# 暫時啟用
shellforge completion powershell | Out-String | Invoke-Expression
```

---

## 💉 參數展開

ShellForge 支援多種參數展開方式，讓命令定義更加靈活：

| 語法 | 說明 | 範例 |
|------|------|------|
| `$0` | 命令名稱 | `echo $0` |
| `$1`, `$2`... | 位置參數 | `docker logs $1` |
| `$@` | 所有參數 | `gcc $@ -o output` |
| `$*` | 所有參數（單一字串） | `echo $*` |
| `$#` | 參數個數 | `echo "共 $# 個參數"` |
| `{{var}}` | 命名變數 | `docker build -t {{registry}}/{{project}} .` |
| `${var}` | 命名變數（備選語法） | `cd ${project}` |
| `${ENV}` | 系統環境變數 | `echo ${HOME}` |

使用範例：

```bash
# 定義命令
shellforge add greet --run="echo 'Hello, $1!'" --desc="打招呼"

# 使用命令
shellforge run greet World
# 輸出: Hello, World!
```

---

## 🏗️ 設計理念

- **零執行期依賴** — 單一二進位檔案分發，無需安裝額外執行期
- **約定優於設定** — 合理的預設值，開箱即用
- **開發者體驗優先** — 模糊搜尋、Shell 補全、詳細輸出模式，提升日常效率
- **可擴充性** — 模板系統、鉤子機制、環境設定，滿足各種場景需求

---

## 🗺️ 路線圖

- [ ] Web UI 命令管理介面
- [ ] 命令執行歷史與統計分析
- [ ] 遠端設定同步（基於 Git）
- [ ] 外掛系統，支援自訂命令類型
- [ ] 社群模板倉庫

---

## 📄 授權條款

本專案基於 [MIT 授權條款](LICENSE) 開源。

---

## 🤝 貢獻

歡迎提交 Issue 和 Pull Request！

1. Fork 本倉庫
2. 建立特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交變更 (`git commit -m 'Add some amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 發起 Pull Request

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/gitstq">gitstq</a>
</p>

---
---

<h1 id="english" align="center">
  <img src="https://img.shields.io/badge/Go-1.18+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/Version-1.0.0-4CAF50?style=flat-square" alt="Version">
  <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="License">
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey?style=flat-square" alt="Platform">
</h1>

<p align="center">
  <strong>ShellForge</strong> — A Lightweight YAML-Driven Shell Command Orchestration Engine
</p>

<p align="center">
  Define your frequently used shell commands in YAML config files with support for subcommands, environment variables, hooks, parallel execution, fuzzy search, templates, and more.
</p>

---

## Table of Contents

- [Features](#-features)
- [Installation](#-installation)
- [Quick Start](#-quick-start)
- [Command Reference](#-command-reference)
- [Configuration](#-configuration)
- [Core Concepts](#-core-concepts)
- [Built-in Templates](#-built-in-templates)
- [Shell Completion](#-shell-completion)
- [Argument Expansion](#-argument-expansion)
- [Design Philosophy](#-design-philosophy)
- [Roadmap](#-roadmap)
- [License](#-license)
- [Contributing](#-contributing)

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🎯 **YAML-Driven** | Define commands in simple YAML config files, no more scattered shell scripts |
| 🌳 **Subcommand Support** | Nested command groups (e.g., `docker ps`, `git status`) |
| 🔄 **Pre/Post/OnFail Hooks** | Automatically run scripts before/after command execution |
| ⚡ **Parallel Execution** | Run multiple commands concurrently for maximum efficiency |
| 🔍 **Fuzzy Search** | Intelligent matching algorithm to quickly find commands |
| 🏷️ **Tags & Groups** | Organize commands flexibly with tags and groups |
| 📦 **Built-in Templates** | Ready-to-use Docker, Git, Project, Server, Network command templates |
| 🌍 **Cross-Platform** | Single binary for Linux, macOS, and Windows |
| 🔧 **Environment Profiles** | Load different env configs for dev/staging/prod |
| 🎨 **Shell Completion** | Full support for Bash, Zsh, Fish, and PowerShell |
| 💉 **Argument Expansion** | `$0`, `$1`, `$@`, `$#`, `{{variables}}`, `${env}` |
| ✏️ **CLI Management** | Add, remove, and edit commands directly from the CLI |

---

## 📦 Installation

### Download Pre-built Binaries

```bash
# Linux (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-amd64 -o shellforge && chmod +x shellforge

# Linux (arm64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-linux-arm64 -o shellforge && chmod +x shellforge

# macOS (amd64)
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-darwin-amd64 -o shellforge && chmod +x shellforge

# Windows
curl -sL https://github.com/gitstq/shellforge/releases/latest/download/shellforge-windows-amd64.exe -o shellforge.exe
```

### Build from Source

```bash
git clone https://github.com/gitstq/shellforge.git
cd shellforge
go build -o shellforge ./cmd/shellforge/
```

### Global Install (Recommended)

```bash
# Move the binary to a directory in your PATH
sudo mv shellforge /usr/local/bin/
```

---

## 🚀 Quick Start

```bash
# 1. Initialize config with all built-in templates
shellforge init --all

# 2. List all available commands
shellforge list

# 3. Run a command
shellforge run git status
shellforge run docker ps
shellforge run server disk

# 4. Fuzzy search for commands
shellforge search docker
shellforge search network

# 5. Show command details
shellforge show docker

# 6. Add a new command directly from the CLI
shellforge add deploy --run="kubectl apply -f k8s/" --desc="Deploy application" --tag=deploy --group=ops

# 7. Open config in your editor
shellforge edit
```

---

## 📖 Command Reference

### `shellforge init [--all] [template]`

Initialize the configuration file.

```bash
# Create a minimal config
shellforge init

# Create a config with all built-in templates
shellforge init --all

# Create from a specific template
shellforge init docker
shellforge init git
```

Available templates: `docker`, `git`, `project`, `server`, `network`

### `shellforge list [-v] [--group=G] [--tag=T]`

List all defined commands.

```bash
# List all commands
shellforge list

# Verbose mode (show tags, aliases, etc.)
shellforge list -v

# Filter by group
shellforge list --group=devops

# Filter by tag
shellforge list --tag=docker
```

### `shellforge run <name> [args] [-v] [-n] [--env=name]`

Execute a specified command.

```bash
# Run a command
shellforge run git status

# Pass arguments
shellforge run docker logs my-container

# Verbose output mode
shellforge run deploy -v

# Dry run (show commands without executing)
shellforge run deploy -n

# Load a specific environment profile
shellforge run deploy --env=production
```

### `shellforge search <query>`

Fuzzy search for commands.

```bash
# Keyword search
shellforge search docker
shellforge search deploy

# Verbose mode
shellforge search docker -v

# JSON output
shellforge search docker --json
```

### `shellforge show <name>`

Display full details of a command.

```bash
shellforge show docker
shellforge show git
```

### `shellforge add <name>`

Add a new command from the CLI.

```bash
shellforge add build --run="go build -o app ./cmd/" --desc="Build project" --tag=build --group=dev
shellforge add lint --run="golangci-lint run" --run="go vet ./..." --desc="Run linters" --parallel
```

### `shellforge remove <name>`

Remove a specified command.

```bash
shellforge remove build
```

### `shellforge edit`

Open the config file in your system's default editor.

```bash
shellforge edit
```

### `shellforge completion <shell>`

Generate shell completion scripts.

```bash
shellforge completion bash
shellforge completion zsh
shellforge completion fish
shellforge completion powershell
```

### `shellforge version`

Display version information.

```bash
shellforge version
```

---

## ⚙️ Configuration

The default config path is `~/.config/shellforge/commands.yaml` (Linux/macOS) or `%APPDATA%/ShellForge/commands.yaml` (Windows).

### Full Configuration Example

```yaml
version: "1.0"

# Global shell setting (leave empty to use system default)
shell: ""

# Global working directory (leave empty to use current directory)
workdir: ""

# Global environment variables
env:
  APP_ENV: development
  LOG_LEVEL: info

# Named variables (reference as {{var}} in commands)
variables:
  project: myapp
  registry: ghcr.io/myorg

# Command definitions
commands:
  # Simple command
  hello:
    desc: "👋 Example command"
    run: ["echo 'Hello from ShellForge!'"]
    tags: [example]

  # Deploy command with hooks
  deploy:
    desc: "🚀 Deploy application"
    run: ["kubectl apply -f k8s/"]
    tags: [deploy, k8s]
    group: ops
    hooks:
      pre: ["echo 'Starting deployment...'", "kubectl version --client"]
      post: ["echo 'Deployment complete!'", "kubectl get pods"]
      on_fail: ["echo 'Deployment failed!'", "kubectl get events --sort-by=.metadata.creationTimestamp"]

  # Test command with parallel execution
  test:
    desc: "🧪 Run tests"
    run: ["go test ./...", "go vet ./..."]
    parallel: true
    timeout: 300

  # Command group with subcommands
  docker:
    desc: "🐳 Docker command collection"
    tags: [docker, devops]
    group: devops
    subcommands:
      ps:
        desc: "List running containers"
        run: ["docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'"]
      build:
        desc: "Build image"
        run: ["docker build -t $1 ."]
      logs:
        desc: "View container logs"
        run: ["docker logs --tail 100 -f $1"]

  # Command using variables
  publish:
    desc: "📤 Publish image"
    run: ["docker build -t {{registry}}/{{project}}:latest .", "docker push {{registry}}/{{project}}:latest"]
    tags: [docker, publish]
    group: ops

  # Command with condition check
  deploy-staging:
    desc: "🟡 Deploy to staging environment"
    run: ["kubectl apply -f k8s/staging/"]
    condition: "kubectl config current-context | grep -q staging"
    env:
      KUBECONFIG: ~/.kube/staging-config
```

### Config Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `version` | string | Config file version |
| `shell` | string | Global shell path, empty for system default |
| `workdir` | string | Global working directory, empty for current directory |
| `env` | map | Global environment variables |
| `variables` | map | Named variables, referenced as `{{key}}` in commands |
| `commands` | map | Command definitions |

### Command Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `desc` | string | Command description |
| `run` | []string | List of commands to execute |
| `tags` | []string | Tag list for categorization and filtering |
| `group` | string | Group assignment |
| `aliases` | []string | Command aliases |
| `parallel` | bool | Whether to run commands in parallel |
| `timeout` | int | Timeout in seconds, 0 for no limit |
| `workdir` | string | Command-specific working directory |
| `shell` | string | Command-specific shell |
| `env` | map | Command-specific environment variables |
| `condition` | string | Execution condition (shell expression) |
| `hooks.pre` | []string | Pre-hooks (run before command) |
| `hooks.post` | []string | Post-hooks (run after successful command) |
| `hooks.on_fail` | []string | On-fail hooks (run when command fails) |
| `subcommands` | map | Subcommand definitions |

---

## 🧠 Core Concepts

### Subcommands

ShellForge supports nested subcommand structures, allowing you to organize commands like a professional CLI tool:

```yaml
commands:
  docker:
    desc: "🐳 Docker command collection"
    subcommands:
      ps:
        desc: "List containers"
        run: ["docker ps"]
      build:
        desc: "Build image"
        run: ["docker build -t $1 ."]
```

Usage:

```bash
shellforge run docker ps
shellforge run docker build myapp
```

### Hook System

Hooks let you automatically execute scripts at key points in the command lifecycle:

```yaml
commands:
  deploy:
    run: ["kubectl apply -f k8s/"]
    hooks:
      pre: ["echo 'Starting deployment'", "run-tests.sh"]
      post: ["echo 'Deployment complete'", "notify-slack.sh"]
      on_fail: ["echo 'Deployment failed'", "alert-oncall.sh"]
```

Execution flow: `pre hooks` → `main command` → `post hooks` (on success) / `on_fail hooks` (on failure)

### Parallel Execution

Set `parallel: true` to run multiple commands concurrently:

```yaml
commands:
  test:
    run: ["go test ./...", "go vet ./...", "golangci-lint run"]
    parallel: true
    timeout: 300
```

### Environment Profiles

Load different environment variable files using the `--env` flag:

```bash
# Load ~/.config/shellforge/envs/production.yaml
shellforge run deploy --env=production
```

Environment file format:

```yaml
env:
  KUBECONFIG: ~/.kube/production-config
  APP_ENV: production
  DB_HOST: prod-db.internal
```

---

## 📦 Built-in Templates

ShellForge ships with five ready-to-use command template groups:

| Template | Description | Included Commands |
|----------|-------------|-------------------|
| `docker` | Docker container management | ps, psa, logs, build, up, down, clean, shell |
| `git` | Git version control | status, log, diff, branch, push, pull, stash, pop, clean |
| `project` | Project management | init-py, init-node, init-go, tree, count |
| `server` | Server administration | ports, disk, mem, top-proc, uptime, who |
| `network` | Network diagnostics | ping, dns, curl, trace, myip, ports |

```bash
# Initialize all templates
shellforge init --all

# Initialize a specific template only
shellforge init docker
shellforge init git
```

---

## 🎨 Shell Completion

ShellForge provides full completion support for major shells:

### Bash

```bash
# Temporary
eval "$(shellforge completion bash)"

# Permanent (add to ~/.bashrc)
echo 'eval "$(shellforge completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

### Zsh

```bash
# Temporary
eval "$(shellforge completion zsh)"

# Permanent (add to ~/.zshrc)
echo 'eval "$(shellforge completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

### Fish

```bash
# Temporary
shellforge completion fish | source

# Permanent
shellforge completion fish > ~/.config/fish/completions/shellforge.fish
```

### PowerShell

```powershell
# Temporary
shellforge completion powershell | Out-String | Invoke-Expression
```

---

## 💉 Argument Expansion

ShellForge supports multiple argument expansion syntaxes for flexible command definitions:

| Syntax | Description | Example |
|--------|-------------|---------|
| `$0` | Command name | `echo $0` |
| `$1`, `$2`... | Positional arguments | `docker logs $1` |
| `$@` | All arguments | `gcc $@ -o output` |
| `$*` | All arguments (single string) | `echo $*` |
| `$#` | Argument count | `echo "$# arguments"` |
| `{{var}}` | Named variable | `docker build -t {{registry}}/{{project}} .` |
| `${var}` | Named variable (alt syntax) | `cd ${project}` |
| `${ENV}` | System environment variable | `echo ${HOME}` |

Usage example:

```bash
# Define a command
shellforge add greet --run="echo 'Hello, $1!'" --desc="Greet someone"

# Use the command
shellforge run greet World
# Output: Hello, World!
```

---

## 🏗️ Design Philosophy

- **Zero runtime dependencies** — Single binary distribution, no additional runtime required
- **Convention over configuration** — Sensible defaults that work out of the box
- **Developer experience first** — Fuzzy search, shell completion, verbose mode for daily productivity
- **Extensibility** — Template system, hook mechanism, and environment profiles for any use case

---

## 🗺️ Roadmap

- [ ] Web UI for command management
- [ ] Command execution history & analytics
- [ ] Remote config sync (Git-based)
- [ ] Plugin system for custom command types
- [ ] Community template repository

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).

---

## 🤝 Contributing

Issues and Pull Requests are welcome!

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/gitstq">gitstq</a>
</p>
