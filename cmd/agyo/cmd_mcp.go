package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tiagovilasboas/antigravity-operator/internal/computer"
	"github.com/tiagovilasboas/antigravity-operator/internal/notebook"
	"github.com/tiagovilasboas/antigravity-operator/internal/platform"
)

func runMCP(info *platform.Info, args []string) {
	only := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if isHelp(arg) {
			printMCPUsage()
			return
		}
		if strings.HasPrefix(arg, "--only=") {
			only = strings.TrimPrefix(arg, "--only=")
		} else if arg == "--only" {
			if i+1 >= len(args) {
				usageError("--only requires a value (notebooklm or computer)")
				return
			}
			i++
			only = args[i]
		} else {
			usageError("unknown flag or argument %q for mcp", arg)
			return
		}
		if only != "notebooklm" && only != "computer" {
			usageError("invalid --only value %q (expected notebooklm or computer)", only)
			return
		}
	}

	if err := serveUnifiedMCP(info, computer.NewEngine(), only, os.Stdin, os.Stdout); err != nil {
		runtimeError(err, "")
	}
}

func printMCPUsage() {
	fmt.Println("Usage: agyo mcp [--only=notebooklm|computer]")
	fmt.Println()
	fmt.Println("Starts the unified stdio MCP server (JSON-RPC 2.0) exposing agyo tools.")
	fmt.Println("Flags:")
	fmt.Println("  --only=notebooklm|computer   Serve only the selected tool group")
	fmt.Println("  -h, --help                   Show this help message")
}

func serveUnifiedMCP(info *platform.Info, engine computer.Engine, only string, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req notebook.JSONRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			writeMCPJSON(out, notebook.JSONRPCResponse{
				JSONRPC: "2.0",
				Error:   &notebook.RPCError{Code: -32700, Message: "Parse error"},
			})
			continue
		}
		handleUnifiedMCPRequest(info, engine, only, out, &req)
	}
	return scanner.Err()
}

func handleUnifiedMCPRequest(info *platform.Info, engine computer.Engine, only string, out io.Writer, req *notebook.JSONRPCRequest) {
	if req.ID == nil {
		return
	}
	switch req.Method {
	case "initialize":
		writeMCPResult(out, req.ID, map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{"tools": map[string]interface{}{}},
			"serverInfo":      map[string]interface{}{"name": "agyo", "version": Version},
		})
	case "ping":
		writeMCPResult(out, req.ID, map[string]interface{}{})
	case "tools/list":
		writeMCPResult(out, req.ID, map[string]interface{}{"tools": unifiedToolDefinitions(only)})
	case "tools/call":
		var params struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			writeMCPResult(out, req.ID, mcpToolError(fmt.Sprintf("Invalid params: %v", err)))
			return
		}
		writeMCPResult(out, req.ID, callUnifiedTool(info, engine, only, params.Name, params.Arguments))
	default:
		writeMCPJSON(out, notebook.JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &notebook.RPCError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)},
		})
	}
}

func unifiedToolDefinitions(only string) []map[string]interface{} {
	var tools []map[string]interface{}
	if only == "" || only == "notebooklm" {
		tools = append(tools, notebook.ToolDefinitions()...)
	}
	if only == "" || only == "computer" {
		tools = append(tools, computer.ToolDefinitions()...)
	}
	return tools
}

func callUnifiedTool(info *platform.Info, engine computer.Engine, only, name string, args map[string]interface{}) interface{} {
	switch {
	case strings.HasPrefix(name, "notebooklm_"):
		if only != "" && only != "notebooklm" {
			return mcpToolError(fmt.Sprintf("Tool %q is disabled (--only=%s)", name, only))
		}
		return notebook.ExecuteTool(info, name, args)
	case strings.HasPrefix(name, "computer_"):
		if only != "" && only != "computer" {
			return mcpToolError(fmt.Sprintf("Tool %q is disabled (--only=%s)", name, only))
		}
		return computer.ExecuteTool(engine, name, args)
	default:
		return mcpToolError(fmt.Sprintf("Unknown tool: %s", name))
	}
}

func mcpToolError(msg string) notebook.ToolCallResult {
	return notebook.ToolCallResult{
		Content: []notebook.ToolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

func writeMCPResult(out io.Writer, id, result interface{}) {
	writeMCPJSON(out, notebook.JSONRPCResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func writeMCPJSON(out io.Writer, resp notebook.JSONRPCResponse) {
	b, _ := json.Marshal(resp)
	_, _ = fmt.Fprintf(out, "%s\n", b)
}
