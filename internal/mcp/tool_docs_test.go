package mcp

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
	"github.com/sebastienrousseau/rousseau-agent/internal/state"
	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// schema is the JSON Schema subset the rousseau tools declare.
type schema struct {
	Type                 any                `json:"type"`
	Properties           map[string]*schema `json:"properties"`
	Required             []string           `json:"required"`
	AdditionalProperties *bool              `json:"additionalProperties"`
	Items                *schema            `json:"items"`
	Enum                 []string           `json:"enum"`
	Description          string             `json:"description"`
}

// documentedBackend returns one row of every kind, so each structured
// result has every field filled.
func documentedBackend() *fakeBackend {
	sess := model.NewSession("welcome")
	sess.Append(model.NewUserText("hi"))
	sess.Append(model.NewAssistantText("hello"))
	now := time.Now().UTC()
	return &fakeBackend{
		searchHits: []sqlitestore.SearchHit{{SessionID: sess.ID, Title: "t", Snippet: "s", UpdatedAt: now, Rank: -1}},
		summaries:  []state.Summary{{ID: sess.ID, Title: "t", MessageCount: 2, UpdatedAt: now.Format(time.RFC3339)}},
		session:    sess,
		cronJobs: []sqlitestore.CronJob{
			{ID: "j1", Name: "morning", CronExpr: "0 8 * * *", Prompt: "p", Enabled: true, CreatedAt: now},
			{ID: "j2", Name: "ran", CronExpr: "@daily", Prompt: "p", CreatedAt: now, LastRunAt: &now},
		},
	}
}

func registeredTools(t *testing.T, be SessionsBackend) []Tool {
	t.Helper()
	s := NewServer("t", "0", silentLogger())
	RegisterRousseauTools(s, be)
	resp := call(t, s, MethodToolsList, json.RawMessage(`1`), nil)
	require.Nil(t, resp.Error)
	var r ToolsListResult
	require.NoError(t, json.Unmarshal(resp.Result, &r))
	return r.Tools
}

func names(text, word string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(text)
}

func decodeSchema(t *testing.T, raw json.RawMessage) *schema {
	t.Helper()
	var s schema
	require.NoError(t, json.Unmarshal(raw, &s))
	return &s
}

// fieldNames lists every property name in s, nested ones included.
func fieldNames(s *schema) []string {
	var out []string
	for name, p := range s.Properties {
		out = append(out, name)
		out = append(out, fieldNames(p)...)
	}
	if s.Items != nil {
		out = append(out, fieldNames(s.Items)...)
	}
	return out
}

// Every tool carries what Glama's quality grade reads: read-only
// annotations, an output schema, a described and exemplified argument
// list, and a description that names its result fields and a sibling.
func TestRousseauTools_Documented(t *testing.T) {
	tools := registeredTools(t, documentedBackend())
	require.Len(t, tools, 4)
	for _, tool := range tools {
		require.NotNil(t, tool.Annotations, tool.Name)
		assert.Equal(t, ToolAnnotations{Title: tool.Annotations.Title, ReadOnlyHint: true, IdempotentHint: true}, *tool.Annotations, tool.Name)
		assert.NotEmpty(t, tool.Annotations.Title, tool.Name)

		require.NotEmpty(t, tool.OutputSchema, tool.Name)
		for _, field := range fieldNames(decodeSchema(t, tool.OutputSchema)) {
			assert.True(t, names(tool.Description, field), "%s: description omits result field %q", tool.Name, field)
		}

		in := decodeSchema(t, tool.InputSchema)
		for arg, p := range in.Properties {
			assert.True(t, names(tool.Description, arg), "%s: description omits argument %q", tool.Name, arg)
			assert.Contains(t, p.Description, "for example", "%s.%s", tool.Name, arg)
		}

		siblings := slices.DeleteFunc(slices.Clone(tools), func(o Tool) bool {
			return o.Name == tool.Name || !names(tool.Description, o.Name)
		})
		assert.NotEmpty(t, siblings, "%s names no sibling tool", tool.Name)
		assert.Contains(t, tool.Description, "Fails with isError", tool.Name)
	}
}

