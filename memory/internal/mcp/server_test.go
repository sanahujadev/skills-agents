package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	s, err := NewServer("test-server", "0.0.1", domain.RoleReviewer)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return s
}

func serve(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out, errb bytes.Buffer
	if err := s.Serve(context.Background(), in, &out, &errb); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var responses []map[string]any
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("response is not JSON: %q (%v)", line, err)
		}
		responses = append(responses, m)
	}
	return responses
}

func errorCode(t *testing.T, resp map[string]any) int {
	t.Helper()
	e, ok := resp["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected an error response, got %+v", resp)
	}
	code, ok := e["code"].(float64)
	if !ok {
		t.Fatalf("error code missing: %+v", e)
	}
	return int(code)
}

func resultMap(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	r, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected a result response, got %+v", resp)
	}
	return r
}

const initLine = `{"jsonrpc":"2.0","id":100,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`

// GIVEN NewServer
// WHEN the role is empty/engineer/ingestor/unknown vs a user role
// THEN invalid roles are rejected with ErrForbiddenRole
// WHY the transport role must be immutable and validated at construction (C5)
func TestNewServerRejectsInvalidRoles(t *testing.T) {
	for _, role := range []domain.Role{"", "engineer", "ingestor", "admin"} {
		if _, err := NewServer("n", "1", role); !errors.Is(err, domain.ErrForbiddenRole) {
			t.Fatalf("NewServer(%q) err = %v, want ErrForbiddenRole", role, err)
		}
	}
	for _, role := range []domain.Role{domain.RoleArchitect, domain.RoleReviewer, domain.RoleHuman} {
		if _, err := NewServer("n", "1", role); err != nil {
			t.Fatalf("NewServer(%q): %v", role, err)
		}
	}
}

// GIVEN a server that has not been initialized
// WHEN tools/list arrives before initialize
// THEN it returns -32002, while ping works and initialize unlocks tools/list (M3)
// WHY the lifecycle guard must be consistent
func TestLifecycleGuard(t *testing.T) {
	s := newTestServer(t)
	responses := serve(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		initLine,
		`{"jsonrpc":"2.0","id":4,"method":"tools/list"}`,
	)
	if len(responses) != 4 {
		t.Fatalf("responses = %d, want 4", len(responses))
	}
	if code := errorCode(t, responses[0]); code != -32002 {
		t.Fatalf("pre-init tools/list code = %d, want -32002", code)
	}
	if _, ok := responses[1]["result"]; !ok {
		t.Fatalf("ping before initialize must succeed: %+v", responses[1])
	}
	if v := resultMap(t, responses[2])["protocolVersion"]; v != "2024-11-05" {
		t.Fatalf("negotiated version = %v", v)
	}
	if _, ok := resultMap(t, responses[3])["tools"]; !ok {
		t.Fatalf("tools/list after initialize missing tools: %+v", responses[3])
	}
}

// GIVEN initialize with different protocol versions
// WHEN the server negotiates
// THEN supported versions echo back, others fall back to 2024-11-05 (M1)
// WHY clients must get a deterministic negotiated version
func TestInitializeVersionNegotiation(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"2024-11-05", "2024-11-05"},
		{"2025-03-26", "2025-03-26"},
		{"1999-01-01", "2024-11-05"},
	}
	for _, tc := range cases {
		s := newTestServer(t)
		line := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + tc.in + `"}}`
		responses := serve(t, s, line)
		if got := resultMap(t, responses[0])["protocolVersion"]; got != tc.want {
			t.Fatalf("version %q -> %v, want %v", tc.in, got, tc.want)
		}
	}
	// Repeated initialize re-negotiates deterministically.
	s := newTestServer(t)
	responses := serve(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
	)
	if got := resultMap(t, responses[1])["protocolVersion"]; got != "2025-03-26" {
		t.Fatalf("second initialize version = %v, want 2025-03-26", got)
	}
}

// GIVEN tools registered out of order
// WHEN tools/list runs after initialize
// THEN tools are returned sorted by name
// WHY tool discovery must be deterministic
func TestToolsListSorted(t *testing.T) {
	s := newTestServer(t)
	for _, name := range []string{"c", "a", "b"} {
		s.RegisterTool(ToolDef{Name: name, Description: name, InputSchema: map[string]any{}}, func(context.Context, map[string]any) (ToolResult, error) {
			return ToolResult{}, nil
		})
	}
	responses := serve(t, s, initLine, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	tools, ok := resultMap(t, responses[1])["tools"].([]any)
	if !ok || len(tools) != 3 {
		t.Fatalf("tools = %+v", resultMap(t, responses[1]))
	}
	var names []string
	for _, raw := range tools {
		m := raw.(map[string]any)
		names = append(names, m["name"].(string))
	}
	if strings.Join(names, ",") != "a,b,c" {
		t.Fatalf("tool order = %v, want a,b,c", names)
	}
}

// GIVEN a caller that injects a "role" argument
// WHEN tools/call runs
// THEN it returns isError=true without invoking the handler (I1)
// WHY the role is fixed server-side and cannot be escalated per call
func TestToolsCallRoleInjection(t *testing.T) {
	s := newTestServer(t)
	called := false
	s.RegisterTool(ToolDef{Name: "t"}, func(context.Context, map[string]any) (ToolResult, error) {
		called = true
		return ToolResult{Content: []ContentItem{{Type: "text", Text: "ok"}}}, nil
	})
	responses := serve(t, s, initLine,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"t","arguments":{"role":"human"}}}`)
	result := resultMap(t, responses[1])
	if result["isError"] != true {
		t.Fatalf("role injection result = %+v", result)
	}
	if called {
		t.Fatal("handler must not be invoked when role is injected")
	}
}

// GIVEN unknown tools and failing handlers
// WHEN tools/call runs
// THEN unknown tools are -32602 and internal handler errors are -32603
// WHY protocol errors must be distinct and stable
func TestToolsCallErrors(t *testing.T) {
	s := newTestServer(t)
	s.RegisterTool(ToolDef{Name: "boom"}, func(context.Context, map[string]any) (ToolResult, error) {
		return ToolResult{}, errors.New("handler exploded")
	})
	responses := serve(t, s, initLine,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"missing"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"boom"}}`,
	)
	if code := errorCode(t, responses[1]); code != -32602 {
		t.Fatalf("unknown tool code = %d, want -32602", code)
	}
	if code := errorCode(t, responses[2]); code != -32603 {
		t.Fatalf("handler error code = %d, want -32603", code)
	}
}

