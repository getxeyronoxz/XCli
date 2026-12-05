package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/getxeyronoxz/xcli/internal/app"
	"github.com/getxeyronoxz/xcli/internal/config"
	"github.com/getxeyronoxz/xcli/internal/db"
	"github.com/getxeyronoxz/xcli/internal/format"
	"github.com/getxeyronoxz/xcli/internal/llm/agent"
	"github.com/getxeyronoxz/xcli/internal/logging"
	"github.com/getxeyronoxz/xcli/internal/pubsub"
	"github.com/getxeyronoxz/xcli/internal/tui"
	"github.com/getxeyronoxz/xcli/internal/version"
	zone "github.com/lrstanley/bubblezone"
	"github.com/spf13/cobra"
)

// noProviderMessage is shown when XCli starts without any usable provider.
const noProviderMessage = `no model configured: XCli needs an API key for one provider.

Set one in the environment, for example:
  export ANTHROPIC_API_KEY=...
  export OPENAI_API_KEY=...
  export GEMINI_API_KEY=...
  export GROQ_API_KEY=...
  export OPENROUTER_API_KEY=...
  export NVIDIA_API_KEY=...
  export KILO_API_KEY=...
  export CLINE_API_KEY=...

or add it to ~/.xcli.json:
  {"providers": {"anthropic": {"apiKey": "..."}}}

Then run xcli again.`

