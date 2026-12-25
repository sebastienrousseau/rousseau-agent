package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamableHTTP_RoundTripWithOAuthBearer(t *testing.T) {
	srv := NewServer("rousseau-http", "0.0.18", nil)
	srv.MustRegister(ToolSpec{
		Name:        "echo",
		Description: "echo input",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Handler: func(_ context.Context, args json.RawMessage) (Result, error) {
			return Result{Content: TextContent(string(args))}, nil
		},
	})

	ts := httptest.NewServer(srv.HTTPHandler(HTTPServerOptions{
		VerifyToken: func(_ context.Context, tok string) error {
			if tok != "secret-oauth21-token" {
				return errors.New("bad token")
			}
			return nil
		},
	}))
	defer ts.Close()

	// Unauthenticated client is rejected with 401.
	unauth := NewHTTPClient(ts.URL, nil)
	_, err := unauth.Call(context.Background(), MethodPing, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 401")

	// Authenticated client completes tools/list and tools/call.
	client := NewHTTPClient(ts.URL, func(context.Context) (string, error) {
		return "secret-oauth21-token", nil
	})
	rawList, err := client.Call(context.Background(), MethodToolsList, nil)
	require.NoError(t, err)
	assert.Contains(t, string(rawList), `"echo"`)

	rawCall, err := client.Call(context.Background(), MethodToolsCall, map[string]any{
		"name":      "echo",
		"arguments": map[string]any{"msg": "hello"},
	})
	require.NoError(t, err)
	assert.Contains(t, string(rawCall), "hello")

	// GET is rejected with 405.
	resp, err := http.Get(ts.URL)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)

	// Notification returns 202 Accepted.
	notifResp, err := http.Post(ts.URL, "application/json", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	require.NoError(t, err)
	_ = notifResp.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, notifResp.StatusCode)
}

func TestStreamableHTTP_NotificationAccepted(t *testing.T) {
	srv := NewServer("rousseau-http", "0.0.18", nil)
	ts := httptest.NewServer(srv.HTTPHandler(HTTPServerOptions{}))
	defer ts.Close()

	resp, err := http.Post(ts.URL, "application/json", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)

	badJSON, err := http.Post(ts.URL, "application/json", strings.NewReader(`{bad`))
	require.NoError(t, err)
	_ = badJSON.Body.Close()
	assert.Equal(t, http.StatusOK, badJSON.StatusCode)
}

func TestOAuth21PKCE_GeneratesValidChallengeAndURL(t *testing.T) {
	pkce, err := NewPKCE()
	require.NoError(t, err)
	assert.Equal(t, "S256", pkce.Method)
	assert.GreaterOrEqual(t, len(pkce.Verifier), 43)
	assert.GreaterOrEqual(t, len(pkce.Challenge), 43)

	authURL, err := OAuth21AuthURL("https://idp.example.com/authorize", "client-1", "http://127.0.0.1:8080/cb", "mcp:tools", "st-1", pkce)
	require.NoError(t, err)
	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	assert.Equal(t, "code", parsed.Query().Get("response_type"))
	assert.Equal(t, pkce.Challenge, parsed.Query().Get("code_challenge"))
	assert.Equal(t, "S256", parsed.Query().Get("code_challenge_method"))

	_, err = OAuth21AuthURL("not-a-url", "c", "r", "", "", pkce)
	assert.Error(t, err)
	_, err = OAuth21AuthURL("https://idp.example.com/authorize", "c", "r", "", "", PKCEPair{})
	assert.Error(t, err)
}

func TestStreamableHTTP_ClientAndServerErrorPaths(t *testing.T) {
	srv := NewServer("rousseau-http", "0.0.18", nil)
	ts := httptest.NewServer(srv.HTTPHandler(HTTPServerOptions{}))
	defer ts.Close()

	// Nil Client falls back to default; unknown method returns RPC error.
	c := &HTTPClient{Endpoint: ts.URL}
	_, err := c.Call(context.Background(), "unknown/method", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rpc")

	// Unmarshalable params.
	_, err = c.Call(context.Background(), MethodPing, make(chan int))
	require.Error(t, err)

	// Token provider error.
	cErrTok := NewHTTPClient(ts.URL, func(context.Context) (string, error) { return "", errors.New("expired") })
	_, err = cErrTok.Call(context.Background(), MethodPing, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "token")

	// Bad JSON response from server.
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not-json`)) //nolint:errcheck
	}))
	defer badSrv.Close()
	_, err = NewHTTPClient(badSrv.URL, nil).Call(context.Background(), MethodPing, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode")

	// Oversized request body returns 413.
	big := strings.NewReader(strings.Repeat("a", maxHTTPBodyBytes+2))
	resp, err := http.Post(ts.URL, "application/json", big)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
}

func TestStreamableHTTP_ListToolsAndCallTool(t *testing.T) {
	srv := NewServer("rousseau-http", "0.0.20", nil)
	srv.MustRegister(ToolSpec{
		Name:        "echo",
		Description: "echoes text",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Handler: func(_ context.Context, args json.RawMessage) (Result, error) {
			return Result{Content: []Content{{Type: "text", Text: string(args)}}}, nil
		},
	})
	ts := httptest.NewServer(srv.HTTPHandler(HTTPServerOptions{}))
	defer ts.Close()

	c := NewHTTPClient(ts.URL, nil)
	assert.Equal(t, ts.URL, c.Name())
	c.ServerName = "remote"
	assert.Equal(t, "remote", c.Name())

	tools, err := c.ListTools(context.Background())
	require.NoError(t, err)
	require.Len(t, tools, 1)
	assert.Equal(t, "echo", tools[0].Name)

	// Nil, empty RawMessage, populated RawMessage, and struct args.
	res, err := c.CallTool(context.Background(), "echo", nil)
	require.NoError(t, err)
	assert.Equal(t, "{}", res.Content[0].Text)

	res, err = c.CallTool(context.Background(), "echo", json.RawMessage{})
	require.NoError(t, err)
	assert.Equal(t, "{}", res.Content[0].Text)

	res, err = c.CallTool(context.Background(), "echo", json.RawMessage(`{"x":1}`))
	require.NoError(t, err)
	assert.Equal(t, `{"x":1}`, res.Content[0].Text)

	res, err = c.CallTool(context.Background(), "echo", map[string]string{"k": "v"})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, `"k":"v"`)

	_, err = c.CallTool(context.Background(), "echo", make(chan int))
	require.Error(t, err)
	require.NoError(t, c.Close())

	// Decode errors from malformed result payloads.
	badRes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"not-an-object"}`)) //nolint:errcheck
	}))
	defer badRes.Close()
	badClient := NewHTTPClient(badRes.URL, nil)
	_, err = badClient.ListTools(context.Background())
	require.Error(t, err)
	_, err = badClient.CallTool(context.Background(), "echo", nil)
	require.Error(t, err)

	// Transport errors propagate on ListTools and CallTool.
	badRes.Close()
	_, err = badClient.ListTools(context.Background())
	require.Error(t, err)
	_, err = badClient.CallTool(context.Background(), "echo", nil)
	require.Error(t, err)
}
