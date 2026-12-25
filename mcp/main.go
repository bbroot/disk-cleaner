package main

import (
	"bufio"
	"disk-cleaner/clean"
	"disk-cleaner/scan"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// MCP JSON-RPC types
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id,omitempty"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *MCPError     `json:"error,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ToolDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

type ToolsListResult struct {
	Tools []ToolDef `json:"tools"`
}

type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type ToolCallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func main() {
	tools := []ToolDef{
		{
			Name:        "scan",
			Description: "扫描磁盘垃圾。用户说'清理'、'C 盘'、'微信'、'QQ'、'浏览器'、'一键清理'时调用。返回 JSON：各场景/类别的文件数、大小、重复分组。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"scenario": map[string]interface{}{
						"type":        "string",
						"description": "场景名（系统/微信/QQ/浏览器/应用软件/开发工具/应用商店/Agent），空为全部",
					},
				},
			},
		},
		{
			Name:        "clean",
			Description: "执行清理。用户确认后调用。动作：delete（删缓存/日志）、move（移照片/文档到目标盘）、dedupe（去重图片/视频）、preserve（保留消息/记忆/技能）。总量>1GB 先问用户。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"actions": map[string]interface{}{
						"type":        "array",
						"description": "动作列表",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"scenario": map[string]interface{}{"type": "string"},
								"category": map[string]interface{}{"type": "string"},
								"action":   map[string]interface{}{"type": "string", "enum": []string{"delete", "move", "copy", "dedupe", "preserve"}},
								"target":   map[string]interface{}{"type": "string"},
							},
						},
					},
					"dry_run": map[string]interface{}{"type": "boolean"},
					"yes":     map[string]interface{}{"type": "boolean"},
				},
				"required": []string{"actions"},
			},
		},
		{
			Name:        "virtual_memory",
			Description: "扫描虚拟内存文件（pagefile/hiberfile/swapfile）。用户说'虚拟内存'、'页面文件'时调用。",
			InputSchema: map[string]interface{}{"type": "object"},
		},
		{
			Name:        "uninstall_remnants",
			Description: "扫描拆卸残留（卸载后留下的文件夹）。用户说'卸载残留'、'拆卸残留'时调用。",
			InputSchema: map[string]interface{}{"type": "object"},
		},
		{
			Name:        "registry",
			Description: "扫描无用注册表（MRU、最近文件、搜索历史）。用户说'注册表'时调用。",
			InputSchema: map[string]interface{}{"type": "object"},
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var req MCPRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			resp := MCPResponse{JSONRPC: "2.0", Error: &MCPError{Code: -32700, Message: "parse error"}}
			out, _ := json.Marshal(resp)
			fmt.Println(string(out))
			continue
		}

		var resp MCPResponse
		resp.JSONRPC = "2.0"
		resp.ID = req.ID

		switch req.Method {
		case "initialize":
			resp.Result = map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]interface{}{"tools": map[string]interface{}{}},
				"serverInfo":      map[string]interface{}{"name": "disk-cleaner", "version": "0.1.0"},
			}
		case "tools/list":
			resp.Result = ToolsListResult{Tools: tools}
		case "tools/call":
			var params ToolCallParams
			if err := json.Unmarshal(req.Params, &params); err != nil {
				resp.Error = &MCPError{Code: -32602, Message: err.Error()}
				break
			}
			result, err := callTool(params)
			if err != nil {
				resp.Result = ToolCallResult{
					Content: []Content{{Type: "text", Text: err.Error()}},
					IsError: true,
				}
			} else {
				resp.Result = result
			}
		default:
			resp.Error = &MCPError{Code: -32601, Message: "method not found: " + req.Method}
		}

		out, _ := json.Marshal(resp)
		fmt.Println(string(out))
	}
}

func callTool(params ToolCallParams) (ToolCallResult, error) {
	switch params.Name {
	case "scan":
		scenario := ""
		if s, ok := params.Arguments["scenario"].(string); ok {
			scenario = s
		}
		report, err := scan.Run(scenario)
		if err != nil {
			return ToolCallResult{}, err
		}
		out, _ := json.MarshalIndent(report, "", "  ")
		return ToolCallResult{Content: []Content{{Type: "text", Text: string(out)}}}, nil

	case "clean":
		actionsJSON, _ := json.Marshal(params.Arguments["actions"])
		var actions []clean.Action
		if err := json.Unmarshal(actionsJSON, &actions); err != nil {
			return ToolCallResult{}, err
		}
		dryRun := false
		if d, ok := params.Arguments["dry_run"].(bool); ok {
			dryRun = d
		}
		yes := false
		if y, ok := params.Arguments["yes"].(bool); ok {
			yes = y
		}
		result, err := clean.Run(actions, dryRun, yes)
		if err != nil {
			return ToolCallResult{}, err
		}
		out, _ := json.MarshalIndent(result, "", "  ")
		return ToolCallResult{Content: []Content{{Type: "text", Text: string(out)}}}, nil

	case "virtual_memory":
		vm, err := scan.ScanVirtualMemory()
		if err != nil {
			return ToolCallResult{}, err
		}
		out, _ := json.MarshalIndent(vm, "", "  ")
		return ToolCallResult{Content: []Content{{Type: "text", Text: string(out)}}}, nil

	case "uninstall_remnants":
		remnants, err := scan.ScanUninstallRemnants()
		if err != nil {
			return ToolCallResult{}, err
		}
		out, _ := json.MarshalIndent(remnants, "", "  ")
		return ToolCallResult{Content: []Content{{Type: "text", Text: string(out)}}}, nil

	case "registry":
		entries, err := scan.ScanRegistry()
		if err != nil {
			return ToolCallResult{}, err
		}
		out, _ := json.MarshalIndent(entries, "", "  ")
		return ToolCallResult{Content: []Content{{Type: "text", Text: string(out)}}}, nil

	default:
		return ToolCallResult{}, fmt.Errorf("unknown tool: %s", params.Name)
	}
}