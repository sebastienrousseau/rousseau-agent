//go:build no_tui

package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

func newChatCmd(_ *Options) *cobra.Command {
	return &cobra.Command{
		Use:   "chat",
		Short: "Interactive TUI chat (compiled out in no_tui build)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return errors.New("chat: interactive TUI compiled out under -tags=no_tui")
		},
	}
}
