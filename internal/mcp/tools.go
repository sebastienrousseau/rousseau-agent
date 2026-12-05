package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// SessionsBackend is the read-only surface tool handlers use to serve
// data. Kept narrow so tests can inject a fake without touching a real
// SQLite database.
type SessionsBackend interface {
	Search(ctx context.Context, query string, opts sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error)
	List(ctx context.Context, limit int) ([]state.Summary, error)
	Load(ctx context.Context, id string) (*model.Session, error)
	CronList(ctx context.Context) ([]sqlitestore.CronJob, error)
}

// SessionsSource is the minimum surface StoreBackend needs from a
// state Store — narrower than state.Store because MCP tools never
// mutate. Both sqlite.Store and postgres.Store satisfy it (both
// via the shared sqlitestore.SearchHit / SearchOptions types).
type SessionsSource interface {
	Search(ctx context.Context, query string, opts sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error)
	List(ctx context.Context, limit int) ([]state.Summary, error)
	Load(ctx context.Context, id string) (*model.Session, error)
}

// CronSource is the minimum surface StoreBackend needs from a
// cron store. Both sqlite.CronStore and postgres.CronStore
// satisfy it — same method signatures, shared CronJob type.
// Nil is allowed and means "no cron backend" (cron_list returns
// an empty list rather than erroring).
type CronSource interface {
	List(ctx context.Context) ([]sqlitestore.CronJob, error)
}

// storeBackend adapts SessionsSource + CronSource to
// SessionsBackend. Kept internal so callers only see the
// interface.
type storeBackend struct {
	sessions SessionsSource
	cron     CronSource
}

// NewStoreBackend builds a SessionsBackend from a sqlite Store +
// CronStore pair. Preserved for backwards compatibility with
// callers still holding concrete sqlite types (tests). New
// callers should prefer NewStoreBackendFromIface which is
// driver-agnostic.
func NewStoreBackend(s *sqlitestore.Store, c *sqlitestore.CronStore) SessionsBackend {
	// The concrete sqlite CronStore may be nil; wrap only when
	// non-nil so the CronList branch reads r.cron == nil cleanly.
	var cs CronSource
	if c != nil {
		cs = c
	}
	return &storeBackend{sessions: s, cron: cs}
}

// NewStoreBackendFromIface builds a SessionsBackend from a
// SessionsSource + CronSource — the driver-agnostic entry point.
// A nil CronSource is allowed and disables cron_list (returns
// an empty list).
func NewStoreBackendFromIface(s SessionsSource, c CronSource) SessionsBackend {
	return &storeBackend{sessions: s, cron: c}
}

// Search satisfies SessionsBackend.
func (b *storeBackend) Search(ctx context.Context, query string, opts sqlitestore.SearchOptions) ([]sqlitestore.SearchHit, error) {
	return b.sessions.Search(ctx, query, opts)
}

// List satisfies SessionsBackend.
func (b *storeBackend) List(ctx context.Context, limit int) ([]state.Summary, error) {
	return b.sessions.List(ctx, limit)
}

// Load satisfies SessionsBackend.
func (b *storeBackend) Load(ctx context.Context, id string) (*model.Session, error) {
	return b.sessions.Load(ctx, id)
}

// CronList satisfies SessionsBackend.
func (b *storeBackend) CronList(ctx context.Context) ([]sqlitestore.CronJob, error) {
	if b.cron == nil {
		return nil, nil
	}
	return b.cron.List(ctx)
}

// RegisterRousseauTools attaches rousseau's built-in read-only tool
// surface to a Server. Callers may register additional tools before
// or after this call.
func RegisterRousseauTools(s *Server, be SessionsBackend) {
	s.MustRegister(searchSessionsTool(be))
	s.MustRegister(listSessionsTool(be))
	s.MustRegister(readSessionTool(be))
	s.MustRegister(cronListTool(be))
}

// readOnlyTool is the annotation every rousseau tool carries: each one
// reads the local session or cron store and changes nothing, so a
// repeated call is safe and nothing outside the store is reached.
func readOnlyTool(title string) *ToolAnnotations {
	return &ToolAnnotations{Title: title, ReadOnlyHint: true, IdempotentHint: true}
}

