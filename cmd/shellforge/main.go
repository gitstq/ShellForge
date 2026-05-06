package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"github.com/gitstq/shellforge/internal/config"
	"github.com/gitstq/shellforge/internal/executor"
	"github.com/gitstq/shellforge/internal/hook"
	"github.com/gitstq/shellforge/internal/parser"
	"github.com/gitstq/shellforge/internal/search"
	"github.com/gitstq/shellforge/internal/template"
	"github.com/gitstq/shellforge/pkg/output"
	"gopkg.in/yaml.v3"
)

var (
	buildTime = "unknown"
	goVersion = "unknown"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "run", "r":
		handleRun(args)
	case "list", "ls", "l":
		handleList(args)
	case "search", "s", "find":
		handleSearch(args)
	case "show", "info":
		handleShow(args)
	case "init":
		handleInit(args)
	case "edit", "e":
		handleEdit()
	case "add":
		handleAdd(args)
	case "remove", "rm", "del":
		handleRemove(args)
	case "completion":
		handleCompletion(args)
	case "version", "v", "--version", "-v":
		output.PrintVersion(config.AppVersion, goVersion, buildTime)
	case "help", "--help", "-h":
		printUsage()
	default:
		// Try to run as a command directly
		handleRun(os.Args[1:])
	}
}

func handleRun(args []string) {
	if len(args) == 0 {
		output.Error("No command specified. Use: shellforge run <command> [args...]")
		os.Exit(1)
	}

	cfg, _ := loadConfigOrExit()

	// Parse flags first, separate from command and command args
	verbose := false
	dryRun := false
	envFile := ""
	runArgs := make([]string, 0, len(args))

	for _, a := range args {
		switch a {
		case "-v", "--verbose":
			verbose = true
		case "-n", "--dry-run":
			dryRun = true
		default:
			if strings.HasPrefix(a, "--env=") {
				envFile = strings.TrimPrefix(a, "--env=")
			} else {
				runArgs = append(runArgs, a)
			}
		}
	}

	if len(runArgs) == 0 {
		output.Error("No command specified.")
		os.Exit(1)
	}

	// Try to find command: first try full name, then try "parent subcommand" pattern
	cmdName := runArgs[0]
	cmdArgs := runArgs[1:]

	// If we have remaining args, try "cmd subcmd" lookup first
	if len(cmdArgs) > 0 {
		fullName := cmdName + " " + cmdArgs[0]
		if _, cmd := cfg.FindCommand(fullName); cmd != nil {
			cmdName = fullName
			cmdArgs = cmdArgs[1:]
		}
	}

	// Load environment file if specified
	envVars := make(map[string]string)
	if envFile != "" {
		envPath := config.GetEnvFilePath(envFile)
		env, err := parser.LoadEnvFile(envPath)
		if err != nil {
			output.Warning("Failed to load env file: %s", err)
		} else if env != nil {
			envVars = env
		}
	}

	// Find command
	name, cmd := cfg.FindCommand(cmdName)
	if cmd == nil {
		output.Error("Command '%s' not found. Use 'shellforge list' to see available commands.", cmdName)
		os.Exit(1)
	}

	// Expand arguments
	parser.ExpandArgsInCommand(cmd, cmdArgs, cfg.Variables)

	// Merge environment variables
	for k, v := range envVars {
		if cmd.Env == nil {
			cmd.Env = make(map[string]string)
		}
		cmd.Env[k] = v
	}

	// Create executor
	exec := executor.NewExecutor(cmd.Shell, cmd.WorkDir, cmd.Env, verbose, dryRun)

	// Check condition
	ctx := context.Background()
	if cmd.Condition != "" {
		if !exec.CheckCondition(ctx, cmd.Condition) {
			output.Warning("Condition not met, skipping command: %s", name)
			os.Exit(0)
		}
	}

	// Run pre-hooks
	if cmd.Hooks != nil && len(cmd.Hooks.Pre) > 0 {
		hookResults := exec.RunHooks(ctx, "PRE", cmd.Hooks.Pre)
		for _, hr := range hookResults {
			if !hr.Success {
				output.Error("Pre-hook failed: %s", hr.Command)
				if cmd.Hooks.OnFail != nil {
					exec.RunHooks(ctx, "ON_FAIL", cmd.Hooks.OnFail)
				}
				os.Exit(1)
			}
		}
	}

	// Run main commands
	start := time.Now()
	results := exec.RunMultiple(ctx, name, cmd.Commands, cmd.Parallel, cmd.Timeout)
	duration := time.Since(start)

	// Run post-hooks
	allSuccess := true
	for _, r := range results {
		if !r.Success {
			allSuccess = false
			break
		}
	}

	if allSuccess && cmd.Hooks != nil && len(cmd.Hooks.Post) > 0 {
		exec.RunHooks(ctx, "POST", cmd.Hooks.Post)
	}

	if !allSuccess && cmd.Hooks != nil && len(cmd.Hooks.OnFail) > 0 {
		exec.RunHooks(ctx, "ON_FAIL", cmd.Hooks.OnFail)
	}

	// Print summary
	successCount := 0
	failCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		} else {
			failCount++
		}
	}
	output.PrintSummary(len(results), successCount, failCount, duration)

	if failCount > 0 {
		os.Exit(1)
	}
}

