package scan

// Rule defines a scan target with friendly name and action.
type Rule struct {
	Scenario   string   `json:"scenario"`   // e.g. "微信"
	Category   string   `json:"category"`   // e.g. "图片"
	Path       string   `json:"path"`       // glob path, e.g. "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\image"
	Action     string   `json:"action"`     // "delete_dir", "delete_files", "dedupe", "preserve"
	Extensions []string `json:"extensions"` // for delete_files
	OlderDays  int      `json:"older_days"` // for delete_files
	Admin      bool     `json:"admin"`      // requires admin
}

// Rules is the built-in rule set.
var Rules = []Rule{
	// === 系统清理 ===
	{Scenario: "系统", Category: "用户临时文件", Path: "%TEMP%", Action: "delete_dir"},
	{Scenario: "系统", Category: "系统临时文件", Path: "C:\\Windows\\Temp", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "SYSTEM临时文件", Path: "C:\\Windows\\SystemTemp", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "更新下载缓存", Path: "C:\\Windows\\SoftwareDistribution\\Download", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "预读取缓存", Path: "C:\\Windows\\Prefetch", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "蓝屏转储", Path: "C:\\Windows\\Minidump", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "内存转储", Path: "C:\\Windows\\MEMORY.DMP", Action: "delete_file", Admin: true},
	{Scenario: "系统", Category: "内核报告", Path: "C:\\Windows\\LiveKernelReports", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "系统日志", Path: "C:\\Windows\\Logs", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "组件备份", Path: "C:\\Windows\\WinSxS\\Backup", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "P2P缓存", Path: "C:\\Windows\\DeliveryOptimization\\Cache", Action: "delete_dir", Admin: true},
	{Scenario: "系统", Category: "错误报告", Path: "C:\\ProgramData\\Microsoft\\Windows\\WER", Action: "delete_dir"},
	{Scenario: "系统", Category: "安装包缓存", Path: "C:\\ProgramData\\Package Cache", Action: "delete_dir"},
	{Scenario: "系统", Category: "缩略图图标缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Windows\\Explorer", Action: "delete_dir"},
	{Scenario: "系统", Category: "崩溃转储", Path: "%LOCALAPPDATA%\\CrashDumps", Action: "delete_dir"},
	{Scenario: "系统", Category: "IE缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Windows\\INetCache", Action: "delete_dir"},
	{Scenario: "系统", Category: "最近文件", Path: "%APPDATA%\\Microsoft\\Windows\\Recent", Action: "delete_dir"},
	{Scenario: "系统", Category: "DirectX缓存", Path: "%LOCALAPPDATA%\\D3DSCache", Action: "delete_dir"},
	{Scenario: "系统", Category: "NVIDIA DX缓存", Path: "%LOCALAPPDATA%\\NVIDIA\\DXCache", Action: "delete_dir"},
	{Scenario: "系统", Category: "NVIDIA GL缓存", Path: "%LOCALAPPDATA%\\NVIDIA\\GLCache", Action: "delete_dir"},
	{Scenario: "系统", Category: "回收站", Path: "C:\\$Recycle.Bin", Action: "delete_dir", Admin: true},

	// === 微信 ===
	{Scenario: "微信", Category: "消息", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\msg", Action: "preserve"},
	{Scenario: "微信", Category: "缓存", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\cache", Action: "delete_dir"},
	{Scenario: "微信", Category: "图片", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\image", Action: "dedupe"},
	{Scenario: "微信", Category: "视频", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\video", Action: "dedupe"},
	{Scenario: "微信", Category: "文件", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\file", Action: "dedupe"},
	{Scenario: "微信", Category: "附件", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\attachment", Action: "dedupe"},
	{Scenario: "微信", Category: "表情", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\custom", Action: "delete_dir"},
	{Scenario: "微信", Category: "日志", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\log", Action: "delete_dir"},
	{Scenario: "微信", Category: "小程序", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\openapp", Action: "delete_dir"},
	{Scenario: "微信", Category: "UI缓存", Path: "%APPDATA%\\Tencent\\WeChat\\WeChat Files\\*\\wcui", Action: "delete_dir"},

	// === QQ ===
	{Scenario: "QQ", Category: "消息", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\msg", Action: "preserve"},
	{Scenario: "QQ", Category: "缓存", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\cache", Action: "delete_dir"},
	{Scenario: "QQ", Category: "图片", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\image", Action: "dedupe"},
	{Scenario: "QQ", Category: "视频", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\video", Action: "dedupe"},
	{Scenario: "QQ", Category: "文件", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\file", Action: "dedupe"},
	{Scenario: "QQ", Category: "附件", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\attachment", Action: "dedupe"},
	{Scenario: "QQ", Category: "表情", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\custom", Action: "delete_dir"},
	{Scenario: "QQ", Category: "日志", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\log", Action: "delete_dir"},
	{Scenario: "QQ", Category: "小程序", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\openapp", Action: "delete_dir"},
	{Scenario: "QQ", Category: "UI缓存", Path: "%APPDATA%\\Tencent\\QQ\\QQ Files\\*\\wcui", Action: "delete_dir"},

	// === Agent ===
	// 会话/历史/临时 — 可删
	{Scenario: "Agent", Category: "Claude会话", Path: "%USERPROFILE%\\.claude\\projects", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Claude历史", Path: "%USERPROFILE%\\.claude\\history.jsonl", Action: "delete_file"},
	{Scenario: "Agent", Category: "Claude待办", Path: "%USERPROFILE%\\.claude\\todos", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Claude快照", Path: "%USERPROFILE%\\.claude\\shell-snapshots", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Claude临时", Path: "%TEMP%\\claude", Action: "delete_dir"},
	{Scenario: "Agent", Category: "Codex会话", Path: "%USERPROFILE%\\.codex\\sessions", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Codex历史", Path: "%USERPROFILE%\\.codex\\history.jsonl", Action: "delete_file"},
	{Scenario: "Agent", Category: "Cursor聊天", Path: "%USERPROFILE%\\.cursor\\chats", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Cursor项目", Path: "%USERPROFILE%\\.cursor\\projects", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Cursor日志", Path: "%USERPROFILE%\\.cursor\\logs", Action: "delete_dir"},
	{Scenario: "Agent", Category: "Cursor缓存", Path: "%USERPROFILE%\\.cursor\\cache", Action: "delete_dir"},
	{Scenario: "Agent", Category: "Copilot会话", Path: "%USERPROFILE%\\.copilot\\session-state", Action: "delete_files", OlderDays: 30},
	{Scenario: "Agent", Category: "Copilot历史", Path: "%USERPROFILE%\\.copilot\\history.jsonl", Action: "delete_file"},
	// 记忆/设置/插件/技能 — 保留
	{Scenario: "Agent", Category: "Claude记忆", Path: "%USERPROFILE%\\.claude\\CLAUDE.md", Action: "preserve"},
	{Scenario: "Agent", Category: "Claude设置", Path: "%USERPROFILE%\\.claude\\settings.json", Action: "preserve"},
	{Scenario: "Agent", Category: "Claude插件", Path: "%USERPROFILE%\\.claude\\plugins", Action: "preserve"},
	{Scenario: "Agent", Category: "Claude技能", Path: "%USERPROFILE%\\.claude\\skills", Action: "preserve"},
	{Scenario: "Agent", Category: "Codex记忆", Path: "%USERPROFILE%\\.codex\\AGENTS.md", Action: "preserve"},
	{Scenario: "Agent", Category: "Codex配置", Path: "%USERPROFILE%\\.codex\\config.toml", Action: "preserve"},
	{Scenario: "Agent", Category: "Cursor规则", Path: "%USERPROFILE%\\.cursor\\rules", Action: "preserve"},
	{Scenario: "Agent", Category: "Cursor MCP配置", Path: "%USERPROFILE%\\.cursor\\mcp.json", Action: "preserve"},
	{Scenario: "Agent", Category: "OpenCode数据库", Path: "%USERPROFILE%\\.local\\share\\opencode\\opencode.db", Action: "preserve"},
	{Scenario: "Agent", Category: "OpenCode配置", Path: "%USERPROFILE%\\.config\\opencode", Action: "preserve"},

	// === 浏览器 ===
	{Scenario: "浏览器", Category: "Chrome缓存", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Chrome代码缓存", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\Code Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Chrome GPU缓存", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\GPUCache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Chrome媒体缓存", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\Media Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Chrome SW缓存", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\Service Worker\\CacheStorage", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Chrome下载", Path: "%LOCALAPPDATA%\\Google\\Chrome\\User Data\\Default\\Downloads", Action: "dedupe"},
	{Scenario: "浏览器", Category: "Edge缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Edge代码缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\Code Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Edge GPU缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\GPUCache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Edge媒体缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\Media Cache", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Edge SW缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\Service Worker\\CacheStorage", Action: "delete_dir"},
	{Scenario: "浏览器", Category: "Edge下载", Path: "%LOCALAPPDATA%\\Microsoft\\Edge\\User Data\\Default\\Downloads", Action: "dedupe"},
	{Scenario: "浏览器", Category: "Firefox缓存", Path: "%LOCALAPPDATA%\\Mozilla\\Firefox\\Profiles\\*\\cache2", Action: "delete_dir"},

	// === 开发工具 ===
	{Scenario: "开发工具", Category: "npm缓存", Path: "%APPDATA%\\npm-cache", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "pip缓存", Path: "%LOCALAPPDATA%\\pip\\Cache", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "cargo注册表", Path: "%USERPROFILE%\\.cargo\\registry", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "go构建缓存", Path: "%LOCALAPPDATA%\\go-build", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "nuget包", Path: "%USERPROFILE%\\.nuget\\packages", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "maven仓库", Path: "%USERPROFILE%\\.m2\\repository", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "gradle缓存", Path: "%USERPROFILE%\\.gradle\\caches", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "yarn缓存", Path: "%LOCALAPPDATA%\\Yarn\\Cache", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "pnpm缓存", Path: "%LOCALAPPDATA%\\pnpm-cache", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "JetBrains缓存", Path: "%APPDATA%\\JetBrains\\*\\caches", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "JetBrains索引", Path: "%APPDATA%\\JetBrains\\*\\index", Action: "delete_dir"},
	{Scenario: "开发工具", Category: "JetBrains日志", Path: "%APPDATA%\\JetBrains\\*\\log", Action: "delete_dir"},

	// === 应用软件 ===
	{Scenario: "应用软件", Category: "Office最近文件", Path: "%APPDATA%\\Microsoft\\Office\\Recent", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "Office文件缓存", Path: "%LOCALAPPDATA%\\Microsoft\\Office\\16.0\\OfficeFileCache", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "PS Camera Raw", Path: "%APPDATA%\\Adobe\\Adobe Photoshop *\\Camera Raw", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "PS自动恢复", Path: "%APPDATA%\\Adobe\\Adobe Photoshop *\\AutoRecover", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "VS Code缓存", Path: "%APPDATA%\\Code\\Cache", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "VS Code数据缓存", Path: "%APPDATA%\\Code\\CachedData", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "VS Code扩展缓存", Path: "%APPDATA%\\Code\\CachedExtensionVSIXs", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "Steam应用缓存", Path: "%LOCALAPPDATA%\\Steam\\appcache", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "Steam HTML缓存", Path: "%LOCALAPPDATA%\\Steam\\htmlcache", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "网易云缓存", Path: "%APPDATA%\\CloudMusic\\Cache", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "网易云歌曲", Path: "%APPDATA%\\CloudMusic\\CloudMusic", Action: "dedupe"},
	{Scenario: "应用软件", Category: "钉钉缓存", Path: "%APPDATA%\\DingTalk", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "飞书缓存", Path: "%APPDATA%\\Lark", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "企业微信缓存", Path: "%APPDATA%\\Tencent\\WXWork", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "WPS缓存", Path: "%APPDATA%\\Kingsoft\\Office6", Action: "delete_dir"},
	{Scenario: "应用软件", Category: "QQ音乐缓存", Path: "%APPDATA%\\Tencent\\QQMusic\\Cache", Action: "delete_dir"},

	// === 应用商店 ===
	{Scenario: "应用商店", Category: "商店缓存", Path: "%LOCALAPPDATA%\\Microsoft\\WindowsAppCache", Action: "delete_dir"},
	{Scenario: "应用商店", Category: "商店本地缓存", Path: "%LOCALAPPDATA%\\Packages\\Microsoft.WindowsStore_8wekyb3d8bbwe\\LocalCache", Action: "delete_dir"},
	{Scenario: "应用商店", Category: "商店临时", Path: "%LOCALAPPDATA%\\Packages\\Microsoft.WindowsStore_8wekyb3d8bbwe\\TempState", Action: "delete_dir"},
}

// FilterRules returns rules matching the given scenario (empty = all).
func FilterRules(scenario string) []Rule {
	if scenario == "" {
		return Rules
	}
	var out []Rule
	for _, r := range Rules {
		if r.Scenario == scenario {
			out = append(out, r)
		}
	}
	return out
}