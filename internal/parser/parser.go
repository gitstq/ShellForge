package parser

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Command represents a single command definition
type Command struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"desc"`
	Aliases     []string          `yaml:"aliases"`
	Commands    []string          `yaml:"run"`
	Env         map[string]string `yaml:"env"`
	WorkDir     string            `yaml:"workdir"`
	Shell       string            `yaml:"shell"`
	Tags        []string          `yaml:"tags"`
	Group       string            `yaml:"group"`
	Hooks       *Hooks            `yaml:"hooks"`
	Condition   string            `yaml:"condition"`
	Parallel    bool              `yaml:"parallel"`
	Timeout     int               `yaml:"timeout"` // seconds, 0 = no timeout
	Subcommands map[string]*Command `yaml:"subcommands"`
}

// Hooks defines pre/post execution hooks
type Hooks struct {
	Pre  []string `yaml:"pre"`
	Post []string `yaml:"post"`
	OnFail []string `yaml:"on_fail"`
}

// Config represents the full YAML configuration
type Config struct {
	Version   string              `yaml:"version"`
	Env       map[string]string   `yaml:"env"`
	Shell     string              `yaml:"shell"`
	WorkDir   string              `yaml:"workdir"`
	Variables map[string]string   `yaml:"variables"`
	Groups    map[string]string   `yaml:"groups"`
	Commands  map[string]*Command `yaml:"commands"`
	Includes  []string            `yaml:"includes"`
}

// ExpandArgs replaces positional arguments ($0, $1, $@, $#, etc.) in a string
func ExpandArgs(template string, args []string, variables map[string]string) string {
	result := template

	// Replace $# (number of args)
	result = strings.ReplaceAll(result, "$#", fmt.Sprintf("%d", len(args)))

	// Replace $@ (all args)
	result = strings.ReplaceAll(result, "$@", strings.Join(args, " "))

	// Replace $* (all args as single string)
	result = strings.ReplaceAll(result, "$*", strings.Join(args, " "))

	// Replace $0, $1, $2, ... positional args
	for i, arg := range args {
		result = strings.ReplaceAll(result, fmt.Sprintf("$%d", i), arg)
	}

	// Replace named variables {{var}}
	if variables != nil {
		for key, val := range variables {
			result = strings.ReplaceAll(result, "{{"+key+"}}", val)
			result = strings.ReplaceAll(result, "${"+key+"}", val)
		}
	}

	// Replace environment variables from OS
	envVarRegex := regexp.MustCompile(`\$\{(\w+)\}`)
	result = envVarRegex.ReplaceAllStringFunc(result, func(match string) string {
		varName := envVarRegex.FindStringSubmatch(match)[1]
		if val, ok := os.LookupEnv(varName); ok {
			return val
		}
		return match
	})

	return result
}

// ExpandArgsInCommand expands args in all command fields
func ExpandArgsInCommand(cmd *Command, args []string, variables map[string]string) {
	cmd.Description = ExpandArgs(cmd.Description, args, variables)
	cmd.WorkDir = ExpandArgs(cmd.WorkDir, args, variables)
	cmd.Condition = ExpandArgs(cmd.Condition, args, variables)

	for i, c := range cmd.Commands {
		cmd.Commands[i] = ExpandArgs(c, args, variables)
	}

	if cmd.Hooks != nil {
		for i, h := range cmd.Hooks.Pre {
			cmd.Hooks.Pre[i] = ExpandArgs(h, args, variables)
		}
		for i, h := range cmd.Hooks.Post {
			cmd.Hooks.Post[i] = ExpandArgs(h, args, variables)
		}
		for i, h := range cmd.Hooks.OnFail {
			cmd.Hooks.OnFail[i] = ExpandArgs(h, args, variables)
		}
	}

	for key, val := range cmd.Env {
		cmd.Env[key] = ExpandArgs(val, args, variables)
	}

	for name, sub := range cmd.Subcommands {
		ExpandArgsInCommand(sub, args, variables)
		_ = name
	}
}

// FindCommand finds a command by name or alias
func (c *Config) FindCommand(name string) (string, *Command) {
	// Direct match
	if cmd, ok := c.Commands[name]; ok {
		return name, cmd
	}

	// Search by alias
	for cmdName, cmd := range c.Commands {
		for _, alias := range cmd.Aliases {
			if alias == name {
				return cmdName, cmd
			}
		}
	}

	// Search subcommands (e.g., "docker build" -> commands["docker"].subcommands["build"])
	parts := strings.SplitN(name, " ", 2)
	if len(parts) == 2 {
		if parent, ok := c.Commands[parts[0]]; ok && parent.Subcommands != nil {
			if sub, ok := parent.Subcommands[parts[1]]; ok {
				return parts[1], sub
			}
		}
	}

	return "", nil
}

// FilterByTag returns commands matching the given tag
func (c *Config) FilterByTag(tag string) []*Command {
	var result []*Command
	for _, cmd := range c.Commands {
		for _, t := range cmd.Tags {
			if t == tag {
				result = append(result, cmd)
				break
			}
		}
	}
	return result
}

// FilterByGroup returns commands matching the given group
func (c *Config) FilterByGroup(group string) []*Command {
	var result []*Command
	for _, cmd := range c.Commands {
		if cmd.Group == group {
			result = append(result, cmd)
		}
	}
	return result
}
