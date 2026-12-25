# disk-cleaner

Windows 磁盘清理工具，专为 agent 设计。CLI + MCP server，无 GUI，无服务器。

## 功能

- **8 大场景**：系统、微信、QQ、浏览器、应用软件、开发工具、应用商店、Agent
- **额外扫描**：拆卸残留、注册表、虚拟内存、大文件、旧文件
- **动作**：delete / move / copy / dedupe / preserve
- **安全**：数据无价提醒、多次确认、回收站撤销、移动验证、空间检查、管理员检测、审计日志
- **保护**：记忆/技能/插件/设置自动保留

## 安装

1. 下载 `disk-cleaner-v0.1.0-win.tar.gz`
2. 解压到任意文件夹（如 `D:\disk-cleaner`）
3. 对 agent 说："使用 `D:\disk-cleaner` 工具清理磁盘"

## 使用

### CLI

```bash
# 扫描全场景
disk-cleaner scan

# 扫描单场景
disk-cleaner scan --scenario 微信

# 扫描大文件
disk-cleaner scan --files C:\Users --min-size 104857600

# 扫描旧文件
disk-cleaner scan --old-files C:\Users --older-than 365

# 扫描虚拟内存
disk-cleaner scan --virtual-memory

# 扫描拆卸残留
disk-cleaner scan --uninstall-remnants

# 扫描注册表
disk-cleaner scan --registry

# 清理（需确认）
disk-cleaner clean --actions '[{"scenario":"微信","category":"缓存","action":"delete"}]' --confirm yes

# 清理（预演）
disk-cleaner clean --actions '[...]' --dry-run

# 清理（跳过确认）
disk-cleaner clean --actions '[...]' --yes
```

### MCP Server

启动：

```bash
disk-cleaner-mcp
```

通过 stdio JSON-RPC 通信。暴露 5 个 tool：

- `scan` — 扫描
- `clean` — 清理
- `virtual_memory` — 虚拟内存
- `uninstall_remnants` — 拆卸残留
- `registry` — 注册表

## 场景

| 场景 | 说明 |
|---|---|
| 系统 | 临时文件、更新缓存、预读取、转储、日志、回收站 |
| 微信 | 消息(保留)、缓存、图片(去重)、视频(去重)、文件(去重)、表情、日志 |
| QQ | 同微信 |
| 浏览器 | Chrome/Edge/Firefox 缓存、下载(去重) |
| 应用软件 | Office、Photoshop、VS Code、Steam、网易云音乐 |
| 开发工具 | npm、pip、cargo、go、nuget、maven、gradle、yarn、pnpm、JetBrains |
| 应用商店 | Windows Store 缓存 |
| Agent | Claude/Codex/Cursor/Copilot 会话(删)、记忆/技能/插件(保留) |

## 动作

| 动作 | 说明 |
|---|---|
| delete | 删除（走回收站） |
| move | 移动到目标盘（验证哈希） |
| copy | 复制到目标盘 |
| dedupe | 去重（大小+哈希，留一删余） |
| preserve | 保留（不动） |

## 安全

- **数据无价**：扫描输出 advice，清理输出 warning
- **多次确认**：不加 `--confirm yes` 或 `--yes` 拒绝执行
- **回收站**：删除走回收站（Windows）或 trash（Unix）
- **移动验证**：move 后比对哈希
- **空间检查**：move/copy 前检查目标盘
- **管理员检测**：系统级规则需管理员
- **审计日志**：`~/.disk-cleaner/audit.log`

## 构建

```bash
go build -o disk-cleaner.exe .
go build -o disk-cleaner-mcp.exe ./mcp
```

## 许可

MIT