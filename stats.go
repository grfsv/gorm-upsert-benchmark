package main

import (
	"math"
	"sort"
	"time"
)

// BenchmarkStats は複数回実行の統計情報
type BenchmarkStats struct {
	Type       BenchmarkType
	Count      int           // レコード数
	Iterations int           // 実行回数
	SQL        string
	Mean       time.Duration // 平均値
	Median     time.Duration // 中央値
	StdDev     time.Duration // 標準偏差
	Min        time.Duration // 最小値
	Max        time.Duration // 最大値
}

// CalculateStats は複数のBenchmarkResultから統計情報を計算する
func CalculateStats(results []BenchmarkResult) BenchmarkStats {
	if len(results) == 0 {
		return BenchmarkStats{}
	}

	durations := make([]time.Duration, len(results))
	for i, r := range results {
		durations[i] = r.Duration
	}

	// ソート（中央値・最小・最大計算用）
	sorted := make([]time.Duration, len(durations))
	copy(sorted, durations)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	// 平均値
	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	mean := sum / time.Duration(len(durations))

	// 中央値
	var median time.Duration
	n := len(sorted)
	if n%2 == 0 {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	} else {
		median = sorted[n/2]
	}

	// 標準偏差
	var variance float64
	meanFloat := float64(mean)
	for _, d := range durations {
		diff := float64(d) - meanFloat
		variance += diff * diff
	}
	variance /= float64(len(durations))
	stdDev := time.Duration(math.Sqrt(variance))

	return BenchmarkStats{
		Type:       results[0].Type,
		Count:      results[0].Count,
		Iterations: len(results),
		SQL:        results[0].SQL,
		Mean:       mean,
		Median:     median,
		StdDev:     stdDev,
		Min:        sorted[0],
		Max:        sorted[len(sorted)-1],
	}
}