// -- search_sessions ---------------------------------------------------

// searchHitOut is one rousseau_search_sessions hit.
type searchHitOut struct {
	SessionID string    `json:"sessionId"`
	Title     string    `json:"title"`
	Snippet   string    `json:"snippet"`
	UpdatedAt time.Time `json:"updatedAt"`
	Rank      float64   `json:"rank"`
}

// searchOut is the structured result of rousseau_search_sessions.
type searchOut struct {
	Hits []searchHitOut `json:"hits"`
}

func searchSessionsTool(be SessionsBackend) ToolSpec {
	return ToolSpec{
		Name:         "rousseau_search_sessions",
		Description:  searchSessionsDescription,
		InputSchema:  searchSessionsInput,
		OutputSchema: searchSessionsOutput,
		Annotations:  readOnlyTool("Search sessions"),
		Handler:      searchSessions(be),
	}
}

func searchSessions(be SessionsBackend) Handler {
	return func(ctx context.Context, args json.RawMessage) (Result, error) {
		var in struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return Result{}, fmt.Errorf("parse args: %w", err)
		}
		if strings.TrimSpace(in.Query) == "" {
			return Result{}, errors.New("query is required")
		}
		hits, err := be.Search(ctx, in.Query, sqlitestore.SearchOptions{Limit: sqlitestore.ClampSearchLimit(in.Limit)})
		if err != nil {
			return Result{}, err
		}
		out := searchOut{Hits: make([]searchHitOut, 0, len(hits))}
		var sb strings.Builder
		for _, h := range hits {
			out.Hits = append(out.Hits, searchHitOut(h))
			fmt.Fprintf(&sb, "session %s (rank %.2f)\n    title:   %s\n    snippet: %s\n\n",
				h.SessionID, h.Rank, h.Title, h.Snippet)
		}
		return structured(sb.String(), "(no matches)", out), nil
	}
}

// -- list_sessions -----------------------------------------------------

// sessionSummaryOut is one rousseau_list_sessions row.
type sessionSummaryOut struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	MessageCount int    `json:"messageCount"`
	UpdatedAt    string `json:"updatedAt"`
}

// listOut is the structured result of rousseau_list_sessions.
type listOut struct {
	Sessions []sessionSummaryOut `json:"sessions"`
}

func listSessionsTool(be SessionsBackend) ToolSpec {
	return ToolSpec{
		Name:         "rousseau_list_sessions",
		Description:  listSessionsDescription,
		InputSchema:  listSessionsInput,
		OutputSchema: listSessionsOutput,
		Annotations:  readOnlyTool("List sessions"),
		Handler:      listSessions(be),
	}
}

func listSessions(be SessionsBackend) Handler {
	return func(ctx context.Context, args json.RawMessage) (Result, error) {
		var in struct {
			Limit int `json:"limit"`
		}
		_ = json.Unmarshal(args, &in) //nolint:errcheck // arguments are optional; zero-value default is acceptable
		// Store.List treats limit <= 0 as "every session"; the tool
		// never asks for that.
		rows, err := be.List(ctx, sqlitestore.ClampSearchLimit(in.Limit))
		if err != nil {
			return Result{}, err
		}
		out := listOut{Sessions: make([]sessionSummaryOut, 0, len(rows))}
		var sb strings.Builder
		for _, h := range rows {
			out.Sessions = append(out.Sessions, sessionSummaryOut(h))
			fmt.Fprintf(&sb, "%s  %s  msgs=%d  updated=%s\n", h.ID, h.Title, h.MessageCount, h.UpdatedAt)
		}
		return structured(sb.String(), "(no sessions)", out), nil
	}
}

// -- read_session ------------------------------------------------------

// messageOut is one message of a rousseau_read_session transcript.
type messageOut struct {
	Index int    `json:"index"`
	Role  string `json:"role"`
	Text  string `json:"text"`
}

