package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
	ColorBold   = "\033[1m"
)

// Success prints a success message
func Success(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, ColorGreen+"  ✅ "+format+ColorReset+"\n", args...)
}

// Error prints an error message
func Error(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, ColorRed+"  ❌ "+format+ColorReset+"\n", args...)
}

// Warning prints a warning message
func Warning(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, ColorYellow+"  ⚠️  "+format+ColorReset+"\n", args...)
}

// Info prints an info message
func Info(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, ColorCyan+"  ℹ️  "+format+ColorReset+"\n", args...)
}

// PrintCommandList prints a formatted list of commands
func PrintCommandList(commands map[string]interface{}, configPath string) {
	fmt.Fprintf(os.Stderr, ColorBold+"  📋 Available Commands"+ColorReset+"\n")
	fmt.Fprintf(os.Stderr, ColorGray+"  Config: %s"+ColorReset+"\n\n", configPath)

	count := 0
	for name, cmd := range commands {
		count++
		switch c := cmd.(type) {
		case map[string]interface{}:
			desc, _ := c["desc"].(string)
			if desc == "" {
				desc, _ = c["description"].(string)
			}
			tags := formatTags(c)
			fmt.Printf("  "+ColorGreen+"%-20s"+ColorReset+" %s %s\n", name, desc, tags)

			// Print subcommands
			if subs, ok := c["subcommands"].(map[string]interface{}); ok {
				for subName, subCmd := range subs {
					if sc, ok := subCmd.(map[string]interface{}); ok {
						subDesc, _ := sc["desc"].(string)
						if subDesc == "" {
							subDesc, _ = sc["description"].(string)
						}
						fmt.Printf("    "+ColorGray+"%-18s"+ColorReset+" %s\n", "└─ "+subName, subDesc)
					}
				}
			}
		default:
			fmt.Printf("  "+ColorGreen+"%-20s"+ColorReset+"\n", name)
		}
	}

	fmt.Fprintf(os.Stderr, ColorGray+"\n  Total: %d command(s)"+ColorReset+"\n", count)
}

// PrintCommandDetail prints detailed info about a command
func PrintCommandDetail(name string, cmd map[string]interface{}) {
	fmt.Fprintf(os.Stderr, ColorBold+"  📖 Command: %s"+ColorReset+"\n\n", name)

	if desc, ok := cmd["desc"].(string); ok && desc != "" {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Description:"+ColorReset+" %s\n", desc)
	}
	if desc, ok := cmd["description"].(string); ok && desc != "" {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Description:"+ColorReset+" %s\n", desc)
	}

	if aliases, ok := cmd["aliases"].([]interface{}); ok && len(aliases) > 0 {
		strs := make([]string, len(aliases))
		for i, a := range aliases {
			strs[i] = fmt.Sprintf("%v", a)
		}
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Aliases:"+ColorReset+" %s\n", strings.Join(strs, ", "))
	}

	if group, ok := cmd["group"].(string); ok && group != "" {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Group:"+ColorReset+" %s\n", group)
	}

	if tags, ok := cmd["tags"].([]interface{}); ok && len(tags) > 0 {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Tags:"+ColorReset+" %s\n", formatTagsFromInterface(tags))
	}

	if run, ok := cmd["run"].([]interface{}); ok && len(run) > 0 {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Commands:"+ColorReset+"\n")
		for i, r := range run {
			fmt.Printf("    %s %s\n", ColorYellow+fmt.Sprintf("[%d]", i)+ColorReset, r)
		}
	}

	if workdir, ok := cmd["workdir"].(string); ok && workdir != "" {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"WorkDir:"+ColorReset+" %s\n", workdir)
	}

	if shell, ok := cmd["shell"].(string); ok && shell != "" {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Shell:"+ColorReset+" %s\n", shell)
	}

	if env, ok := cmd["env"].(map[interface{}]interface{}); ok && len(env) > 0 {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Environment:"+ColorReset+"\n")
		for k, v := range env {
			fmt.Printf("    %s=%s\n", k, v)
		}
	}

	if parallel, ok := cmd["parallel"].(bool); ok && parallel {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Parallel:"+ColorReset+" true\n")
	}

	if timeout, ok := cmd["timeout"].(int); ok && timeout > 0 {
		fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Timeout:"+ColorReset+" %ds\n", timeout)
	}

	if hooks, ok := cmd["hooks"].(map[interface{}]interface{}); ok {
		if pre, ok := hooks["pre"].([]interface{}); ok && len(pre) > 0 {
			fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Pre-Hooks:"+ColorReset+" %v\n", pre)
		}
		if post, ok := hooks["post"].([]interface{}); ok && len(post) > 0 {
			fmt.Fprintf(os.Stderr, "  "+ColorCyan+"Post-Hooks:"+ColorReset+" %v\n", post)
		}
	}
}

// PrintJSON outputs data as JSON
func PrintJSON(data interface{}) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.Encode(data)
}

// PrintVersion prints version info
func PrintVersion(version, goVersion, buildTime string) {
	fmt.Fprintf(os.Stderr, ColorBold+"  ShellForge"+ColorReset+" v%s\n", version)
	fmt.Fprintf(os.Stderr, ColorGray+"  Go: %s"+ColorReset+"\n", goVersion)
	fmt.Fprintf(os.Stderr, ColorGray+"  Built: %s"+ColorReset+"\n", buildTime)
}

// PrintSummary prints execution summary
func PrintSummary(total, success, failed int, duration time.Duration) {
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, ColorBold+"  📊 Execution Summary"+ColorReset+"\n")
	fmt.Fprintf(os.Stderr, "  ─────────────────────────────\n")
	fmt.Fprintf(os.Stderr, "  Total:    %d\n", total)
	fmt.Fprintf(os.Stderr, "  "+ColorGreen+"Success:  %d"+ColorReset+"\n", success)
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "  "+ColorRed+"Failed:   %d"+ColorReset+"\n", failed)
	}
	fmt.Fprintf(os.Stderr, "  Duration: %s\n", duration.Round(time.Millisecond))
	fmt.Fprintf(os.Stderr, "  ─────────────────────────────\n")
}

func formatTags(cmd map[string]interface{}) string {
	tags, ok := cmd["tags"].([]interface{})
	if !ok || len(tags) == 0 {
		return ""
	}
	return formatTagsFromInterface(tags)
}

func formatTagsFromInterface(tags []interface{}) string {
	strs := make([]string, len(tags))
	for i, t := range tags {
		strs[i] = fmt.Sprintf("%v", t)
	}
	return ColorGray + "[" + strings.Join(strs, ", ") + "]" + ColorReset
}
