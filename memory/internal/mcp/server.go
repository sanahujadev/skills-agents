// Package mcp implements a minimal, dependency-free JSON-RPC 2.0 server over stdio
// for the architectural memory. It carries an immutable, validated role and exposes
// the tools lifecycle (initialize -> tools/list -> tools/call).
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

const (
	maxFrameBytes          = 4 << 20 // 4 MB per JSON-RPC line
	defaultProtocolVersion = "2024-11-05"
	protocolVersion2025    = "2025-03-26"
)

// ToolDef describes a callable tool.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ContentItem is one piece of a tool result.
type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolResult is the MCP tool-call result envelope.
type ToolResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// ToolHandler executes a tool call.
type ToolHandler func(ctx context.Context, args map[string]any) (ToolResult, error)

type registeredTool struct {
	def     ToolDef
	handler ToolHandler
}

// Server is a JSON-RPC 2.0 stdio server with a fixed, server-side role.
type Server struct {
	name        string
	version     string
	role        domain.Role
	tools       map[string]registeredTool
	initialized bool
	out         io.Writer
	errOut      io.Writer
}

// NewServer validates the immutable role and creates the server.
func NewServer(name, version string, role domain.Role) (*Server, error) {
	switch role {
	case domain.RoleArchitect, domain.RoleReviewer, domain.RoleHuman:
	default:
		return nil, fmt.Errorf("%w: %q", domain.ErrForbiddenRole, role)
	}
	return &Server{
		name:    name,
		version: version,
		role:    role,
		tools:   make(map[string]registeredTool),
	}, nil
}

// RegisterTool registers a tool by name. Empty names or nil handlers are ignored.
func (s *Server) RegisterTool(def ToolDef, h ToolHandler) {
	if def.Name == "" || h == nil {
		return
	}
	s.tools[def.Name] = registeredTool{def: def, handler: h}
}

// Serve runs the stdio loop until EOF. Responses are one JSON line each on out;
// diagnostics (never protocol data) go to errOut.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer, errOut io.Writer) error {
	s.out = out
	s.errOut = errOut
	reader := bufio.NewReaderSize(in, 64*1024)
	for {
		line, tooLong, err := readFrame(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			if s.errOut != nil {
				fmt.Fprintf(s.errOut, "mcp: read error: %v\n", err)
			}
			return err
		}
		if tooLong {
			s.writeError(json.RawMessage("null"), -32600, "Invalid Request: frame exceeds limit")
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		s.handleLine(ctx, trimmed)
	}
}

