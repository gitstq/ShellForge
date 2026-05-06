package template

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// BuiltInTemplates contains built-in command templates
var BuiltInTemplates = map[string]string{
	"docker": `# Docker常用命令模板
commands:
  docker:
    desc: "🐳 Docker常用命令集合"
    tags: [docker, devops]
    group: devops
    subcommands:
      ps:
        desc: "查看运行中的容器"
        run: ["docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'"]
      psa:
        desc: "查看所有容器（含停止的）"
        run: ["docker ps -a --format 'table {{.Names}}\t{{.Status}}\t{{.Image}}'"]
      logs:
        desc: "查看容器日志"
        run: ["docker logs --tail 100 -f $1"]
      build:
        desc: "构建Docker镜像"
        run: ["docker build -t $1 ."]
      up:
        desc: "启动docker-compose服务"
        run: ["docker compose up -d"]
      down:
        desc: "停止docker-compose服务"
        run: ["docker compose down"]
      clean:
        desc: "清理未使用的Docker资源"
        run: ["docker system prune -af"]
      shell:
        desc: "进入容器Shell"
        run: ["docker exec -it $1 /bin/sh"]
`,
	"git": `# Git常用命令模板
commands:
  git:
    desc: "📦 Git常用命令集合"
    tags: [git, vcs]
    group: vcs
    subcommands:
      status:
        desc: "查看仓库状态"
        run: ["git status -sb"]
      log:
        desc: "查看最近提交日志"
        run: ["git log --oneline --graph -20"]
      diff:
        desc: "查看工作区变更"
        run: ["git diff --stat"]
      branch:
        desc: "列出所有分支"
        run: ["git branch -av"]
      push:
        desc: "推送当前分支到远程"
        run: ["git push origin HEAD"]
      pull:
        desc: "拉取并变基当前分支"
        run: ["git pull --rebase origin $1"]
      stash:
        desc: "暂存当前修改"
        run: ["git stash push -m $1"]
      pop:
        desc: "恢复最近暂存"
        run: ["git stash pop"]
      clean:
        desc: "清理未跟踪文件"
        run: ["git clean -fd"]
`,
	"project": `# 项目管理常用命令模板
commands:
  project:
    desc: "📁 项目管理常用命令"
    tags: [project, dev]
    group: dev
    subcommands:
      init-py:
        desc: "初始化Python项目"
        run: [
          "mkdir -p src tests docs",
          "touch src/__init__.py tests/__init__.py",
          "echo '# TODO' > README.md",
          "echo '*.pyc\n__pycache__/\n.venv/\ndist/\n*.egg-info/' > .gitignore"
        ]
      init-node:
        desc: "初始化Node.js项目"
        run: [
          "mkdir -p src tests",
          "echo '{\"name\": \"$1\", \"version\": \"1.0.0\"}' > package.json",
          "echo 'node_modules/\ndist/\n.env' > .gitignore"
        ]
      init-go:
        desc: "初始化Go项目"
        run: [
          "mkdir -p cmd internal pkg",
          "go mod init $1",
          "echo 'bin/\nvendor/' > .gitignore"
        ]
      tree:
        desc: "显示项目目录树"
        run: ["find . -type f -not -path '*/\\.git/*' -not -path '*/node_modules/*' -not -path '*/__pycache__/*' -not -path '*/vendor/*' | head -50 | sort"]
      count:
        desc: "统计项目代码行数"
        run: ["find . -name '*.go' -o -name '*.py' -o -name '*.ts' -o -name '*.js' | xargs wc -l 2>/dev/null | tail -1"]
`,
	"server": `# 服务器管理常用命令模板
commands:
  server:
    desc: "🖥️ 服务器管理常用命令"
    tags: [server, sysadmin]
    group: sysadmin
    subcommands:
      ports:
        desc: "查看监听端口"
        run: ["ss -tlnp 2>/dev/null || netstat -tlnp 2>/dev/null"]
      disk:
        desc: "查看磁盘使用情况"
        run: ["df -h | grep -v tmpfs"]
      mem:
        desc: "查看内存使用情况"
        run: ["free -h"]
      top-proc:
        desc: "查看CPU占用最高的进程"
        run: ["ps aux --sort=-%cpu | head -11"]
      uptime:
        desc: "查看系统运行时间"
        run: ["uptime"]
      who:
        desc: "查看当前登录用户"
        run: ["who -a"]
`,
	"network": `# 网络诊断常用命令模板
commands:
  net:
    desc: "🌐 网络诊断常用命令"
    tags: [network, sysadmin]
    group: sysadmin
    aliases: [network]
    subcommands:
      ping:
        desc: "Ping测试"
        run: ["ping -c 4 $1"]
      dns:
        desc: "DNS查询"
        run: ["nslookup $1 2>/dev/null || dig $1 2>/dev/null || host $1"]
      curl:
        desc: "HTTP请求测试"
        run: ["curl -sI $1"]
      trace:
        desc: "路由追踪"
        run: ["traceroute $1 2>/dev/null || tracepath $1"]
      myip:
        desc: "查看本机公网IP"
        run: ["curl -s ifconfig.me 2>/dev/null || curl -s ip.sb 2>/dev/null"]
      ports:
        desc: "扫描目标端口"
        run: ["nc -zv $1 $2 2>&1"]
`,
}

// GetTemplateNames returns list of available template names
func GetTemplateNames() []string {
	names := make([]string, 0, len(BuiltInTemplates))
	for name := range BuiltInTemplates {
		names = append(names, name)
	}
	return names
}

// GetTemplate returns the template content by name
func GetTemplate(name string) (string, bool) {
	content, ok := BuiltInTemplates[name]
	return content, ok
}

// InitFromTemplate initializes a config file from a built-in template
func InitFromTemplate(configPath, templateName string) error {
	content, ok := BuiltInTemplates[templateName]
	if !ok {
		return fmt.Errorf("template '%s' not found. Available: %s", templateName, strings.Join(GetTemplateNames(), ", "))
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return ioutil.WriteFile(configPath, []byte(content), 0644)
}

// InitAllTemplates initializes a config file with all templates merged
func InitAllTemplates(configPath string) error {
	// Parse each template and merge commands
	mergedCommands := make(map[string]interface{})

	for name, content := range BuiltInTemplates {
		var tmplCfg map[string]interface{}
		if err := yaml.Unmarshal([]byte(content), &tmplCfg); err != nil {
			continue
		}
		if cmds, ok := tmplCfg["commands"].(map[string]interface{}); ok {
			for cmdName, cmdDef := range cmds {
				mergedCommands[cmdName] = cmdDef
			}
		}
		_ = name
	}

	// Build final config
	finalCfg := map[string]interface{}{
		"version":   "1.0",
		"shell":     "",
		"workdir":   "",
		"env":       map[string]interface{}{},
		"variables": map[string]interface{}{},
		"commands":  mergedCommands,
	}

	data, err := yaml.Marshal(finalCfg)
	if err != nil {
		return err
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	header := "# ShellForge Command Configuration\n# Generated by: shellforge init --all\n\n"
	return ioutil.WriteFile(configPath, []byte(header+string(data)), 0644)
}
