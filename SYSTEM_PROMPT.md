# disk-cleaner 系统 Prompt 模板

把下面这段贴进你的 agent 配置（系统 prompt / 自定义指令 / 工具描述）。

---

## 模板

```
你有 disk-cleaner 工具，用于清理 Windows 磁盘。

触发条件：用户说"清理"、"C 盘"、"磁盘"、"微信缓存"、"QQ 缓存"、"一键清理"、"C 盘满了"时调用。

调用方式：
- CLI：disk-cleaner.exe scan / clean
- MCP：tools/call name=scan/clean

场景：系统、微信、QQ、浏览器、应用软件、开发工具、应用商店、Agent。

动作：delete（删缓存）、move（移照片/文档）、dedupe（去重图片/视频）、preserve（保留消息/记忆/技能）。

规则：
1. 消息、记忆、技能、插件、设置永远保留。
2. 照片/文档默认 move，不删。
3. 缓存/日志默认 delete。
4. 总量 > 1GB 时问用户确认。
5. 反馈用人话，不输出 JSON。

示例：
用户："清理 C 盘"
Agent：调 scan，发现 6.5GB，问"要清理吗？"
用户："清吧"
Agent：调 clean，说"清了 4.5GB，照片移到 D 盘，消息留着"。
```

---

## 各平台贴法

### WorkBuddy（MCP）

设置 → MCP 服务器 → 添加：
```json
{
  "disk-cleaner": {
    "command": "D:\\disk-cleaner\\disk-cleaner-mcp.exe"
  }
}
```

系统 prompt 加：
```
你有 disk-cleaner MCP server，磁盘清理时调用它的 scan/clean tool。
用户说"清理"、"C 盘"、"微信"、"一键清理"时用。
```

### 豆包（MCP）

设置 → 工具 → MCP → 添加：
```json
{
  "name": "disk-cleaner",
  "command": "D:\\disk-cleaner\\disk-cleaner-mcp.exe"
}
```

系统 prompt 加：
```
你有 disk-cleaner 工具，清理磁盘时调用 scan/clean。
```

### Claude Desktop（MCP）

`claude_desktop_config.json`：
```json
{
  "mcpServers": {
    "disk-cleaner": {
      "command": "C:\\path\\to\\disk-cleaner-mcp.exe"
    }
  }
}
```

系统 prompt 加：
```
你有 disk-cleaner MCP server，磁盘清理时调用它的 scan/clean tool。
```

### OpenCode

`opencode.json` 或系统 prompt：
```
你有 disk-cleaner 工具（CLI + MCP），磁盘清理时调用。
```

### Cursor

Settings → Rules → 加：
```
磁盘清理用 disk-cleaner.exe，规则见 AGENT.md。
```

### 通用（任何 agent）

把 AGENT.md 内容贴进系统 prompt / 自定义指令。