package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const dataFile = "rules.json"

var validSeverities = []string{"info", "warning", "critical", "page"}

type AlertRule struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Metric    string  `json:"metric"`
	Threshold float64 `json:"threshold"`
	Duration  string  `json:"duration"`
	Severity  string  `json:"severity"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func isValidSeverity(s string) bool {
	for _, v := range validSeverities {
		if v == s {
			return true
		}
	}
	return false
}

func loadRules() ([]AlertRule, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []AlertRule{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []AlertRule{}, nil
	}
	var rules []AlertRule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

func saveRules(rules []AlertRule) error {
	data, err := json.MarshalIndent(rules, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func generateID() string {
	return fmt.Sprintf("AR-%d", time.Now().UnixNano())
}

func parseFlagValue(args []string, flag string) (string, bool) {
	for i, arg := range args {
		if arg == flag && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

func needsYAMLQuote(s string) bool {
	if s == "" {
		return true
	}
	specialChars := []string{":", "#", "{", "}", "[", "]", ",", "&", "*", "?", "|", "-", "<", ">", "=", "!", "%", "@", "`"}
	for _, c := range specialChars {
		if strings.Contains(s, c) {
			return true
		}
	}
	lower := strings.ToLower(s)
	if lower == "true" || lower == "false" || lower == "null" || lower == "yes" || lower == "no" || lower == "on" || lower == "off" {
		return true
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return true
	}
	return false
}

func yamlQuote(s string) string {
	if needsYAMLQuote(s) {
		escaped := strings.ReplaceAll(s, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		escaped = strings.ReplaceAll(escaped, "\n", "\\n")
		return "\"" + escaped + "\""
	}
	return s
}

func cmdAdd(args []string) {
	name, ok := parseFlagValue(args, "--name")
	if !ok || name == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --name 参数")
		os.Exit(1)
	}
	metric, ok := parseFlagValue(args, "--metric")
	if !ok || metric == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --metric 参数")
		os.Exit(1)
	}
	thresholdStr, ok := parseFlagValue(args, "--threshold")
	if !ok || thresholdStr == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --threshold 参数")
		os.Exit(1)
	}
	threshold, err := strconv.ParseFloat(thresholdStr, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无效的阈值: %s\n", thresholdStr)
		os.Exit(1)
	}
	if threshold < 0 || threshold > 100 {
		fmt.Fprintf(os.Stderr, "错误: 阈值必须在 0 到 100 之间\n")
		os.Exit(1)
	}
	duration, ok := parseFlagValue(args, "--duration")
	if !ok || duration == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --duration 参数")
		os.Exit(1)
	}
	severity, ok := parseFlagValue(args, "--severity")
	if !ok || severity == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --severity 参数")
		os.Exit(1)
	}
	severity = strings.ToLower(severity)
	if !isValidSeverity(severity) {
		fmt.Fprintf(os.Stderr, "错误: 无效的严重程度 '%s'，有效值: %s\n", severity, strings.Join(validSeverities, "/"))
		os.Exit(1)
	}

	rules, err := loadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载规则失败: %v\n", err)
		os.Exit(1)
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	rule := AlertRule{
		ID:        generateID(),
		Name:      name,
		Metric:    metric,
		Threshold: threshold,
		Duration:  duration,
		Severity:  severity,
		CreatedAt: now,
		UpdatedAt: now,
	}

	rules = append(rules, rule)
	if err := saveRules(rules); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 保存规则失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ 告警规则已添加\n")
	fmt.Printf("  ID:        %s\n", rule.ID)
	fmt.Printf("  名称:      %s\n", rule.Name)
	fmt.Printf("  指标:      %s\n", rule.Metric)
	fmt.Printf("  阈值:      %.2f\n", rule.Threshold)
	fmt.Printf("  持续时间:  %s\n", rule.Duration)
	fmt.Printf("  严重程度:  %s\n", rule.Severity)
}

func cmdList(args []string) {
	rules, err := loadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载规则失败: %v\n", err)
		os.Exit(1)
	}

	severity, hasSeverity := parseFlagValue(args, "--severity")
	if hasSeverity {
		severity = strings.ToLower(severity)
		if !isValidSeverity(severity) {
			fmt.Fprintf(os.Stderr, "错误: 无效的严重程度 '%s'，有效值: %s\n", severity, strings.Join(validSeverities, "/"))
			os.Exit(1)
		}
	}

	var filtered []AlertRule
	for _, r := range rules {
		if hasSeverity && r.Severity != severity {
			continue
		}
		filtered = append(filtered, r)
	}

	if len(filtered) == 0 {
		if hasSeverity {
			fmt.Printf("没有严重程度为 '%s' 的告警规则\n", severity)
		} else {
			fmt.Println("没有告警规则")
		}
		return
	}

	severityOrder := map[string]int{"page": 0, "critical": 1, "warning": 2, "info": 3}
	for i := 0; i < len(filtered)-1; i++ {
		for j := i + 1; j < len(filtered); j++ {
			if severityOrder[filtered[i].Severity] > severityOrder[filtered[j].Severity] {
				filtered[i], filtered[j] = filtered[j], filtered[i]
			}
		}
	}

	fmt.Printf("%-22s %-20s %-18s %-10s %-10s %-10s\n", "ID", "名称", "指标", "阈值", "持续时间", "严重程度")
	fmt.Println(strings.Repeat("-", 92))
	for _, r := range filtered {
		fmt.Printf("%-22s %-20s %-18s %-10.2f %-10s %-10s\n",
			r.ID, r.Name, r.Metric, r.Threshold, r.Duration, r.Severity)
	}
	fmt.Printf("\n共 %d 条规则\n", len(filtered))
}