// readFrame reads one newline-delimited frame with a hard 4 MB bound. Oversized
// frames are drained and reported (tooLong) without blocking or panicking.
func readFrame(r *bufio.Reader) (string, bool, error) {
	var buf []byte
	for {
		chunk, err := r.ReadSlice('\n')
		if len(buf)+len(chunk) > maxFrameBytes {
			if err == nil || errors.Is(err, io.EOF) {
				return "", true, nil
			}
			if !errors.Is(err, bufio.ErrBufferFull) {
				return "", true, err
			}
			for {
				_, derr := r.ReadSlice('\n')
				if derr == nil {
					break
				}
				if errors.Is(derr, bufio.ErrBufferFull) {
					continue
				}
				if errors.Is(derr, io.EOF) {
					break
				}
				return "", true, derr
			}
			return "", true, nil
		}
		buf = append(buf, chunk...)
		if err == nil {
			return string(buf), false, nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if errors.Is(err, io.EOF) {
			if len(buf) == 0 {
				return "", false, io.EOF
			}
			return string(buf), false, nil
		}
		return "", false, err
	}
}

type rpcError struct {
	code    int
	message string
}

func (s *Server) handleLine(ctx context.Context, line string) {
	// M2: a batch starts with '[' after optional whitespace.
	if strings.HasPrefix(line, "[") {
		s.writeError(json.RawMessage("null"), -32600, "Invalid Request: batch not supported")
		return
	}

	var req map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &req); err != nil {
		s.writeError(json.RawMessage("null"), -32700, "Parse error")
		return
	}

	id, hasID := req["id"]
	respondID := json.RawMessage("null")
	if hasID {
		respondID = id
	}

	var version string
	if err := json.Unmarshal(req["jsonrpc"], &version); err != nil || version != "2.0" {
		if hasID {
			s.writeError(respondID, -32600, `Invalid Request: jsonrpc must be "2.0"`)
		}
		return
	}

	var method string
	if err := json.Unmarshal(req["method"], &method); err != nil || method == "" {
		if hasID {
			s.writeError(respondID, -32600, "Invalid Request: method required")
		}
		return
	}

	var params map[string]json.RawMessage
	if raw, ok := req["params"]; ok {
		_ = json.Unmarshal(raw, &params)
	}

	switch method {
	case "initialize":
		result := s.initialize(params)
		if hasID {
			s.writeResult(respondID, result)
		}
	case "notifications/initialized":
		// acknowledged silently
	case "ping":
		if hasID {
			s.writeResult(respondID, struct{}{})
		}
	case "tools/list":
		if !s.initialized {
			if hasID {
				s.writeError(respondID, -32002, "Server not initialized")
			}
			return
		}
		if hasID {
			s.writeResult(respondID, map[string]any{"tools": s.toolList()})
		}
	case "tools/call":
		if !s.initialized {
			if hasID {
				s.writeError(respondID, -32002, "Server not initialized")
			}
			return
		}
		// M2: a tools/call notification must not invoke the handler (no side effects).
		if !hasID {
			return
		}
		result, rpcErr := s.callTool(ctx, params)
		if rpcErr != nil {
			if hasID {
				s.writeError(respondID, rpcErr.code, rpcErr.message)
			}
			return
		}
		if hasID {
			s.writeResult(respondID, result)
		}
	default:
		if hasID {
			s.writeError(respondID, -32601, "Method not found")
		}
	}
}

func (s *Server) initialize(params map[string]json.RawMessage) map[string]any {
	version := defaultProtocolVersion
	if raw, ok := params["protocolVersion"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err == nil {
			switch v {
			case defaultProtocolVersion, protocolVersion2025:
				version = v
			default:
				version = defaultProtocolVersion
			}
		}
	}
	// M1: a repeated initialize re-negotiates and stays idempotent.
	s.initialized = true
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": s.name, "version": s.version},
	}
}

func (s *Server) toolList() []ToolDef {
	names := make([]string, 0, len(s.tools))
	for name := range s.tools {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]ToolDef, 0, len(names))
	for _, name := range names {
		out = append(out, s.tools[name].def)
	}
	return out
}

func (s *Server) callTool(ctx context.Context, params map[string]json.RawMessage) (ToolResult, *rpcError) {
	var name string
	if raw, ok := params["name"]; ok {
		_ = json.Unmarshal(raw, &name)
	}
	if name == "" {
		return ToolResult{}, &rpcError{code: -32602, message: "Invalid params: name required"}
	}
	reg, ok := s.tools[name]
	if !ok {
		return ToolResult{}, &rpcError{code: -32602, message: "Unknown tool: " + name}
	}

	args := map[string]any{}
	if raw, ok := params["arguments"]; ok {
		if err := json.Unmarshal(raw, &args); err != nil {
			return ToolResult{}, &rpcError{code: -32602, message: "Invalid params: arguments"}
		}
	}
	// I1: the role is immutable server-side; never let the caller inject one.
	if _, injected := args["role"]; injected {
		return ToolResult{
			IsError: true,
			Content: []ContentItem{{Type: "text", Text: "role is immutable server-side; remove the role argument"}},
		}, nil
	}

	result, err := reg.handler(ctx, args)
	if err != nil {
		return ToolResult{}, &rpcError{code: -32603, message: "Internal error"}
	}
	return result, nil
}

func (s *Server) writeResult(id json.RawMessage, result any) {
	s.writeJSON(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func (s *Server) writeError(id json.RawMessage, code int, message string) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	s.writeJSON(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}})
}

func (s *Server) writeJSON(v any) {
	if s.out == nil {
		return
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	if err := enc.Encode(v); err != nil {
		return
	}
	_, _ = s.out.Write(buf.Bytes())
}
