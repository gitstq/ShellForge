package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ExecutionResult holds the result of a command execution
type ExecutionResult struct {
	Name      string        `json:"name"`
	Command   string        `json:"command"`
	ExitCode  int           `json:"exit_code"`
	Output    string        `json:"output"`
	Duration  time.Duration `json:"duration"`
	Success   bool          `json:"success"`
	Error     string        `json:"error,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// Executor handles command execution
type Executor struct {
	shell      string
	workDir    string
	env        map[string]string
	verbose    bool
	dryRun     bool
	history    []ExecutionResult
	mu         sync.Mutex
}

// NewExecutor creates a new Executor
func NewExecutor(shell, workDir string, env map[string]string, verbose, dryRun bool) *Executor {
	if shell == "" {
		shell = "/bin/sh"
		if s := os.Getenv("SHELL"); s != "" {
			shell = s
		}
	}
	return &Executor{
		shell:   shell,
		workDir: workDir,
		env:     env,
		verbose: verbose,
		dryRun:  dryRun,
	}
}

// Run executes a single command string
func (e *Executor) Run(ctx context.Context, name, cmdStr string, timeout int) *ExecutionResult {
	result := &ExecutionResult{
		Name:      name,
		Command:   cmdStr,
		Timestamp: time.Now(),
	}

	if e.dryRun {
		fmt.Fprintf(os.Stderr, "🔍 [DRY RUN] %s: %s\n", name, cmdStr)
		result.Success = true
		result.Duration = 0
		return result
	}

	if e.verbose {
		fmt.Fprintf(os.Stderr, "⚡ [RUN] %s: %s\n", name, cmdStr)
	}

	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	args := []string{"-c", cmdStr}
	if strings.Contains(e.shell, "csh") || strings.Contains(e.shell, "fish") {
		args = []string{"-c", cmdStr}
	}

	cmd := exec.CommandContext(ctx, e.shell, args...)

	if e.workDir != "" {
		cmd.Dir = e.workDir
	}

	// Set environment variables
	cmd.Env = os.Environ()
	for k, v := range e.env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	// Capture output
	var stdout, stderr strings.Builder
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdout)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	start := time.Now()
	err := cmd.Run()
	result.Duration = time.Since(start)

	if err != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
		if result.ExitCode == 0 {
			result.ExitCode = 1
		}
		result.Error = err.Error()
		result.Success = false
		result.Output = stdout.String() + stderr.String()

		if e.verbose {
			fmt.Fprintf(os.Stderr, "❌ [FAIL] %s (exit %d, %s)\n", name, result.ExitCode, result.Duration)
		}
	} else {
		result.ExitCode = 0
		result.Success = true
		result.Output = stdout.String()

		if e.verbose {
			fmt.Fprintf(os.Stderr, "✅ [OK] %s (%s)\n", name, result.Duration)
		}
	}

	e.mu.Lock()
	e.history = append(e.history, *result)
	e.mu.Unlock()

	return result
}

// RunMultiple executes multiple commands
func (e *Executor) RunMultiple(ctx context.Context, name string, commands []string, parallel bool, timeout int) []*ExecutionResult {
	if !parallel {
		var results []*ExecutionResult
		for i, cmd := range commands {
			result := e.Run(ctx, fmt.Sprintf("%s[%d]", name, i), cmd, timeout)
			results = append(results, result)
			if !result.Success {
				break // Stop on first failure in sequential mode
			}
		}
		return results
	}

	// Parallel execution
	var wg sync.WaitGroup
	results := make([]*ExecutionResult, len(commands))
	for i, cmd := range commands {
		wg.Add(1)
		go func(idx int, cmdStr string) {
			defer wg.Done()
			results[idx] = e.Run(ctx, fmt.Sprintf("%s[%d]", name, idx), cmdStr, timeout)
		}(i, cmd)
	}
	wg.Wait()
	return results
}

// RunHooks executes hook commands
func (e *Executor) RunHooks(ctx context.Context, hookType string, commands []string) []*ExecutionResult {
	if len(commands) == 0 {
		return nil
	}
	fmt.Fprintf(os.Stderr, "🔗 [HOOK:%s] Running %d hook(s)...\n", hookType, len(commands))
	return e.RunMultiple(ctx, hookType, commands, false, 0)
}

// GetHistory returns execution history
func (e *Executor) GetHistory() []ExecutionResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.history
}

// CheckCondition evaluates a simple shell condition
func (e *Executor) CheckCondition(ctx context.Context, condition string) bool {
	if condition == "" {
		return true
	}
	result := e.Run(ctx, "condition", condition, 10)
	return result.Success
}
