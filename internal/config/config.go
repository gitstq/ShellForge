package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	AppName    = "shellforge"
	AppVersion = "1.0.0"
)

// GetConfigDir returns the platform-specific config directory
func GetConfigDir() string {
	var base string
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "Library", "Application Support")
	case "windows":
		base = os.Getenv("APPDATA")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, "AppData", "Roaming")
		}
	default: // linux, freebsd, etc.
		base = filepath.Join(os.Getenv("XDG_CONFIG_HOME"), ".config")
		if os.Getenv("XDG_CONFIG_HOME") == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, AppName)
}

// GetConfigPath returns the full path to the config file
func GetConfigPath() string {
	return filepath.Join(GetConfigDir(), "commands.yaml")
}

// GetTemplatesDir returns the path to the built-in templates directory
func GetTemplatesDir() string {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	return filepath.Join(dir, "templates")
}

// EnsureConfigDir creates the config directory if it doesn't exist
func EnsureConfigDir() error {
	dir := GetConfigDir()
	return os.MkdirAll(dir, 0755)
}

// GetHistoryPath returns the path to the execution history file
func GetHistoryPath() string {
	return filepath.Join(GetConfigDir(), "history.json")
}

// GetEnvFilePath returns the path to the environment variables file
func GetEnvFilePath(env string) string {
	if env == "" {
		env = "default"
	}
	return filepath.Join(GetConfigDir(), "envs", env+".yaml")
}

// PrintBanner prints the ShellForge banner
func PrintBanner() {
	banner := `
   ____                 __  __
  / __ \__  _________  / /_/ /_
 / / / / / / / ___/ _ \/ __/ __ \
/ /_/ / /_/ / /  /  __/ /_/ / / /
\___\_\__,_/_/   \___/\__/_/ /_/
`
	fmt.Fprintf(os.Stderr, "\033[36m%s\033[0m", banner)
	fmt.Fprintf(os.Stderr, "\033[90m   %s v%s — YAML-Driven Shell Command Orchestration Engine\033[0m\n\n", AppName, AppVersion)
}