// GIVEN a tools/call notification (no id)
// WHEN the server processes it
// THEN it emits no response (notifications are silent)
// WHY JSON-RPC notifications must not produce output
func TestToolsCallNotificationNoResponse(t *testing.T) {
	s := newTestServer(t)
	called := false
	s.RegisterTool(ToolDef{Name: "t"}, func(context.Context, map[string]any) (ToolResult, error) {
		called = true
		return ToolResult{Content: []ContentItem{{Type: "text", Text: "ok"}}}, nil
	})
	responses := serve(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"t"}}`,
	)
	if len(responses) != 1 {
		t.Fatalf("responses = %d, want only the initialize response", len(responses))
	}
	if called {
		t.Fatal("tools/call notification must not invoke the handler (M2)")
	}
}

// GIVEN malformed/batch/unknown/notification JSON-RPC inputs
// WHEN they are processed
// THEN the exact error codes and id preservation hold (M1/M2)
// WHY the framing layer must not crash or mislabel requests
func TestJSONEdgeCases(t *testing.T) {
	s := newTestServer(t)
	responses := serve(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"ping"}`,            // numeric id
		`{"jsonrpc":"2.0","id":"req-2","method":"ping"}`,      // string id
		`{"jsonrpc":"2.0","method":"ping"}`,                   // notification, no response
		`{"jsonrpc":"2.0","id":3,`,                             // parse error
		`[{"jsonrpc":"2.0","id":4,"method":"ping"}]`,           // batch
		`  [{"jsonrpc":"2.0","id":5,"method":"ping"}]`,         // batch with spaces
		`{"jsonrpc":"2.0","id":6,"method":"nope"}`,             // method not found
	)
	if len(responses) != 6 {
		t.Fatalf("responses = %d, want 6", len(responses))
	}
	if id, _ := responses[0]["id"].(float64); id != 1 {
		t.Fatalf("numeric id lost: %+v", responses[0])
	}
	if id, _ := responses[1]["id"].(string); id != "req-2" {
		t.Fatalf("string id lost: %+v", responses[1])
	}
	if code := errorCode(t, responses[2]); code != -32700 {
		t.Fatalf("parse error code = %d, want -32700", code)
	}
	if code := errorCode(t, responses[3]); code != -32600 {
		t.Fatalf("batch code = %d, want -32600", code)
	}
	if code := errorCode(t, responses[4]); code != -32600 {
		t.Fatalf("leading-space batch code = %d, want -32600", code)
	}
	if code := errorCode(t, responses[5]); code != -32601 {
		t.Fatalf("unknown method code = %d, want -32601", code)
	}
}

// GIVEN a frame larger than 4 MB followed by a valid request
// WHEN Serve reads it
// THEN it answers -32600 for the oversized frame and keeps serving
// WHY oversized input must not block or panic the server
func TestFrameLimit(t *testing.T) {
	s := newTestServer(t)
	oversized := strings.Repeat("a", maxFrameBytes+1)
	responses := serve(t, s, oversized, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if len(responses) != 2 {
		t.Fatalf("responses = %d, want 2", len(responses))
	}
	if code := errorCode(t, responses[0]); code != -32600 {
		t.Fatalf("oversized frame code = %d, want -32600", code)
	}
	if _, ok := responses[1]["result"]; !ok {
		t.Fatalf("server did not continue after oversized frame: %+v", responses[1])
	}
}

// GIVEN a successful initialize
// WHEN the response is inspected
// THEN capabilities.tools and serverInfo are present
// WHY clients depend on the handshake shape
func TestInitializeResponseShape(t *testing.T) {
	s := newTestServer(t)
	responses := serve(t, s, initLine)
	result := resultMap(t, responses[0])
	caps, ok := result["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("capabilities missing: %+v", result)
	}
	if _, ok := caps["tools"]; !ok {
		t.Fatalf("capabilities.tools missing: %+v", caps)
	}
	info, ok := result["serverInfo"].(map[string]any)
	if !ok || info["name"] != "test-server" || info["version"] != "0.0.1" {
		t.Fatalf("serverInfo = %+v", result["serverInfo"])
	}
}
