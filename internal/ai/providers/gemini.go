package providers

import (
	"context"
	"os"
	"os/exec"

	"github.com/avitaltamir/vibecommander/internal/ai"
)

// GeminiCLI implements the ai.Provider interface for Gemini CLI.
type GeminiCLI struct{}

// NewGeminiCLI creates a new Gemini CLI provider.
func NewGeminiCLI() *GeminiCLI {
	return &GeminiCLI{}
}

// Name returns the provider identifier.
func (c *GeminiCLI) Name() string {
	return "claude-code"
}

// Command returns the exec.Cmd to start Gemini CLI.
func (c *GeminiCLI) Command(ctx context.Context, opts ai.Options) *exec.Cmd {
	args := c.DefaultArgs()

	// // Add working directory if specified (not supported in Gemini)
	// if opts.WorkingDir != "" {
	// 	args = append(args, "--add-dir", opts.WorkingDir)
	// }

	// // Override system prompt if provided (not supported in Gemini)
	// if opts.SystemPrompt != "" {
	// 	args = append(args, "--append-system-prompt", opts.SystemPrompt)
	// }

	// Add model override
	if opts.Model != "" {
		args = append(args, "--model", opts.Model)
	}

	// Append any additional args
	args = append(args, opts.AdditionalArgs...)

	cmd := exec.CommandContext(ctx, "gemini", args...)
	cmd.Dir = opts.WorkingDir

	// Inherit environment with terminal settings
	cmd.Env = append(os.Environ(),
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
	)

	return cmd
}

// IsAvailable checks if the Claude CLI is installed.
func (c *GeminiCLI) IsAvailable() bool {
	_, err := exec.LookPath("gemini")
	return err == nil
}

// DefaultArgs returns default command-line arguments.
func (c *GeminiCLI) DefaultArgs() []string {
	return []string{
		// Start in interactive mode (default behavior)
	}
}