var rootCmd = &cobra.Command{Use: "xcli",
	// Startup errors already carry the actionable message; dumping the full
	// usage text on every one of them buries it.
	SilenceUsage: true,
	Short:        "Terminal-based AI assistant for software development",
	Long: `XCli is a powerful terminal-based AI assistant that helps with software development tasks.
It provides an interactive chat interface with AI capabilities, code analysis, and LSP integration
to assist developers in writing, debugging, and understanding code directly from the terminal.`,
	Example: `
  # Run in interactive mode
  xcli

  # Run with debug logging
  xcli -d

  # Run with debug logging in a specific directory
  xcli -d -c /path/to/project

  # Print version
  xcli -v

  # Run a single non-interactive prompt
  xcli -p "Explain the use of context in Go"

  # Run a single non-interactive prompt with JSON output format
  xcli -p "Explain the use of context in Go" -f json
  `,
	RunE: func(cmd *cobra.Command, args []string) error {
		// If the help flag is set, show the help message
		if cmd.Flag("help").Changed {
			cmd.Help()
			return nil
		}
		if cmd.Flag("version").Changed {
			fmt.Println(version.String() + " " + version.Codename)
			return nil
		}

		// Load the config
		debug, _ := cmd.Flags().GetBool("debug")
		cwd, _ := cmd.Flags().GetString("cwd")
		prompt, _ := cmd.Flags().GetString("prompt")
		outputFormat, _ := cmd.Flags().GetString("output-format")
		quiet, _ := cmd.Flags().GetBool("quiet")
		headless, _ := cmd.Flags().GetBool("headless")

		// Validate format option
		if !format.IsValid(outputFormat) {
			return fmt.Errorf("invalid format option: %s\n%s", outputFormat, format.GetHelpText())
		}

		if cwd != "" {
			err := os.Chdir(cwd)
			if err != nil {
				return fmt.Errorf("failed to change directory: %v", err)
			}
		}
		if cwd == "" {
			c, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current working directory: %v", err)
			}
			cwd = c
		}
		_, err := config.Load(cwd, debug)
		if err != nil {
			return err
		}

		// Fail early with an actionable message when no provider is set up,
		// otherwise the error would be a cryptic "model not supported". Only
		// the non-interactive modes fail here: the TUI opens without a model
		// (status bar shows "Unknown", sending a message reports the missing
		// provider), the way opencode and Crush land on a setup surface
		// instead of exiting before first paint.
		if providerRequired(prompt, headless) && config.Get().Model == "" {
			return errors.New(noProviderMessage)
		}

		// The TUI needs a real terminal on both ends. With piped stdin or
		// stdout bubbletea waits forever for input that can never arrive, so
		// refuse early and point at the modes that work without one.
		if err := checkInteractiveTerminal(prompt, headless, isTerminalFile(os.Stdin), isTerminalFile(os.Stdout)); err != nil {
			return err
		}

		// Connect DB, this will also run migrations
		conn, err := db.Connect()
		if err != nil {
			return err
		}

		// Create main context for the application
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		app, err := app.New(ctx, conn)
		if err != nil {
			logging.Error("Failed to create app: %v", err)
			return err
		}
		// Defer shutdown here so it runs for both interactive and non-interactive modes
		defer app.Shutdown()

		// Initialize MCP tools early for both modes
		initMCPTools(ctx, app)

		// Headless JSONL mode
		if headless {
			return app.RunHeadless(ctx, os.Stdin, os.Stdout)
		}

		// Non-interactive mode
		if prompt != "" {
			// Run non-interactive flow using the App method
			return app.RunNonInteractive(ctx, prompt, outputFormat, quiet)
		}

		// Interactive mode
		// Set up the TUI
		zone.NewGlobal()
		// v2 moved the alternate screen from a program option to a
		// property of tea.View; appModel.View sets it.
		program := tea.NewProgram(
			tui.New(app),
		)

		// Setup the subscriptions, this will send services events to the TUI
		ch, cancelSubs := setupSubscriptions(app, ctx)

		// Create a context for the TUI message handler
		tuiCtx, tuiCancel := context.WithCancel(ctx)
		var tuiWg sync.WaitGroup
		tuiWg.Add(1)

		// Set up message handling for the TUI
		go func() {
			defer tuiWg.Done()
			defer logging.RecoverPanic("TUI-message-handler", func() {
				attemptTUIRecovery(program)
			})

			for {
				select {
				case <-tuiCtx.Done():
					logging.Info("TUI message handler shutting down")
					return
				case msg, ok := <-ch:
					if !ok {
						logging.Info("TUI message channel closed")
						return
					}
					program.Send(msg)
				}
			}
		}()

		// Cleanup function for when the program exits
		cleanup := func() {
			// Shutdown the app
			app.Shutdown()

			// Cancel subscriptions first
			cancelSubs()

			// Then cancel TUI message handler
			tuiCancel()

			// Wait for TUI message handler to finish
			tuiWg.Wait()

			logging.Info("All goroutines cleaned up")
		}

		// Run the TUI
		result, err := program.Run()
		cleanup()

		if err != nil {
			logging.Error("TUI error: %v", err)
			return fmt.Errorf("TUI error: %v", err)
		}

		logging.Info("TUI exited with result: %v", result)
		return nil
	},
}

// attemptTUIRecovery tries to recover the TUI after a panic
func attemptTUIRecovery(program *tea.Program) {
	logging.Info("Attempting to recover TUI after panic")

	// We could try to restart the TUI or gracefully exit
	// For now, we'll just quit the program to avoid further issues
	program.Quit()
}

func initMCPTools(ctx context.Context, app *app.App) {
	go func() {
		defer logging.RecoverPanic("MCP-goroutine", nil)

		// Create a context with timeout for the initial MCP tools fetch
		ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		// Set this up once with proper error handling
		agent.GetMcpTools(ctxWithTimeout, app.Permissions)
		logging.Info("MCP message handling goroutine exiting")
	}()
}