func handleList(args []string) {
	cfg, cfgPath := loadConfigOrExit()

	verbose := false
	groupFilter := ""
	tagFilter := ""

	for _, a := range args {
		switch a {
		case "-v", "--verbose":
			_ = verbose // used by list display
			verbose = true
		default:
			if strings.HasPrefix(a, "--group=") {
				groupFilter = strings.TrimPrefix(a, "--group=")
			} else if strings.HasPrefix(a, "--tag=") {
				tagFilter = strings.TrimPrefix(a, "--tag=")
			}
		}
	}

	if groupFilter != "" {
		cmds := cfg.FilterByGroup(groupFilter)
		if len(cmds) == 0 {
			output.Warning("No commands found in group '%s'", groupFilter)
			return
		}
		fmt.Fprintf(os.Stderr, output.ColorBold+"  📋 Commands in group: %s"+output.ColorReset+"\n\n", groupFilter)
		for _, cmd := range cmds {
			fmt.Printf("  "+output.ColorGreen+"%-20s"+output.ColorReset+" %s\n", cmd.Name, cmd.Description)
		}
		fmt.Fprintf(os.Stderr, output.ColorGray+"\n  Total: %d command(s)"+output.ColorReset+"\n", len(cmds))
		return
	}

	if tagFilter != "" {
		cmds := cfg.FilterByTag(tagFilter)
		if len(cmds) == 0 {
			output.Warning("No commands found with tag '%s'", tagFilter)
			return
		}
		fmt.Fprintf(os.Stderr, output.ColorBold+"  📋 Commands with tag: %s"+output.ColorReset+"\n\n", tagFilter)
		for _, cmd := range cmds {
			fmt.Printf("  "+output.ColorGreen+"%-20s"+output.ColorReset+" %s\n", cmd.Name, cmd.Description)
		}
		fmt.Fprintf(os.Stderr, output.ColorGray+"\n  Total: %d command(s)"+output.ColorReset+"\n", len(cmds))
		return
	}

	// Use raw YAML map for display
	data, _ := ioutil.ReadFile(cfgPath)
	var rawCfg map[string]interface{}
	yaml.Unmarshal(data, &rawCfg)
	if commands, ok := rawCfg["commands"].(map[string]interface{}); ok {
		output.PrintCommandList(commands, cfgPath)
	} else {
		fmt.Fprintf(os.Stderr, "  No commands defined in %s\n", cfgPath)
	}
}

func handleSearch(args []string) {
	if len(args) == 0 {
		output.Error("Search query required. Use: shellforge search <query>")
		os.Exit(1)
	}

	cfg, _ := loadConfigOrExit()
	query := strings.Join(args, " ")

	verbose := false
	jsonOutput := false
	realArgs := make([]string, 0)
	for _, a := range args {
		if a == "-v" || a == "--verbose" {
			verbose = true
		} else if a == "--json" || a == "-j" {
			jsonOutput = true
		} else {
			realArgs = append(realArgs, a)
		}
	}
	if len(realArgs) > 0 {
		query = strings.Join(realArgs, " ")
	}

	results := search.FuzzySearch(cfg.Commands, query)

	if jsonOutput {
		output.PrintJSON(results)
		return
	}

	search.PrintResults(results, verbose)
}