// Each tool's structuredContent conforms to its declared output schema.
func TestRousseauTools_StructuredContentMatchesSchema(t *testing.T) {
	be := documentedBackend()
	args := map[string]string{
		"rousseau_search_sessions": `{"query":"hi"}`,
		"rousseau_list_sessions":   `{}`,
		"rousseau_read_session":    fmt.Sprintf(`{"id":%q}`, be.session.ID),
		"rousseau_cron_list":       `{}`,
	}
	s := NewServer("t", "0", silentLogger())
	RegisterRousseauTools(s, be)
	for _, tool := range registeredTools(t, be) {
		params, err := json.Marshal(ToolsCallParams{Name: tool.Name, Arguments: json.RawMessage(args[tool.Name])})
		require.NoError(t, err)
		resp := call(t, s, MethodToolsCall, json.RawMessage(`2`), params)
		require.Nil(t, resp.Error, tool.Name)
		var r struct {
			Content           []Content `json:"content"`
			StructuredContent any       `json:"structuredContent"`
			IsError           bool      `json:"isError"`
		}
		require.NoError(t, json.Unmarshal(resp.Result, &r), tool.Name)
		require.False(t, r.IsError, tool.Name)
		require.NotEmpty(t, r.Content, tool.Name)
		require.NotNil(t, r.StructuredContent, tool.Name)
		assert.NoError(t, conforms(decodeSchema(t, tool.OutputSchema), r.StructuredContent, tool.Name))
	}
}

// An empty store still answers with the schema's empty arrays, not null.
func TestRousseauTools_EmptyResultsAreArrays(t *testing.T) {
	for _, spec := range []ToolSpec{
		searchSessionsTool(&fakeBackend{}), listSessionsTool(&fakeBackend{}), cronListTool(&fakeBackend{}),
	} {
		args := `{}`
		if spec.Name == "rousseau_search_sessions" {
			args = `{"query":"x"}`
		}
		res, err := spec.Handler(t.Context(), json.RawMessage(args))
		require.NoError(t, err)
		b, err := json.Marshal(res.Structured)
		require.NoError(t, err)
		var v any
		require.NoError(t, json.Unmarshal(b, &v))
		assert.NoError(t, conforms(decodeSchema(t, spec.OutputSchema), v, spec.Name))
		assert.NotContains(t, string(b), "null", spec.Name)
	}
}

// conforms checks v against s for the keywords schema declares.
func conforms(s *schema, v any, path string) error {
	if !typeMatches(s.Type, v) {
		return fmt.Errorf("%s: %T does not match type %v", path, v, s.Type)
	}
	if len(s.Enum) > 0 && !slices.Contains(s.Enum, fmt.Sprint(v)) {
		return fmt.Errorf("%s: %v not in %v", path, v, s.Enum)
	}
	switch x := v.(type) {
	case map[string]any:
		return objectConforms(s, x, path)
	case []any:
		for i, item := range x {
			if err := conforms(s.Items, item, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func objectConforms(s *schema, x map[string]any, path string) error {
	for _, name := range s.Required {
		if _, ok := x[name]; !ok {
			return fmt.Errorf("%s: missing %q", path, name)
		}
	}
	for name, val := range x {
		p, ok := s.Properties[name]
		if !ok {
			return fmt.Errorf("%s: undeclared %q", path, name)
		}
		if err := conforms(p, val, path+"."+name); err != nil {
			return err
		}
	}
	return nil
}

func typeMatches(want, v any) bool {
	types := []string{fmt.Sprint(want)}
	if list, ok := want.([]any); ok {
		types = types[:0]
		for _, t := range list {
			types = append(types, fmt.Sprint(t))
		}
	}
	got := jsonType(v)
	return slices.Contains(types, got) || (got == "integer" && slices.Contains(types, "number"))
}

func jsonType(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		if x == float64(int64(x)) {
			return "integer"
		}
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return strings.ToLower(fmt.Sprintf("%T", v))
}
