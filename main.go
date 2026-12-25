package main

import (
	"disk-cleaner/scan"
	"disk-cleaner/clean"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"golang.org/x/sys/windows"
)

func init() {
	// force UTF-8 console output on Windows
	if runtime.GOOS == "windows" {
		windows.SetConsoleOutputCP(65001)
		windows.SetConsoleCP(65001)
	}
}

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "scan":
		runScan(args)
	case "clean":
		runClean(args)
	case "version":
		fmt.Println(version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`disk-cleaner - Windows 磁盘清理工具（agent 用）

用法:
  disk-cleaner scan [选项]              扫描磁盘垃圾
  disk-cleaner clean --actions <json>   执行清理
  disk-cleaner version                  显示版本
  disk-cleaner help                     显示帮助

scan 选项:
  --scenario <名>          只扫某场景（系统/微信/QQ/浏览器/应用软件/开发工具/应用商店/Agent）
  --summary                只输出汇总（场景/类别的总数和大小），不列每个文件
  --files <目录>           扫大文件
  --min-size <字节>        大文件阈值（默认 100MB）
  --old-files <目录>       扫旧文件
  --older-than <天>        旧文件阈值（默认 365）
  --virtual-memory         扫虚拟内存（pagefile/hiberfile/swapfile）
  --uninstall-remnants     扫拆卸残留
  --registry               扫无用注册表

clean 选项:
  --actions <json>         动作列表（必填）
  --dry-run                预演，不真删
  --yes                    跳过确认
  --confirm yes            确认执行

动作格式:
  {"scenario":"微信","category":"缓存","action":"delete"}
  {"scenario":"微信","category":"图片","action":"dedupe"}
  {"scenario":"微信","category":"图片","action":"move","target":"D:\\backup"}
  {"scenario":"微信","category":"消息","action":"preserve"}

动作类型:
  delete    删除（走回收站）
  move      移动到目标盘（验证哈希）
  copy      复制到目标盘
  dedupe    去重（留一删余）
  preserve  保留（不动）

场景:
  系统      临时文件、更新缓存、预读取、转储、日志、回收站
  微信      消息(保留)、缓存、图片(去重)、视频(去重)、文件(去重)、表情、日志
  QQ        同微信
  浏览器    Chrome/Edge/Firefox 缓存、下载(去重)
  应用软件  Office、Photoshop、VS Code、Steam、网易云音乐
  开发工具  npm、pip、cargo、go、nuget、maven、gradle、yarn、pnpm、JetBrains
  应用商店  Windows Store 缓存
  Agent     Claude/Codex/Cursor/Copilot 会话(删)、记忆/技能/插件(保留)

示例:
  disk-cleaner scan --summary
  disk-cleaner scan --scenario 微信
  disk-cleaner clean --actions '[{"scenario":"微信","category":"缓存","action":"delete"}]' --yes
  disk-cleaner clean --actions '[{"scenario":"微信","category":"图片","action":"move","target":"D:\\backup"}]' --yes`)
}