func handleShow(args []string) {
	if len(args) == 0 {
		output.Error("Command name required. Use: shellforge show <command>")
		os.Exit(1)
	}

	cfg, cfgPath := loadConfigOrExit()
	cmdName := args[0]

	name, cmd := cfg.FindCommand(cmdName)
	if cmd == nil {
		output.Error("Command '%s' not found.", cmdName)
		os.Exit(1)
	}

	// Use raw YAML for detailed display
	data, _ := ioutil.ReadFile(cfgPath)
	var rawCfg map[string]interface{}
	yaml.Unmarshal(data, &rawCfg)

	if commands, ok := rawCfg["commands"].(map[string]interface{}); ok {
		// Try direct match
		if v, exists := commands[name]; exists {
			if cmdMap, ok := v.(map[string]interface{}); ok {
				output.PrintCommandDetail(name, cmdMap)
				return
			}
		}
		// Try subcommand match
		parts := strings.SplitN(cmdName, " ", 2)
		if len(parts) == 2 {
			if parent, ok := commands[parts[0]].(map[string]interface{}); ok {
				if subs, ok := parent["subcommands"].(map[string]interface{}); ok {
					if sub, ok := subs[parts[1]].(map[string]interface{}); ok {
						output.PrintCommandDetail(cmdName, sub)
						return
					}
				}
			}
		}
	}
}

func handleInit(args []string) {
	config.EnsureConfigDir()
	configPath := config.GetConfigPath()

	allTemplates := false
	templateName := ""

	for _, a := range args {
		if a == "--all" || a == "-a" {
			allTemplates = true
		} else if strings.HasPrefix(a, "--template=") {
			templateName = strings.TrimPrefix(a, "--template=")
		} else if a != "" && !strings.HasPrefix(a, "-") {
			templateName = a
		}
	}

	if _, err := os.Stat(configPath); err == nil {
		output.Warning("Config file already exists: %s", configPath)
		output.Info("Use 'shellforge edit' to modify, or delete the file first.")
		return
	}

	if allTemplates {
		if err := template.InitAllTemplates(configPath); err != nil {
			output.Error("Failed to initialize: %s", err)
			os.Exit(1)
		}
		output.Success("Initialized with all templates: %s", configPath)
		output.Info("Available template groups: %s", strings.Join(template.GetTemplateNames(), ", "))
	} else if templateName != "" {
		if err := template.InitFromTemplate(configPath, templateName); err != nil {
			output.Error("Failed to initialize: %s", err)
			os.Exit(1)
		}
		output.Success("Initialized from template '%s': %s", templateName, configPath)
	} else {
		// Create minimal config
		minimal := `# ShellForge Command Configuration
# Docs: https://github.com/gitstq/shellforge

version: "1.0"

# Global settings
shell: ""
workdir: ""

# Global environment variables
env: {}

# Named variables (use as {{var}} in commands)
variables: {}

# Command definitions
commands:
  hello:
    desc: "👋 Hello World - Example command"
    run: ["echo 'Hello from ShellForge!'"]
    tags: [example]
`
		dir := config.GetConfigDir()
		os.MkdirAll(dir, 0755)
		if err := ioutil.WriteFile(configPath, []byte(minimal), 0644); err != nil {
			output.Error("Failed to create config: %s", err)
			os.Exit(1)
		}
		output.Success("Created config file: %s", configPath)
		output.Info("Run 'shellforge init --all' to init with all built-in templates")
		output.Info("Available templates: %s", strings.Join(template.GetTemplateNames(), ", "))
	}
}

func handleEdit() {
	configPath := config.GetConfigPath()
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		output.Error("Config file not found. Run 'shellforge init' first.")
		os.Exit(1)
	}
	if err := hook.OpenEditor(configPath); err != nil {
		output.Error("Failed to open editor: %s", err)
		os.Exit(1)
	}
}

