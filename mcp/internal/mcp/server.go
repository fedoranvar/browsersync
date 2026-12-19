package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
)

const serverInstructions = "BrowserSync does not expose browser data yet. Scoped history and bookmark access will be added in a later stage."

// Server implements the transport lifecycle without browser credentials or data providers.
type Server struct {
	version string
	logger  *log.Logger
}

func NewServer(version string, logger *log.Logger) *Server {
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	if version == "" {
		version = "0.1.0"
	}
	return &Server{version: version, logger: logger}
}

// ServeStdio reads newline-delimited JSON-RPC 2.0 messages from r and writes responses to w.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	// Allow up to 16 MiB per JSON-RPC message line.
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			resp := JSONRPCResponse{
				JSONRPC: JSONRPCVersion,
				ID:      json.RawMessage("null"),
				Error:   &JSONRPCError{Code: ErrCodeParseError, Message: "parse error: " + err.Error()},
			}
			if err := enc.Encode(resp); err != nil {
				return err
			}
			continue
		}

		// Notifications have no ID; do not send a response.
		if len(req.ID) == 0 {
			s.handleNotification(req.Method)
			continue
		}

		resp := s.HandleRequest(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}
	return nil
}

func (s *Server) handleNotification(method string) {
	switch method {
	case "notifications/initialized", "notifications/cancelled":
		// Expected MCP client notifications; nothing to reply.
	default:
		s.logger.Printf("ignoring notification %q", method)
	}
}

// HandleRequest processes a single JSON-RPC 2.0 request and returns a response.
func (s *Server) HandleRequest(_ context.Context, req JSONRPCRequest) JSONRPCResponse {
	if req.JSONRPC != JSONRPCVersion {
		return errorResp(req.ID, ErrCodeInvalidRequest, "jsonrpc must be '2.0'")
	}

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "ping":
		return okResp(req.ID, map[string]any{})
	case "tools/list":
		return okResp(req.ID, ListToolsResult{Tools: []ToolDefinition{}})
	case "tools/call":
		return errorResp(req.ID, ErrCodeInvalidParams, "No browser data tools are available")
	case "resources/list":
		return okResp(req.ID, ListResourcesResult{Resources: []ResourceDefinition{}})
	case "resources/read":
		return errorResp(req.ID, ErrCodeInvalidParams, "No browser data resources are available")
	default:
		return errorResp(req.ID, ErrCodeMethodNotFound, "method not found")
	}
}

func (s *Server) handleInitialize(req JSONRPCRequest) JSONRPCResponse {
	var params InitializeParams
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return errorResp(req.ID, ErrCodeInvalidParams, "invalid initialize params: "+err.Error())
		}
	}

	proto := DefaultProtocolVersion
	if params.ProtocolVersion == LatestProtocolVersion || params.ProtocolVersion == DefaultProtocolVersion {
		proto = params.ProtocolVersion
	}

	return okResp(req.ID, InitializeResult{
		ProtocolVersion: proto,
		Capabilities: ServerCapabilities{
			Tools:     &ToolsCapability{ListChanged: false},
			Resources: &ResourcesCapability{Subscribe: false, ListChanged: false},
		},
		ServerInfo: EntityInfo{
			Name:    "cloudcookie-mcp",
			Version: s.version,
		},
		Instructions: serverInstructions,
	})
}

func okResp(id json.RawMessage, result any) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Result:  result,
	}
}

func errorResp(id json.RawMessage, code int, msg string) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Error: &JSONRPCError{
			Code:    code,
			Message: msg,
		},
	}
}
