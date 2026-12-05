package mcp

import (
	"encoding/json"
	"fmt"

	sqlitestore "github.com/sebastienrousseau/rousseau-agent/internal/state/sqlite"
)

// Tool descriptions. Each says what the tool does, when to use a
// sibling instead, an example value for every argument, the fields of
// its structured result, and how it fails. tool_docs_test.go holds them
// to that.
const (
	searchSessionsDescription = "Full-text search over every session rousseau has recorded, matching session titles and message text, best match first; each session appears once, with its best-matching snippet. " +
		"Use it when you know words that were said; use rousseau_list_sessions to browse by recency instead, and rousseau_read_session to fetch a hit's full transcript by its sessionId. " +
		"query is SQLite FTS5 syntax: plain words must all match (kubernetes pod), double quotes match a phrase (\"pod stuck\"), OR and NOT combine terms (deploy NOT staging), and a trailing * matches a prefix (kube*). " +
		"limit caps the hits, for example 5. " +
		"Returns {hits: [{sessionId, title, snippet, updatedAt (RFC 3339), rank}]}, where rank is the FTS5 bm25 score (lower is more relevant); hits is empty when nothing matches. " +
		"Fails with isError when query is empty or is not valid FTS5 syntax (for example an unbalanced quote), or when the session store cannot be read. Reads the local store only."

	listSessionsDescription = "List recorded sessions, most recently updated first, with their message counts. " +
		"Use it to browse recent work or to find a session id when you do not know words from it; use rousseau_search_sessions when you do, and rousseau_read_session to open one. " +
		"limit caps the rows, for example 10. " +
		"Returns {sessions: [{id, title, messageCount, updatedAt (RFC 3339)}]}; sessions is empty when none are recorded. " +
		"Fails with isError only when the session store cannot be read. Reads the local store only."

	readSessionDescription = "Return one session's full transcript: its metadata and every message in order, with its role and text. " +
		"Use it after rousseau_search_sessions or rousseau_list_sessions has given you a session id; those two return summaries, this one the whole conversation. " +
		"id is that session's id, for example 3f2b8c1e-5d4a-4e7b-9c61-0a1b2c3d4e5f. " +
		"Returns {id, title, createdAt, updatedAt, messageCount, messages: [{index, role, text}]}, with role user, assistant or system and times in RFC 3339; text joins a message's text blocks with newlines and is empty for a message that holds only tool calls, tool results or images. " +
		"Fails with isError when id is empty, when no session has that id, or when the session store cannot be read. Reads the local store only."

	cronListDescription = "List the prompts rousseau runs on a schedule, enabled or not. " +
		"Use it to see what the daemon will run unattended and where each answer goes; it takes no arguments and returns schedules, not past conversations, which rousseau_list_sessions and rousseau_search_sessions cover. " +
		"Returns {jobs: [{id, name, schedule, prompt, deliverTo, enabled, createdAt, lastRunAt}]}: schedule is a standard cron expression such as 0 8 * * * or a descriptor such as @daily, deliverTo is the transport recipient of each answer (empty when the answer is not sent anywhere), times are RFC 3339, and lastRunAt is null before the first run. " +
		"jobs is empty when nothing is scheduled or the deployment has no cron store. " +
		"Fails with isError only when the cron store cannot be read. Reads the local store only."
)

// Input schemas.
var (
	searchSessionsInput = mustSchema(objectSchema(map[string]any{
		"query": map[string]any{
			"type":        "string",
			"minLength":   1,
			"description": "SQLite FTS5 query, for example kubernetes pod, \"pod stuck\", deploy NOT staging or kube*.",
		},
		"limit": limitSchema("Most hits to return, best first, for example 5."),
	}, "query"))

	listSessionsInput = mustSchema(objectSchema(map[string]any{
		"limit": limitSchema("Most sessions to return, newest first, for example 10."),
	}))

	readSessionInput = mustSchema(objectSchema(map[string]any{
		"id": map[string]any{
			"type":        "string",
			"minLength":   1,
			"description": "Session id from rousseau_search_sessions (sessionId) or rousseau_list_sessions (id), for example 3f2b8c1e-5d4a-4e7b-9c61-0a1b2c3d4e5f.",
		},
	}, "id"))

	cronListInput = mustSchema(objectSchema(map[string]any{}))
)