func setupSubscriber[T any](
	ctx context.Context,
	wg *sync.WaitGroup,
	name string,
	subscriber func(context.Context) <-chan pubsub.Event[T],
	outputCh chan<- tea.Msg,
) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer logging.RecoverPanic(fmt.Sprintf("subscription-%s", name), nil)

		subCh := subscriber(ctx)

		for {
			select {
			case event, ok := <-subCh:
				if !ok {
					logging.Info("subscription channel closed", "name", name)
					return
				}

				var msg tea.Msg = event

				select {
				case outputCh <- msg:
				case <-time.After(2 * time.Second):
					logging.Warn("message dropped due to slow consumer", "name", name)
				case <-ctx.Done():
					logging.Info("subscription cancelled", "name", name)
					return
				}
			case <-ctx.Done():
				logging.Info("subscription cancelled", "name", name)
				return
			}
		}
	}()
}

func setupSubscriptions(app *app.App, parentCtx context.Context) (chan tea.Msg, func()) {
	ch := make(chan tea.Msg, 100)

	wg := sync.WaitGroup{}
	ctx, cancel := context.WithCancel(parentCtx) // Inherit from parent context

	setupSubscriber(ctx, &wg, "logging", logging.Subscribe, ch)
	setupSubscriber(ctx, &wg, "sessions", app.Sessions.Subscribe, ch)
	setupSubscriber(ctx, &wg, "messages", app.Messages.Subscribe, ch)
	setupSubscriber(ctx, &wg, "permissions", app.Permissions.Subscribe, ch)
	setupSubscriber(ctx, &wg, "agent", app.Agent.Subscribe, ch)

	cleanupFunc := func() {
		logging.Info("Cancelling all subscriptions")
		cancel() // Signal all goroutines to stop

		waitCh := make(chan struct{})
		go func() {
			defer logging.RecoverPanic("subscription-cleanup", nil)
			wg.Wait()
			close(waitCh)
		}()

		select {
		case <-waitCh:
			logging.Info("All subscription goroutines completed successfully")
			close(ch) // Only close after all writers are confirmed done
		case <-time.After(5 * time.Second):
			logging.Warn("Timed out waiting for some subscription goroutines to complete")
			close(ch)
		}
	}
	return ch, cleanupFunc
}

// providerRequired reports whether this invocation cannot proceed without a
// configured model. Interactive mode can: it opens with no model and guides
// the user to configure one.
func providerRequired(prompt string, headless bool) bool {
	return prompt != "" || headless
}

// checkInteractiveTerminal rejects interactive runs whose stdin or stdout is
// not a terminal. Non-interactive modes never need one.
func checkInteractiveTerminal(prompt string, headless bool, stdinIsTTY, stdoutIsTTY bool) error {
	if prompt != "" || headless {
		return nil
	}
	if stdinIsTTY && stdoutIsTTY {
		return nil
	}
	return fmt.Errorf("xcli TUI needs a terminal, but stdin/stdout is not one. Run xcli from a terminal window (PowerShell, Windows Terminal, or your shell), or use a non-interactive mode:\n  xcli -p \"explain this repo\"\n  xcli --headless")
}

// isTerminalFile reports whether f is a character device (a terminal),
// which is false for pipes and redirected files.
func isTerminalFile(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("help", "h", false, "Help")
	rootCmd.Flags().BoolP("version", "v", false, "Version")
	rootCmd.Flags().BoolP("debug", "d", false, "Debug")
	rootCmd.Flags().StringP("cwd", "c", "", "Current working directory")
	rootCmd.Flags().StringP("prompt", "p", "", "Prompt to run in non-interactive mode")

	// Add format flag with validation logic
	rootCmd.Flags().StringP("output-format", "f", format.Text.String(),
		"Output format for non-interactive mode (text, json)")

	// Add quiet flag to hide spinner in non-interactive mode
	rootCmd.Flags().BoolP("quiet", "q", false, "Hide spinner in non-interactive mode")

	// Headless JSONL mode
	rootCmd.Flags().Bool("headless", false, "Run in headless JSONL stdin/stdout mode")

	// Register custom validation for the format flag
	rootCmd.RegisterFlagCompletionFunc("output-format", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return format.SupportedFormats, cobra.ShellCompDirectiveNoFileComp
	})
}