func cmdUpdateThreshold(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "错误: 缺少规则ID")
		fmt.Fprintln(os.Stderr, "用法: go run main.go update-threshold <ID> --threshold <值>")
		os.Exit(1)
	}

	ruleID := args[0]
	thresholdStr, ok := parseFlagValue(args, "--threshold")
	if !ok || thresholdStr == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --threshold 参数")
		os.Exit(1)
	}
	threshold, err := strconv.ParseFloat(thresholdStr, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无效的阈值: %s\n", thresholdStr)
		os.Exit(1)
	}
	if threshold < 0 || threshold > 100 {
		fmt.Fprintf(os.Stderr, "错误: 阈值必须在 0 到 100 之间\n")
		os.Exit(1)
	}

	rules, err := loadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载规则失败: %v\n", err)
		os.Exit(1)
	}

	found := false
	for i := range rules {
		if rules[i].ID == ruleID {
			oldThreshold := rules[i].Threshold
			rules[i].Threshold = threshold
			rules[i].UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
			if err := saveRules(rules); err != nil {
				fmt.Fprintf(os.Stderr, "错误: 保存规则失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("✓ 阈值已更新\n")
			fmt.Printf("  规则:      %s (%s)\n", rules[i].Name, rules[i].ID)
			fmt.Printf("  旧阈值:    %.2f\n", oldThreshold)
			fmt.Printf("  新阈值:    %.2f\n", threshold)
			found = true
			break
		}
	}

	if !found {
		fmt.Fprintf(os.Stderr, "错误: 未找到ID为 '%s' 的规则\n", ruleID)
		os.Exit(1)
	}
}

func cmdExport(args []string) {
	format, ok := parseFlagValue(args, "--format")
	if !ok || format == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少 --format 参数")
		os.Exit(1)
	}

	rules, err := loadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载规则失败: %v\n", err)
		os.Exit(1)
	}

	if len(rules) == 0 {
		fmt.Println("没有告警规则可导出")
		return
	}

	switch strings.ToLower(format) {
	case "yaml":
		fmt.Println("groups:")
		fmt.Println("  - name: alert_rules")
		fmt.Println("    rules:")
		for _, r := range rules {
			fmt.Printf("      - alert: %s\n", yamlQuote(r.Name))
			fmt.Printf("        expr: %s > %.2f\n", yamlQuote(r.Metric), r.Threshold)
			fmt.Printf("        for: %s\n", r.Duration)
			fmt.Printf("        labels:\n")
			fmt.Printf("          severity: %s\n", r.Severity)
			fmt.Printf("        annotations:\n")
			fmt.Printf("          summary: \"%s 触发告警\"\n", r.Name)
			fmt.Printf("          description: \"%s 超过阈值 %.2f 持续 %s\"\n", r.Metric, r.Threshold, r.Duration)
		}
	case "json":
		data, err := json.MarshalIndent(rules, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 导出JSON失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
	default:
		fmt.Fprintf(os.Stderr, "错误: 不支持的格式 '%s'，支持: yaml, json\n", format)
		os.Exit(1)
	}
}

func cmdStats(args []string) {
	rules, err := loadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载规则失败: %v\n", err)
		os.Exit(1)
	}

	counts := make(map[string]int)
	for _, s := range validSeverities {
		counts[s] = 0
	}
	for _, r := range rules {
		counts[r.Severity]++
	}

	total := len(rules)
	fmt.Println("告警规则统计")
	fmt.Println(strings.Repeat("-", 30))
	for _, s := range validSeverities {
		bar := strings.Repeat("█", counts[s])
		fmt.Printf("  %-10s %s %d\n", s, bar, counts[s])
	}
	fmt.Println(strings.Repeat("-", 30))
	fmt.Printf("  总计:      %d\n", total)
}

func printUsage() {
	fmt.Println("Prometheus 告警规则管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <command> [options]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add               添加告警规则")
	fmt.Println("  list              列出告警规则")
	fmt.Println("  update-threshold  更新规则阈值")
	fmt.Println("  export            导出规则")
	fmt.Println("  stats             规则统计")
	fmt.Println()
	fmt.Println("选项:")
	fmt.Println("  add:")
	fmt.Println("    --name <名称>         告警名称")
	fmt.Println("    --metric <指标>       监控指标")
	fmt.Println("    --threshold <阈值>    告警阈值")
	fmt.Println("    --duration <时长>     持续时间 (如 5m, 10m)")
	fmt.Println("    --severity <程度>     严重程度 (info/warning/critical/page)")
	fmt.Println()
	fmt.Println("  list:")
	fmt.Println("    --severity <程度>     按严重程度筛选")
	fmt.Println()
	fmt.Println("  update-threshold:")
	fmt.Println("    <ID>                  规则ID")
	fmt.Println("    --threshold <阈值>    新阈值")
	fmt.Println()
	fmt.Println("  export:")
	fmt.Println("    --format <格式>       导出格式 (yaml/json)")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "add":
		cmdAdd(args)
	case "list":
		cmdList(args)
	case "update-threshold":
		cmdUpdateThreshold(args)
	case "export":
		cmdExport(args)
	case "stats":
		cmdStats(args)
	default:
		fmt.Fprintf(os.Stderr, "错误: 未知命令 '%s'\n\n", command)
		printUsage()
		os.Exit(1)
	}
}