func runScan(args []string) {
	scenario := ""
	filesDir := ""
	minSize := int64(100 * 1024 * 1024) // 100MB default
	oldFilesDir := ""
	olderThan := 365 * 24 * time.Hour // 1 year default
	virtualMemory := false
	uninstallRemnants := false
	registry := false
	summary := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--scenario":
			if i+1 < len(args) {
				scenario = args[i+1]
				i++
			}
		case "--files":
			if i+1 < len(args) {
				filesDir = args[i+1]
				i++
			}
		case "--min-size":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &minSize)
				i++
			}
		case "--old-files":
			if i+1 < len(args) {
				oldFilesDir = args[i+1]
				i++
			}
		case "--older-than":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &olderThan)
				i++
			}
		case "--virtual-memory":
			virtualMemory = true
		case "--uninstall-remnants":
			uninstallRemnants = true
		case "--registry":
			registry = true
		case "--summary":
			summary = true
		}
	}

	if virtualMemory {
		vm, err := scan.ScanVirtualMemory()
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(vm, "", "  ")
		fmt.Println(string(out))
		return
	}

	if uninstallRemnants {
		remnants, err := scan.ScanUninstallRemnants()
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(remnants, "", "  ")
		fmt.Println(string(out))
		return
	}

	if registry {
		entries, err := scan.ScanRegistry()
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(entries, "", "  ")
		fmt.Println(string(out))
		return
	}

	if filesDir != "" {
		fc, err := scan.ScanLargeFiles(filesDir, minSize)
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(fc, "", "  ")
		fmt.Println(string(out))
		return
	}

	if oldFilesDir != "" {
		fc, err := scan.ScanOldFiles(oldFilesDir, time.Duration(olderThan))
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(fc, "", "  ")
		fmt.Println(string(out))
		return
	}

	report, err := scan.Run(scenario)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}

	if summary {
		// output only totals, no file lists
		type sumCategory struct {
			Name      string `json:"name"`
			FileCount int    `json:"file_count"`
			TotalSize int64  `json:"total_size"`
		}
		type sumScenario struct {
			Name       string        `json:"name"`
			Categories []sumCategory `json:"categories"`
			TotalFiles int           `json:"total_files"`
			TotalSize  int64         `json:"total_size"`
		}
		type sumReport struct {
			Version    string        `json:"version"`
			ScannedAt  string        `json:"scanned_at"`
			Scenarios  []sumScenario `json:"scenarios"`
			TotalFiles int           `json:"total_files"`
			TotalSize  int64         `json:"total_size"`
			Advice     string        `json:"advice"`
		}
		sum := sumReport{
			Version:    report.Version,
			ScannedAt:  report.ScannedAt,
			TotalFiles: report.TotalFiles,
			TotalSize:  report.TotalSize,
			Advice:     report.Advice,
		}
		for _, sc := range report.Scenarios {
			ss := sumScenario{Name: sc.Name}
			for _, cat := range sc.Categories {
				ss.Categories = append(ss.Categories, sumCategory{Name: cat.Name, FileCount: cat.FileCount, TotalSize: cat.TotalSize})
				ss.TotalFiles += cat.FileCount
				ss.TotalSize += cat.TotalSize
			}
			sum.Scenarios = append(sum.Scenarios, ss)
		}
		out, _ := json.MarshalIndent(sum, "", "  ")
		fmt.Println(string(out))
		return
	}

	out, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(out))
}

func runClean(args []string) {
	actionsJSON := ""
	dryRun := false
	yes := false
	confirm := ""

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--actions":
			if i+1 < len(args) {
				actionsJSON = args[i+1]
				i++
			}
		case "--dry-run":
			dryRun = true
		case "--yes":
			yes = true
		case "--confirm":
			if i+1 < len(args) {
				confirm = args[i+1]
				i++
			}
		}
	}

	if actionsJSON == "" {
		fmt.Fprintln(os.Stderr, "error: --actions required")
		os.Exit(1)
	}

	var actions []clean.Action
	if err := json.Unmarshal([]byte(actionsJSON), &actions); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing actions: %v\n", err)
		os.Exit(1)
	}

	// multiple confirmation: require --confirm token unless dry-run
	if !dryRun && !yes && confirm == "" {
		fmt.Fprintln(os.Stderr, "⚠️  数据无价，删除前请确认")
		fmt.Fprintln(os.Stderr, "建议：照片/文档用 move 转移到其他磁盘，而非直接删除")
		fmt.Fprintln(os.Stderr, "确认请加 --confirm yes 或 --yes")
		os.Exit(1)
	}

	if confirm != "" && confirm != "yes" {
		fmt.Fprintf(os.Stderr, "error: --confirm must be 'yes', got '%s'\n", confirm)
		os.Exit(1)
	}

	result, err := clean.Run(actions, dryRun, yes)
	if err != nil {
		fmt.Fprintf(os.Stderr, "clean error: %v\n", err)
		os.Exit(1)
	}

	// add warning to output
	if !dryRun {
		result.Warning = "数据无价，已执行清理。如需恢复，请检查回收站或备份。"
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}