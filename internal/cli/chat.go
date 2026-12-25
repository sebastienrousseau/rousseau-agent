//go:build !no_tui

package cli

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/agent/subagent"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools"
	"github.com/sebastienrousseau/rousseau-agent/internal/tools/builtin"
	"github.com/sebastienrousseau/rousseau-agent/internal/tui"
)

func newChatCmd(opts *Options) *cobra.Command {
	var (
		sessionID string
		title     string
	)
	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Open the interactive Bubble Tea chat",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := opts.Config
			provider, err := buildProvider(cfg)
			if err != nil {
				return err
			}

			ctx := cmd.Context()
			store, err := openStore(ctx, cfg.State)
			if err != nil {
				return err
			}
			defer func() { _ = store.Close() }() //nolint:errcheck // best-effort cleanup

			registry := tools.NewRegistry()
			guard, err := buildFSGuard(cfg.Tools.FS, cfg.Observability.AuditEgress)
			if err != nil {
				return err
			}
			registerFileTools(registry, guard)
			bash, err := buildBashTool(cfg.Tools.Bash)
			if err != nil {
				return fmt.Errorf("cli: build bash tool: %w", err)
			}
			registry.MustRegister(bash)
			// spawn_subagent — see daemon.go for the policy rationale.
			registry.MustRegister(builtin.NewSpawnSubagentTool(subagent.Policy{}))

			// Interactive-approver default for `chat`: the user IS
			// present, so per-tool prompts are the right UX. The
			// remembered "always allow / deny" answers within a
			// session make it non-annoying after the first prompt per
			// tool. Config can still supply a PatternApprover — when
			// present it wraps the interactive approver so
			// pre-approved calls skip the prompt entirely.
			interactive := tui.NewApprover()
			configured, err := buildApprover(cfg.Agent.Approver)
			if err != nil {
				return err
			}
			approver := chainApprovers(configured, interactive)

			compressor := buildCompressor(cfg.Agent.Compression, provider)
			ag := agent.New(provider, registry, opts.Logger, agent.Options{
				MaxIterations:      cfg.Agent.MaxIterations,
				ToolTimeout:        cfg.Agent.ToolTimeout,
				MaxToolOutputBytes: cfg.Agent.MaxToolOutputBytes,
				SystemPrompt:       systemPrompt(cfg.Agent.SystemPrompt),
				Approver:           approver,
				Compressor:         compressor,
			})

			session, err := loadOrCreateSession(ctx, store, sessionID, title)
			if err != nil {
				return err
			}

			model := tui.New(ag, store, opts.Logger, session)
			program := tea.NewProgram(model,
				tea.WithAltScreen(),
				tea.WithContext(ctx),
				tea.WithInput(cmd.InOrStdin()),
				tea.WithOutput(cmd.OutOrStdout()),
			)
			// Bind the approver to the program's Send after the
			// program exists but before Run — Send is safe on any
			// goroutine and messages are buffered until Run starts
			// draining. Doing it here (not in NewApprover) avoids the
			// chicken-and-egg between approver-goes-to-agent and
			// program-needs-model.
			interactive.Bind(program.Send)
			_, err = program.Run()
			return err
		},
	}
	cmd.Flags().StringVar(&sessionID, "session", "", "resume an existing session by id")
	cmd.Flags().StringVar(&title, "title", "", "title for a new session")
	return cmd
}
