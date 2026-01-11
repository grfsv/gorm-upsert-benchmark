package main

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const iterations = 5 // ベンチマーク実行回数

// BenchmarkType はベンチマークの種類
type BenchmarkType string

const (
	BenchInsert        BenchmarkType = "Create"
	BenchInsertOnConf  BenchmarkType = "Create + OnConflict"
	BenchUpdateUpdates BenchmarkType = "Updates"
	BenchUpdateOnConf  BenchmarkType = "Upsert (OnConflict)"
	BenchUpdateSave    BenchmarkType = "Save (Legacy)"
)

// BenchmarkResult はベンチマーク結果
type BenchmarkResult struct {
	Type     BenchmarkType
	Duration time.Duration
	Count    int
	SQL      string
}

// runBenchmark は共通のベンチマーク実行ロジック
func runBenchmark(db *gorm.DB, benchType BenchmarkType, count int, setup func(), execute func()) BenchmarkResult {
	setup()

	start := time.Now()
	execute()
	duration := time.Since(start)

	return BenchmarkResult{
		Type:     benchType,
		Duration: duration,
		Count:    count,
		SQL:      generateSQL(db, benchType),
	}
}

// generateSQL はDryRunモードでSQLを生成する
func generateSQL(db *gorm.DB, benchType BenchmarkType) string {
	user := GenerateUsers(1, 0)[0]
	updatedUser := GenerateUpdatedUsers(1, 0)[0]
	dryRun := db.Session(&gorm.Session{DryRun: true})

	var stmt *gorm.DB
	switch benchType {
	case BenchInsert:
		stmt = dryRun.Create(&user)
	case BenchInsertOnConf:
		stmt = dryRun.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&user)
	case BenchUpdateUpdates:
		stmt = dryRun.Model(&User{}).Where("id = ?", updatedUser.ID).Updates(updatedUser)
	case BenchUpdateOnConf:
		stmt = dryRun.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, UpdateAll: true}).Create(&updatedUser)
	case BenchUpdateSave:
		stmt = dryRun.Save(&updatedUser)
	default:
		return ""
	}
	return stmt.Statement.SQL.String()
}

// runInsertBenchmarkOnce は単一のInsertベンチマークを1回実行する
func runInsertBenchmarkOnce(db *gorm.DB, benchType BenchmarkType, count int) BenchmarkResult {
	users := GenerateUsers(count, 0)

	switch benchType {
	case BenchInsert:
		return runBenchmark(db, BenchInsert, count,
			func() { CleanupTable(db); users = GenerateUsers(count, 0) },
			func() {
				for _, u := range users {
					db.Create(&u)
				}
			},
		)
	case BenchInsertOnConf:
		return runBenchmark(db, BenchInsertOnConf, count,
			func() { CleanupTable(db); users = GenerateUsers(count, 0) },
			func() {
				for _, u := range users {
					db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&u)
				}
			},
		)
	}
	return BenchmarkResult{}
}

// RunInsertBenchmarks は新規追加のベンチマークを5回実行して統計を返す
func RunInsertBenchmarks(db *gorm.DB, count int) []BenchmarkStats {
	benchTypes := []BenchmarkType{BenchInsert, BenchInsertOnConf}
	stats := make([]BenchmarkStats, len(benchTypes))

	for i, benchType := range benchTypes {
		results := make([]BenchmarkResult, iterations)
		for j := 0; j < iterations; j++ {
			results[j] = runInsertBenchmarkOnce(db, benchType, count)
		}
		stats[i] = CalculateStats(results)
	}

	return stats
}

// runUpdateBenchmarkOnce は単一のUpdateベンチマークを1回実行する
func runUpdateBenchmarkOnce(db *gorm.DB, benchType BenchmarkType, count int) BenchmarkResult {
	var updatedUsers []User

	setupWithData := func() {
		CleanupTable(db)
		users := GenerateUsers(count, 0)
		db.Create(&users)
		updatedUsers = GenerateUpdatedUsers(count, 0)
	}

	switch benchType {
	case BenchUpdateUpdates:
		return runBenchmark(db, BenchUpdateUpdates, count, setupWithData,
			func() {
				for _, u := range updatedUsers {
					db.Model(&User{}).Where("id = ?", u.ID).Updates(u)
				}
			},
		)
	case BenchUpdateOnConf:
		return runBenchmark(db, BenchUpdateOnConf, count, setupWithData,
			func() {
				for _, u := range updatedUsers {
					db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, UpdateAll: true}).Create(&u)
				}
			},
		)
	case BenchUpdateSave:
		return runBenchmark(db, BenchUpdateSave, count, setupWithData,
			func() {
				for _, u := range updatedUsers {
					db.Save(&u)
				}
			},
		)
	}
	return BenchmarkResult{}
}

// RunUpdateBenchmarks は更新のベンチマークを5回実行して統計を返す
func RunUpdateBenchmarks(db *gorm.DB, count int) []BenchmarkStats {
	benchTypes := []BenchmarkType{BenchUpdateUpdates, BenchUpdateOnConf, BenchUpdateSave}
	stats := make([]BenchmarkStats, len(benchTypes))

	for i, benchType := range benchTypes {
		results := make([]BenchmarkResult, iterations)
		for j := 0; j < iterations; j++ {
			results[j] = runUpdateBenchmarkOnce(db, benchType, count)
		}
		stats[i] = CalculateStats(results)
	}

	return stats
}