// Output schemas, one per structured result type in tools.go.
var (
	searchSessionsOutput = mustSchema(objectSchema(map[string]any{
		"hits": arraySchema(objectSchema(map[string]any{
			"sessionId": stringSchema("Session id, for rousseau_read_session."),
			"title":     stringSchema("Session title."),
			"snippet":   stringSchema("Best-matching excerpt of the session."),
			"updatedAt": timeSchema("When the session last changed."),
			"rank":      map[string]any{"type": "number", "description": "FTS5 bm25 score; lower is more relevant."},
		}, "sessionId", "title", "snippet", "updatedAt", "rank")),
	}, "hits"))

	listSessionsOutput = mustSchema(objectSchema(map[string]any{
		"sessions": arraySchema(objectSchema(map[string]any{
			"id":           stringSchema("Session id, for rousseau_read_session."),
			"title":        stringSchema("Session title."),
			"messageCount": map[string]any{"type": "integer", "minimum": 0, "description": "Messages in the session."},
			"updatedAt":    stringSchema("When the session last changed, RFC 3339."),
		}, "id", "title", "messageCount", "updatedAt")),
	}, "sessions"))

	readSessionOutput = mustSchema(objectSchema(map[string]any{
		"id":           stringSchema("Session id."),
		"title":        stringSchema("Session title."),
		"createdAt":    timeSchema("When the session started."),
		"updatedAt":    timeSchema("When the session last changed."),
		"messageCount": map[string]any{"type": "integer", "minimum": 0, "description": "Length of messages."},
		"messages": arraySchema(objectSchema(map[string]any{
			"index": map[string]any{"type": "integer", "minimum": 0, "description": "Position in the transcript, from 0."},
			"role":  map[string]any{"type": "string", "enum": []string{"user", "assistant", "system"}, "description": "Who wrote the message."},
			"text":  stringSchema("The message's text blocks joined by newlines; empty when it has none."),
		}, "index", "role", "text")),
	}, "id", "title", "createdAt", "updatedAt", "messageCount", "messages"))

	cronListOutput = mustSchema(objectSchema(map[string]any{
		"jobs": arraySchema(objectSchema(map[string]any{
			"id":        stringSchema("Job id."),
			"name":      stringSchema("Job name."),
			"schedule":  stringSchema("Standard cron expression or descriptor, for example 0 8 * * * or @daily."),
			"prompt":    stringSchema("Prompt the agent runs."),
			"deliverTo": stringSchema("Transport recipient of the answer; empty when it is not sent."),
			"enabled":   map[string]any{"type": "boolean", "description": "Whether the scheduler runs it."},
			"createdAt": timeSchema("When the job was added."),
			"lastRunAt": map[string]any{"type": []string{"string", "null"}, "format": "date-time", "description": "Last run, null before the first."},
		}, "id", "name", "schedule", "prompt", "deliverTo", "enabled", "createdAt", "lastRunAt")),
	}, "jobs"))
)

// objectSchema is a closed JSON Schema object with the given
// properties and required names.
func objectSchema(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func arraySchema(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}

func stringSchema(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func timeSchema(desc string) map[string]any {
	return map[string]any{"type": "string", "format": "date-time", "description": desc + " RFC 3339."}
}

// limitSchema is the JSON Schema of a session tool's limit argument;
// the handlers clamp to the same bounds.
func limitSchema(desc string) map[string]any {
	return map[string]any{
		"type":        "integer",
		"minimum":     1,
		"maximum":     sqlitestore.MaxSearchLimit,
		"description": fmt.Sprintf("%s Default %d, at most %d.", desc, sqlitestore.DefaultSearchLimit, sqlitestore.MaxSearchLimit),
	}
}

// mustSchema converts a JSON-Schema map to json.RawMessage. Panics on
// programmer error; the schemas here are hand-written and safe.
func mustSchema(v map[string]any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) //nolint:forbidigo // schemas are static hand-written maps; failure is a programmer error at package init
	}
	return b
}