// sessionOut is the structured result of rousseau_read_session.
type sessionOut struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	CreatedAt    time.Time    `json:"createdAt"`
	UpdatedAt    time.Time    `json:"updatedAt"`
	MessageCount int          `json:"messageCount"`
	Messages     []messageOut `json:"messages"`
}

func readSessionTool(be SessionsBackend) ToolSpec {
	return ToolSpec{
		Name:         "rousseau_read_session",
		Description:  readSessionDescription,
		InputSchema:  readSessionInput,
		OutputSchema: readSessionOutput,
		Annotations:  readOnlyTool("Read a session transcript"),
		Handler:      readSession(be),
	}
}

func readSession(be SessionsBackend) Handler {
	return func(ctx context.Context, args json.RawMessage) (Result, error) {
		var in struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return Result{}, err
		}
		if in.ID == "" {
			return Result{}, errors.New("id is required")
		}
		s, err := be.Load(ctx, in.ID)
		if err != nil {
			return Result{}, err
		}
		out := sessionOut{
			ID: s.ID, Title: s.Title, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
			MessageCount: len(s.Messages), Messages: make([]messageOut, 0, len(s.Messages)),
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "id: %s\ntitle: %s\ncreated: %s\nupdated: %s\nmessages: %d\n\n",
			s.ID, s.Title, s.CreatedAt, s.UpdatedAt, len(s.Messages))
		for i, m := range s.Messages {
			fmt.Fprintf(&sb, "[%d] %s\n", i, m.Role)
			var texts []string
			for _, c := range m.Content {
				if c.Text != "" {
					fmt.Fprintf(&sb, "    %s\n", c.Text)
					texts = append(texts, c.Text)
				}
			}
			out.Messages = append(out.Messages, messageOut{Index: i, Role: string(m.Role), Text: strings.Join(texts, "\n")})
		}
		return Result{Content: TextContent(sb.String()), Structured: out}, nil
	}
}

// -- cron_list ---------------------------------------------------------

// cronJobOut is one rousseau_cron_list job.
type cronJobOut struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Schedule  string     `json:"schedule"`
	Prompt    string     `json:"prompt"`
	DeliverTo string     `json:"deliverTo"`
	Enabled   bool       `json:"enabled"`
	CreatedAt time.Time  `json:"createdAt"`
	LastRunAt *time.Time `json:"lastRunAt"`
}

// cronOut is the structured result of rousseau_cron_list.
type cronOut struct {
	Jobs []cronJobOut `json:"jobs"`
}

func cronListTool(be SessionsBackend) ToolSpec {
	return ToolSpec{
		Name:         "rousseau_cron_list",
		Description:  cronListDescription,
		InputSchema:  cronListInput,
		OutputSchema: cronListOutput,
		Annotations:  readOnlyTool("List scheduled cron jobs"),
		Handler:      cronList(be),
	}
}

func cronList(be SessionsBackend) Handler {
	return func(ctx context.Context, _ json.RawMessage) (Result, error) {
		jobs, err := be.CronList(ctx)
		if err != nil {
			return Result{}, err
		}
		out := cronOut{Jobs: make([]cronJobOut, 0, len(jobs))}
		var sb strings.Builder
		for _, j := range jobs {
			out.Jobs = append(out.Jobs, cronJobOut{
				ID: j.ID, Name: j.Name, Schedule: j.CronExpr, Prompt: j.Prompt, DeliverTo: j.DeliverTo,
				Enabled: j.Enabled, CreatedAt: j.CreatedAt, LastRunAt: j.LastRunAt,
			})
			status := "on"
			if !j.Enabled {
				status = "off"
			}
			fmt.Fprintf(&sb, "%s [%s] %s → %s  prompt=%q  deliver=%s\n",
				j.Name, status, j.CronExpr, j.DeliverTo, j.Prompt, j.DeliverTo)
		}
		return structured(sb.String(), "(no jobs)", out), nil
	}
}

// structured is a Result whose text block is text, trimmed, or empty
// when there is nothing to show, beside the structured value out.
func structured(text, empty string, out any) Result {
	text = strings.TrimSpace(text)
	if text == "" {
		text = empty
	}
	return Result{Content: TextContent(text), Structured: out}
}
