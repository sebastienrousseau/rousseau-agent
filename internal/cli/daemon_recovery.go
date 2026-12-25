package cli

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
	"github.com/sebastienrousseau/rousseau-agent/internal/senderkey"
)

// maxLedgerLines bounds the tool calls listed in a restart notice.
const maxLedgerLines = 10

// interruptedNotice is sent to a sender whose turn a restart cut off.
func interruptedNotice(preview string, ledger []agent.LedgerEntry) string {
	var b strings.Builder
	b.WriteString("I was restarted while working on your message (\"" + preview + "\"), so you did not get a reply.")
	if len(ledger) == 0 {
		b.WriteString(" Nothing had run yet; send it again when you are ready.")
		return b.String()
	}
	b.WriteString(" Before the restart I had run:")
	for i, e := range ledger {
		if i == maxLedgerLines {
			fmt.Fprintf(&b, "\n- …and %d more", len(ledger)-maxLedgerLines)
			break
		}
		b.WriteString("\n- " + e.Tool)
		if e.Detail != "" {
			b.WriteString(" " + e.Detail)
		}
		if e.Failed {
			b.WriteString(" (failed or unfinished)")
		}
	}
	b.WriteString("\nAsk me what state things are in before sending it again.")
	return b.String()
}

type ledgerFunc func(ctx context.Context, sender string) []agent.LedgerEntry
type resumeFunc func(ctx context.Context, sender string) (string, error)

type restartRecovery struct {
	ledger ledgerFunc
	resume resumeFunc
}

// RestartRecovery builds the recovery for transportName from the
// daemon's stores and router.
func (w *daemonWiring) RestartRecovery(transportName string) restartRecovery {
	rec := restartRecovery{ledger: w.TurnLedger(transportName)}
	if w.ResumeInterrupted {
		router := w.routerFor(transportName)
		rec.resume = func(ctx context.Context, sender string) (string, error) {
			if w.TurnTimeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, w.TurnTimeout)
				defer cancel()
			}
			return router.Resume(ctx, sender)
		}
	}
	return rec
}

// TurnLedger looks up the side effects of sender's latest turn on
// transportName from the checkpointed session.
func (w *daemonWiring) TurnLedger(transportName string) ledgerFunc {
	return func(ctx context.Context, sender string) []agent.LedgerEntry {
		if w.JIDMap == nil || w.Sessions == nil {
			return nil
		}
		id, ok, err := w.JIDMap.Get(ctx, senderkey.Make(transportName, sender))
		if err != nil || !ok {
			return nil
		}
		sess, err := w.Sessions.Load(ctx, id)
		if err != nil {
			return nil
		}
		return agent.TurnLedger(sess)
	}
}

const resumedPrefix = "(Resumed after a restart.)\n\n"

// notifyInterruptedTurns handles each turn on transport that the last
// shutdown cut off.
func notifyInterruptedTurns(ctx context.Context, j turnJournal, transportName string, rec restartRecovery, deliver func(ctx context.Context, to, body string) error, logger *slog.Logger) {
	if j == nil {
		return
	}
	turns, err := j.TakeInterrupted(ctx, transportName)
	if err != nil {
		logger.Warn("turn_journal.take_failed", slog.String("err", err.Error()))
		return
	}
	for _, t := range turns {
		body, outcome := recoverTurn(ctx, rec, t.Sender, t.Preview, logger)
		if err := deliver(ctx, t.Sender, body); err != nil {
			logger.Warn("turn_journal.notify_failed", slog.String("to", t.Sender), slog.String("err", err.Error()))
			continue
		}
		logger.Info("turn_journal."+outcome, slog.String("transport", transportName), slog.String("to", t.Sender))
	}
}

func recoverTurn(ctx context.Context, rec restartRecovery, sender, preview string, logger *slog.Logger) (string, string) {
	if rec.resume != nil {
		reply, err := rec.resume(ctx, sender)
		if err == nil && reply != "" {
			return resumedPrefix + reply, "resumed"
		}
		if err != nil {
			logger.Warn("turn_journal.resume_failed", slog.String("to", sender), slog.String("err", err.Error()))
		}
	}
	var entries []agent.LedgerEntry
	if rec.ledger != nil {
		entries = rec.ledger(ctx, sender)
	}
	return interruptedNotice(preview, entries), "notified"
}
