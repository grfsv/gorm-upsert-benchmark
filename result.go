package main

import (
	"fmt"
	"strings"
	"time"
)

const lineWidth = 80

// PrintHeader はプログラムのヘッダーを表示する
func PrintHeader() {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║         GORM Upsert パフォーマンス比較ベンチマーク                           ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("比較対象:")
	fmt.Println("  [Insert] Create vs Create+OnConflict")
	fmt.Println("  [Update] Updates vs Upsert(OnConflict) vs Save(Legacy)")
	fmt.Println()
}

// PrintDBConnectionStatus はDB接続状態を表示する
func PrintDBConnectionStatus(dbType DBType, connected bool, err error) {
	if connected {
		fmt.Printf("  %s: ✓ 接続成功\n", GetDBTypeName(dbType))
	} else {
		fmt.Printf("  %s: ✗ 接続失敗: %v\n", GetDBTypeName(dbType), err)
	}
}

// PrintResults はベンチマーク結果を表示する
func PrintResults(dbType DBType, count int, insertStats, updateStats []BenchmarkStats, showInsert, showUpdate bool) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", lineWidth))
	fmt.Printf("  DB: %s | 件数: %d | 実行回数: 5回\n", GetDBTypeName(dbType), count)
	fmt.Println(strings.Repeat("=", lineWidth))

	if showInsert && len(insertStats) > 0 {
		printResultSection("新規追加 (Insert)", insertStats)
	}

	if showUpdate && len(updateStats) > 0 {
		printResultSection("更新 (Update)", updateStats)
	}

	fmt.Println()
}

// printResultSection は結果セクションを表示する
func printResultSection(title string, stats []BenchmarkStats) {
	fmt.Println()
	fmt.Printf("【%s】\n", title)
	fmt.Println(strings.Repeat("-", 95))
	fmt.Printf("%-20s | %10s | %10s | %10s | %10s | %10s\n",
		"操作", "平均", "中央値", "標準偏差", "最小", "最大")
	fmt.Println(strings.Repeat("-", 95))

	for _, s := range stats {
		fmt.Printf("%-20s | %10s | %10s | %10s | %10s | %10s\n",
			s.Type,
			formatDuration(s.Mean),
			formatDuration(s.Median),
			formatDuration(s.StdDev),
			formatDuration(s.Min),
			formatDuration(s.Max),
		)
	}
	fmt.Println(strings.Repeat("-", 95))

	// 1件あたりの統計
	fmt.Println()
	fmt.Println("  1件あたり (平均):")
	for _, s := range stats {
		perRecord := s.Mean / time.Duration(s.Count)
		fmt.Printf("    %-20s: %s\n", s.Type, formatDuration(perRecord))
	}

	// 比較分析
	for i := 0; i < len(stats)-1; i++ {
		printComparison(stats[i], stats[i+1])
	}

	// SQL表示
	fmt.Println()
	fmt.Println("  実行SQL:")
	for _, s := range stats {
		fmt.Printf("    [%s]\n      %s\n", s.Type, s.SQL)
	}
}

// printComparison は2つの結果を比較して表示する
func printComparison(a, b BenchmarkStats) {
	ratio := float64(b.Mean) / float64(a.Mean)
	switch {
	case ratio > 1:
		fmt.Printf("  → %s vs %s: %s が平均 %.2f倍速い\n", a.Type, b.Type, a.Type, ratio)
	case ratio < 1:
		fmt.Printf("  → %s vs %s: %s が平均 %.2f倍速い\n", a.Type, b.Type, b.Type, 1/ratio)
	default:
		fmt.Printf("  → %s vs %s: 同等\n", a.Type, b.Type)
	}
}

// formatDuration は時間を読みやすい形式にフォーマットする
func formatDuration(d time.Duration) string {
	switch {
	case d < time.Microsecond:
		return fmt.Sprintf("%dns", d.Nanoseconds())
	case d < time.Millisecond:
		return fmt.Sprintf("%.2fµs", float64(d.Nanoseconds())/1000)
	case d < time.Second:
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
	default:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
}
