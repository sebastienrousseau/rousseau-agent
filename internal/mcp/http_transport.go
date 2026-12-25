package mcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

const maxHTTPBodyBytes = 8 * 1024 * 1024

// HTTPServerOptions configures the MCP Streamable HTTP endpoint (MCP 2026-07-28).
type HTTPServerOptions struct {
	// VerifyToken, when non-nil, enforces OAuth 2.1 Bearer authentication
	// on every request (fail-closed: missing or invalid token returns 401).
	VerifyToken func(ctx context.Context, bearerToken string) error
}

// HTTPHandler returns an http.Handler serving MCP JSON-RPC requests over
// Streamable HTTP (POST application/json). Notifications receive 202 Accepted.
func (s *Server) HTTPHandler(opts HTTPServerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !checkHTTPMethodAndAuth(w, r, opts.VerifyToken) {
			return
		}
		body, ok := readBoundedBody(w, r)
		if !ok {
			return
		}
		var env Envelope
		if err := json.Unmarshal(body, &env); err != nil {
			writeJSONEnvelope(w, http.StatusOK, errorResponse(nil, CodeParseError, "invalid JSON"))
			return
		}
		resp := s.dispatch(r.Context(), env)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSONEnvelope(w, http.StatusOK, resp)
	})
}

func checkHTTPMethodAndAuth(w http.ResponseWriter, r *http.Request, verify func(context.Context, string) error) bool {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if verify == nil {
		return true
	}
	tok, ok := parseBearer(r.Header.Get("Authorization"))
	if !ok || verify(r.Context(), tok) != nil {
		w.Header().Set("WWW-Authenticate", `Bearer realm="mcp"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	return true
}

func readBoundedBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxHTTPBodyBytes+1))
	if err != nil {
		http.Error(w, "read body failed", http.StatusBadRequest)
		return nil, false
	}
	if len(body) > maxHTTPBodyBytes {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return nil, false
	}
	return body, true
}

func parseBearer(header string) (string, bool) {
	if len(header) < 8 || !strings.EqualFold(header[:7], "Bearer ") {
		return "", false
	}
	tok := strings.TrimSpace(header[7:])
	return tok, tok != ""
}

func writeJSONEnvelope(w http.ResponseWriter, status int, env *Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env) //nolint:errcheck // best-effort HTTP response write
}

// HTTPClient speaks MCP 2026-07-28 Streamable HTTP with optional OAuth 2.1
// Bearer authentication.
type HTTPClient struct {
	ServerName    string
	Endpoint      string
	Client        *http.Client
	TokenProvider func(ctx context.Context) (string, error)
	nextID        atomic.Int64
}

// NewHTTPClient constructs an HTTPClient with a sensible default timeout.
func NewHTTPClient(endpoint string, tokenProvider func(ctx context.Context) (string, error)) *HTTPClient {
	return &HTTPClient{
		Endpoint:      endpoint,
		Client:        &http.Client{Timeout: 30 * time.Second},
		TokenProvider: tokenProvider,
	}
}

// Name returns the configured server label for tool-name prefixing.
func (c *HTTPClient) Name() string {
	if c.ServerName != "" {
		return c.ServerName
	}
	return c.Endpoint
}

// Close releases idle HTTP connections held by the client.
func (c *HTTPClient) Close() error {
	if c.Client != nil {
		c.Client.CloseIdleConnections()
	}
	return nil
}

// ListTools discovers tools advertised by the remote HTTP MCP server.
func (c *HTTPClient) ListTools(ctx context.Context) ([]Tool, error) {
	raw, err := c.Call(ctx, MethodToolsList, nil)
	if err != nil {
		return nil, err
	}
	var out ToolsListResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("mcp http: decode tools/list: %w", err)
	}
	return out.Tools, nil
}

// CallTool invokes a single tool on the remote HTTP MCP server.
func (c *HTTPClient) CallTool(ctx context.Context, name string, arguments any) (ToolsCallResult, error) {
	rawArgs, err := marshalToolArgs(arguments)
	if err != nil {
		return ToolsCallResult{}, err
	}
	raw, err := c.Call(ctx, MethodToolsCall, ToolsCallParams{Name: name, Arguments: rawArgs})
	if err != nil {
		return ToolsCallResult{}, err
	}
	var out ToolsCallResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return ToolsCallResult{}, fmt.Errorf("mcp http: decode tools/call: %w", err)
	}
	return out, nil
}

func marshalToolArgs(arguments any) (json.RawMessage, error) {
	if arguments == nil {
		return json.RawMessage(`{}`), nil
	}
	if raw, ok := arguments.(json.RawMessage); ok {
		if len(raw) == 0 {
			return json.RawMessage(`{}`), nil
		}
		return raw, nil
	}
	b, err := json.Marshal(arguments)
	if err != nil {
		return nil, fmt.Errorf("mcp http: marshal arguments: %w", err)
	}
	return b, nil
}

// Call invokes an MCP JSON-RPC method over Streamable HTTP.
func (c *HTTPClient) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	req, err := c.buildRequest(ctx, method, params)
	if err != nil {
		return nil, err
	}
	hc := c.Client
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mcp http: post: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	return decodeHTTPResponse(resp)
}

func (c *HTTPClient) buildRequest(ctx context.Context, method string, params any) (*http.Request, error) {
	rawID, _ := json.Marshal(c.nextID.Add(1)) //nolint:errcheck // int64 always marshals
	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("mcp http: marshal params: %w", err)
		}
		rawParams = b
	}
	payload, err := json.Marshal(Envelope{JSONRPC: jsonRPCVersion, ID: rawID, Method: method, Params: rawParams})
	if err != nil {
		return nil, fmt.Errorf("mcp http: marshal envelope: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("mcp http: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.TokenProvider != nil {
		tok, tErr := c.TokenProvider(ctx)
		if tErr != nil {
			return nil, fmt.Errorf("mcp http: token: %w", tErr)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return req, nil
}

func decodeHTTPResponse(resp *http.Response) (json.RawMessage, error) {
	rb, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("mcp http: read: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mcp http: status %d: %s", resp.StatusCode, strings.TrimSpace(string(rb)))
	}
	var env Envelope
	if err := json.Unmarshal(rb, &env); err != nil {
		return nil, fmt.Errorf("mcp http: decode: %w", err)
	}
	if env.Error != nil {
		return nil, fmt.Errorf("mcp http: rpc %d: %s", env.Error.Code, env.Error.Message)
	}
	return env.Result, nil
}

// PKCEPair holds an OAuth 2.1 S256 PKCE verifier and challenge (RFC 7636).
type PKCEPair struct {
	Verifier  string
	Challenge string
	Method    string
}

// NewPKCE generates a cryptographically random 32-byte PKCE S256 pair.
func NewPKCE() (PKCEPair, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return PKCEPair{}, fmt.Errorf("oauth pkce: rand: %w", err)
	}
	verifier := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return PKCEPair{Verifier: verifier, Challenge: challenge, Method: "S256"}, nil
}

// OAuth21AuthURL builds an OAuth 2.1 authorization URL with mandatory PKCE S256.
func OAuth21AuthURL(authEndpoint, clientID, redirectURI, scope, state string, pkce PKCEPair) (string, error) {
	u, err := url.Parse(authEndpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("oauth21: invalid authorization endpoint")
	}
	if pkce.Challenge == "" {
		return "", errors.New("oauth21: PKCE challenge is required")
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	if scope != "" {
		q.Set("scope", scope)
	}
	if state != "" {
		q.Set("state", state)
	}
	q.Set("code_challenge", pkce.Challenge)
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}