func handleAdd(args []string) {
	if len(args) < 2 {
		output.Error("Usage: shellforge add <name> --run 'command1' --run 'command2'")
		os.Exit(1)
	}

	configPath := config.GetConfigPath()
	cfg, err := parser.LoadConfig(configPath)
	if err != nil {
		output.Error("Failed to load config: %s", err)
		os.Exit(1)
	}

	name := args[0]
	if _, exists := cfg.Commands[name]; exists {
		output.Error("Command '%s' already exists.", name)
		os.Exit(1)
	}

	newCmd := &parser.Command{
		Name:     name,
		Commands: []string{},
	}

	// Parse simple args
	for i := 1; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--desc="):
			newCmd.Description = strings.TrimPrefix(args[i], "--desc=")
		case strings.HasPrefix(args[i], "--run="):
			newCmd.Commands = append(newCmd.Commands, strings.TrimPrefix(args[i], "--run="))
		case strings.HasPrefix(args[i], "--tag="):
			newCmd.Tags = append(newCmd.Tags, strings.TrimPrefix(args[i], "--tag="))
		case strings.HasPrefix(args[i], "--group="):
			newCmd.Group = strings.TrimPrefix(args[i], "--group=")
		case strings.HasPrefix(args[i], "--alias="):
			newCmd.Aliases = append(newCmd.Aliases, strings.TrimPrefix(args[i], "--alias="))
		case strings.HasPrefix(args[i], "--workdir="):
			newCmd.WorkDir = strings.TrimPrefix(args[i], "--workdir=")
		case strings.HasPrefix(args[i], "--env="):
			parts := strings.SplitN(strings.TrimPrefix(args[i], "--env="), "=", 2)
			if len(parts) == 2 {
				if newCmd.Env == nil {
					newCmd.Env = make(map[string]string)
				}
				newCmd.Env[parts[0]] = parts[1]
			}
		case args[i] == "--parallel":
			newCmd.Parallel = true
		}
	}

	if len(newCmd.Commands) == 0 {
		output.Error("At least one --run command is required.")
		os.Exit(1)
	}

	cfg.Commands[name] = newCmd
	if err := parser.SaveConfig(configPath, cfg); err != nil {
		output.Error("Failed to save config: %s", err)
		os.Exit(1)
	}

	output.Success("Added command '%s'", name)
}

func handleRemove(args []string) {
	if len(args) < 1 {
		output.Error("Usage: shellforge remove <name>")
		os.Exit(1)
	}

	configPath := config.GetConfigPath()
	cfg, err := parser.LoadConfig(configPath)
	if err != nil {
		output.Error("Failed to load config: %s", err)
		os.Exit(1)
	}

	name := args[0]
	if _, exists := cfg.Commands[name]; !exists {
		output.Error("Command '%s' not found.", name)
		os.Exit(1)
	}

	delete(cfg.Commands, name)
	if err := parser.SaveConfig(configPath, cfg); err != nil {
		output.Error("Failed to save config: %s", err)
		os.Exit(1)
	}

	output.Success("Removed command '%s'", name)
}

func handleCompletion(args []string) {
	shellType := "bash"
	if len(args) > 0 {
		shellType = args[0]
	}
	fmt.Print(hook.GenerateCompletion(shellType))
}

func loadConfigOrExit() (*parser.Config, string) {
	configPath := config.GetConfigPath()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		config.PrintBanner()
		output.Warning("Config file not found: %s", configPath)
		output.Info("Run 'shellforge init' to create a new config file.")
		output.Info("Run 'shellforge init --all' to init with all built-in templates.")
		os.Exit(1)
	}

	cfg, err := parser.LoadConfig(configPath)
	if err != nil {
		output.Error("Failed to parse config: %s", err)
		os.Exit(1)
	}

	return cfg, configPath
}

func printUsage() {
	config.PrintBanner()
	usage := `  Usage: shellforge <command> [options] [args...]

  Commands:
    run <name> [args]     Execute a command by name
    list [-v] [--group=G] [--tag=T]  List all commands
    search <query> [-v]   Search commands by keyword
    show <name>           Show command details
    init [--all] [tmpl]   Initialize config file
    edit                  Open config in $EDITOR
    add <name> --run=...  Add a new command
    remove <name>         Remove a command
    completion <shell>    Generate shell completion script
    version               Show version info
    help                  Show this help

  Quick Start:
    shellforge init --all         # Init with all templates
    shellforge list               # List commands
    shellforge run hello          # Run a command
    shellforge search docker      # Search commands

  Config: %s

  Flags (for run):
    -v, --verbose     Show detailed output
    -n, --dry-run     Show commands without executing
    --env=<name>      Load environment file
`
	fmt.Fprintf(os.Stderr, usage, config.GetConfigPath())
}
