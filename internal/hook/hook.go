package hook

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// HookType defines the type of hook
type HookType string

const (
	HookPreRun  HookType = "pre-run"
	HookPostRun HookType = "post-run"
	HookOnFail  HookType = "on-fail"
)

// Hook represents a shell hook script
type Hook struct {
	Type    HookType
	Command string
}

// ShellCompletion generates shell completion script
func GenerateCompletion(shellType string) string {
	switch shellType {
	case "bash":
		return generateBashCompletion()
	case "zsh":
		return generateZshCompletion()
	case "fish":
		return generateFishCompletion()
	case "powershell":
		return generatePowerShellCompletion()
	default:
		return generateBashCompletion()
	}
}

func generateBashCompletion() string {
	return `# ShellForge Bash Completion
_shellforge_completions() {
    local cur prev words cword
    _init_completion || return

    case ${prev} in
        shellforge)
            COMPREPLY=($(compgen -W "run list search show init edit add remove completion version help" -- "${cur}"))
            ;;
        run|show|remove)
            # Try to get command names from config
            local config_file="${XDG_CONFIG_HOME:-$HOME/.config}/shellforge/commands.yaml"
            if [[ -f "$config_file" ]]; then
                local cmds=$(grep -E '^\s+\w+:' "$config_file" | sed 's/://g' | awk '{print $1}' | tr '\n' ' ')
                COMPREPLY=($(compgen -W "$cmds" -- "${cur}"))
            fi
            ;;
        init)
            COMPREPLY=($(compgen -W "--all --template" -- "${cur}"))
            ;;
        search)
            ;;
        completion)
            COMPREPLY=($(compgen -W "bash zsh fish powershell" -- "${cur}"))
            ;;
        *)
            ;;
    esac
} &&
complete -F _shellforge_completions shellforge
`
}

func generateZshCompletion() string {
	return `#compdef shellforge

_shellforge() {
    local -a commands
    commands=(
        'run:Execute a command by name'
        'list:List all available commands'
        'search:Search commands by keyword'
        'show:Show command details'
        'init:Initialize config file'
        'edit:Open config in editor'
        'add:Add a new command'
        'remove:Remove a command'
        'completion:Generate shell completion'
        'version:Show version info'
        'help:Show help'
    )

    if (( CURRENT == 2 )); then
        _describe 'command' commands
    elif (( CURRENT == 3 )); then
        case $words[2] in
            init)
                _values 'flags' '--all' '--template'
                ;;
            completion)
                _values 'shells' bash zsh fish powershell
                ;;
        esac
    fi
}

_shellforge
`
}

func generateFishCompletion() string {
	return `# ShellForge Fish Completion
complete -c shellforge -f

complete -c shellforge -n __fish_use_subcommand -a run -d 'Execute a command'
complete -c shellforge -n __fish_use_subcommand -a list -d 'List all commands'
complete -c shellforge -n __fish_use_subcommand -a search -d 'Search commands'
complete -c shellforge -n __fish_use_subcommand -a show -d 'Show command details'
complete -c shellforge -n __fish_use_subcommand -a init -d 'Initialize config'
complete -c shellforge -n __fish_use_subcommand -a edit -d 'Edit config'
complete -c shellforge -n __fish_use_subcommand -a add -d 'Add command'
complete -c shellforge -n __fish_use_subcommand -a remove -d 'Remove command'
complete -c shellforge -n __fish_use_subcommand -a completion -d 'Shell completion'
complete -c shellforge -n __fish_use_subcommand -a version -d 'Show version'
complete -c shellforge -n __fish_use_subcommand -a help -d 'Show help'

complete -c shellforge -n '__fish_seen_subcommand_from init' -l all -d 'Init with all templates'
complete -c shellforge -n '__fish_seen_subcommand_from init' -l template -d 'Init from template'
complete -c shellforge -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish powershell'
`
}

func generatePowerShellCompletion() string {
	return `# ShellForge PowerShell Completion
Register-ArgumentCompleter -Native -CommandName shellforge -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('run', 'list', 'search', 'show', 'init', 'edit', 'add', 'remove', 'completion', 'version', 'help')
    if ($commandAst.CommandElements.Count -eq 1) {
        $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
    }
}
`
}

// GetShellType detects the current shell type
func GetShellType() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = os.Getenv("COMSPEC")
	}

	if strings.Contains(shell, "bash") {
		return "bash"
	}
	if strings.Contains(shell, "zsh") {
		return "zsh"
	}
	if strings.Contains(shell, "fish") {
		return "fish"
	}
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "bash"
}

// GetCompletionInstallCmd returns the command to install completion for the current shell
func GetCompletionInstallCmd(shellType string) string {
	exe, _ := os.Executable()
	exeName := filepath.Base(exe)

	switch shellType {
	case "bash":
		return fmt.Sprintf("eval \"$(%s completion bash)\"", exeName)
	case "zsh":
		return fmt.Sprintf("eval \"$(%s completion zsh)\"", exeName)
	case "fish":
		return fmt.Sprintf("%s completion fish | source", exeName)
	case "powershell":
		return fmt.Sprintf("%s completion powershell | Out-String | Invoke-Expression", exeName)
	default:
		return fmt.Sprintf("eval \"$(%s completion bash)\"", exeName)
	}
}

// OpenEditor opens the config file in the user's preferred editor
func OpenEditor(configPath string) error {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		// Try common editors
		editors := []string{"vim", "nano", "code", "vi"}
		for _, e := range editors {
			if path, err := exec.LookPath(e); err == nil {
				editor = path
				break
			}
		}
	}
	if editor == "" {
		return fmt.Errorf("no editor found. Set $EDITOR environment variable")
	}

	cmd := exec.Command(editor, configPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
