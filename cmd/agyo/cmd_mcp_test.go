package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/tiagovilasboas/antigravity-operator/internal/computer"
	"github.com/tiagovilasboas/antigravity-operator/internal/notebook"
	"github.com/tiagovilasboas/antigravity-operator/internal/platform"
)

type mockComputerEngine struct{ inspectCalled bool }

func (m *mockComputerEngine) Inspect(ctx context.Context) (*computer.Snapshot, error) {
	m.inspectCalled = true
	return &computer.Snapshot{
		App: "TestApp", WindowTitle: "Main",
		Elements: []*computer.Element{{Ref: "ref_1", Role: "AXButton", Title: "OK"}},
	}, nil
}
func (m *mockComputerEngine) Execute(ctx context.Context, action computer.Action) error { return nil }
func (m *mockComputerEngine) ExecuteBatch(ctx context.Context, actions []computer.Action) error {
	return nil
}
func (m *mockComputerEngine) Capture(ctx context.Context, opts computer.ShotOptions) ([]byte, string, error) {
	return []byte("img"), "/tmp/test.jpg", nil
}

func runUnifiedMCPLines(t *testing.T, engine computer.Engine, only, input string) []string {
	t.Helper()
	var out bytes.Buffer
	if err := serveUnifiedMCP(&platform.Info{BrowserProfile: t.TempDir()}, engine, only, strings.NewReader(input), &out); err != nil {
		t.Fatalf("serveUnifiedMCP error: %v", err)
	}
	trimmed := strings.TrimSpace(out.String())
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func TestUnifiedMCP_InitializePingErrors(t *testing.T) {
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{invalid json`,
		`{"jsonrpc":"2.0","id":3,"method":"does/not/exist"}`,
	}, "\n") + "\n"

	lines := runUnifiedMCPLines(t, &mockComputerEngine{}, "", input)
	if len(lines) != 4 {
		t.Fatalf("expected 4 responses (notification skipped), got %d: %v", len(lines), lines)
	}

	var initResp struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			ServerInfo      struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"serverInfo"`
		} `json:"result"`
		Error *notebook.RPCError `json:"error"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &initResp); err != nil || initResp.Error != nil ||
		initResp.Result.ProtocolVersion != "2024-11-05" || initResp.Result.ServerInfo.Name != "agyo" || initResp.Result.ServerInfo.Version != Version {
		t.Fatalf("unexpected initialize response: %s (%v)", lines[0], err)
	}

	var pingResp, parseResp, methodResp notebook.JSONRPCResponse
	if err := json.Unmarshal([]byte(lines[1]), &pingResp); err != nil || pingResp.Error != nil {
		t.Fatalf("unexpected ping response: %s (%v)", lines[1], err)
	}
	if err := json.Unmarshal([]byte(lines[2]), &parseResp); err != nil || parseResp.Error == nil || parseResp.Error.Code != -32700 {
		t.Fatalf("expected -32700 parse error, got: %s", lines[2])
	}
	if err := json.Unmarshal([]byte(lines[3]), &methodResp); err != nil || methodResp.Error == nil || methodResp.Error.Code != -32601 {
		t.Fatalf("expected -32601 method not found, got: %s", lines[3])
	}
}

func TestUnifiedMCP_ToolsListAndFilter(t *testing.T) {
	req := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n"
	listNames := func(only string) []string {
		lines := runUnifiedMCPLines(t, &mockComputerEngine{}, only, req)
		if len(lines) != 1 {
			t.Fatalf("only=%q: expected 1 line, got %d", only, len(lines))
		}
		var resp struct {
			Result struct {
				Tools []struct {
					Name string `json:"name"`
				} `json:"tools"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(lines[0]), &resp); err != nil {
			t.Fatalf("unmarshal tools/list: %v", err)
		}
		names := make([]string, len(resp.Result.Tools))
		for i, tl := range resp.Result.Tools {
			names[i] = tl.Name
		}
		return names
	}

	all := listNames("")
	if len(all) != 9 {
		t.Fatalf("expected 9 tools (5 notebooklm + 4 computer), got %d: %v", len(all), all)
	}
	for _, n := range all {
		if strings.HasPrefix(n, "google_") {
			t.Fatalf("unexpected google_* tool exposed: %s", n)
		}
	}
	for _, tc := range []struct {
		only, prefix string
		want         int
	}{
		{"notebooklm", "notebooklm_", 5},
		{"computer", "computer_", 4},
	} {
		got := listNames(tc.only)
		if len(got) != tc.want {
			t.Fatalf("only=%s: expected %d tools, got %d: %v", tc.only, tc.want, len(got), got)
		}
		for _, n := range got {
			if !strings.HasPrefix(n, tc.prefix) {
				t.Fatalf("only=%s: unexpected tool %s", tc.only, n)
			}
		}
	}
}

func TestUnifiedMCP_ToolsCallRouting(t *testing.T) {
	mock := &mockComputerEngine{}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"notebooklm_status","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"computer_inspect","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"no_such_tool","arguments":{}}}`,
	}, "\n") + "\n"

	lines := runUnifiedMCPLines(t, mock, "", input)
	if len(lines) != 3 || !mock.inspectCalled {
		t.Fatalf("expected 3 responses and inspectCalled=true (got %d, %v)", len(lines), mock.inspectCalled)
	}

	parseCall := func(line string) notebook.ToolCallResult {
		var r struct {
			Result notebook.ToolCallResult `json:"result"`
		}
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("unmarshal tool call: %v", err)
		}
		return r.Result
	}

	if res := parseCall(lines[0]); res.IsError || len(res.Content) == 0 {
		t.Fatalf("unexpected notebooklm_status result: %+v", res)
	}
	if res := parseCall(lines[1]); res.IsError || !strings.Contains(res.Content[0].Text, "TestApp") {
		t.Fatalf("unexpected computer_inspect result: %+v", res)
	}
	if res := parseCall(lines[2]); !res.IsError {
		t.Fatalf("expected isError=true for unknown tool, got %+v", res)
	}

	filtered := runUnifiedMCPLines(t, &mockComputerEngine{}, "notebooklm",
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"computer_inspect","arguments":{}}}`+"\n")
	if len(filtered) != 1 || !parseCall(filtered[0]).IsError {
		t.Fatalf("expected isError=true when tool is disabled by --only, got %v", filtered)
	}
}
