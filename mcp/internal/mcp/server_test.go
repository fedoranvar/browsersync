package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func newTestServer() *Server { return NewServer("0.1.0-test", nil) }

func TestServeStdioLifecycleAndTools(t *testing.T) {
	requests := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/list"}`,
	}
	// Legacy APIs must fail even when called directly instead of advertised discovery.
	for _, name := range []string{"get_cookies", "list_slots", "list_domains", "get_slot_meta", "get_bookmarks", "get_localStorage", "get_history"} {
		requests = append(requests, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"`+name+`","arguments":{"token":"synthetic-canary"}}}`)
	}
	for _, uri := range []string{"cookies", "slots", "domains", "meta", "bookmarks", "localStorage", "history"} {
		requests = append(requests, `{"jsonrpc":"2.0","id":5,"method":"resources/read","params":{"uri":"cloudcookie://`+uri+`"}}`)
	}
	var output bytes.Buffer
	if err := newTestServer().ServeStdio(context.Background(), strings.NewReader(strings.Join(requests, "\n")+"\n"), &output); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != len(requests)-1 {
		t.Fatalf("unexpected response count: %d", len(lines))
	}
	if strings.Contains(output.String(), "synthetic-canary") {
		t.Fatal("request secret was echoed")
	}
	for i, line := range lines {
		var response struct {
			Result json.RawMessage `json:"result"`
			Error  *JSONRPCError   `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &response); err != nil {
			t.Fatal(err)
		}
		switch i {
		case 0:
			var init InitializeResult
			if err := json.Unmarshal(response.Result, &init); err != nil || init.ProtocolVersion != "2025-03-26" {
				t.Fatalf("initialize: %s", line)
			}
		case 1:
			if string(response.Result) != `{"tools":[]}` {
				t.Fatalf("unexpected tool discovery: %s", line)
			}
		case 2:
			if string(response.Result) != `{"resources":[]}` {
				t.Fatalf("unexpected resource discovery: %s", line)
			}
		default:
			if response.Error == nil || response.Error.Code != ErrCodeInvalidParams || response.Result != nil {
				t.Fatalf("unexpected data access: %s", line)
			}
		}
	}
}
