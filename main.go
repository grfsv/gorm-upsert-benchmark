package main

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
)

func main() {
	PrintHeader()

	// DB選択
	dbType, err := selectDB()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// テスト種類選択
	runInsert, runUpdate, err := selectTestType()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// 実行
	runBenchmarks(dbType, runInsert, runUpdate)
}

func selectDB() ([]DBType, error) {
	items := []string{"SQLite", "PostgreSQL", "MySQL", "すべて"}

	prompt := promptui.Select{
		Label: "データベースを選択",
		Items: items,
	}

	idx, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	switch idx {
	case 0:
		return []DBType{DBTypeSQLite}, nil
	case 1:
		return []DBType{DBTypePostgres}, nil
	case 2:
		return []DBType{DBTypeMySQL}, nil
	default:
		return []DBType{DBTypeSQLite, DBTypePostgres, DBTypeMySQL}, nil
	}
}

func selectTestType() (runInsert, runUpdate bool, err error) {
	items := []string{"Insert（新規追加）", "Update（更新）", "すべて"}

	prompt := promptui.Select{
		Label: "テスト種類を選択",
		Items: items,
	}

	idx, _, err := prompt.Run()
	if err != nil {
		return false, false, err
	}

	switch idx {
	case 0:
		return true, false, nil
	case 1:
		return false, true, nil
	default:
		return true, true, nil
	}
}

func runBenchmarks(dbTypes []DBType, runInsert, runUpdate bool) {
	config := DefaultConfig()
	const recordCount = 1000

	// DB接続確認
	fmt.Println()
	fmt.Println("データベース接続状態:")
	connectedDBs := make(map[DBType]bool)
	for _, dbType := range dbTypes {
		db, err := ConnectDB(dbType, config)
		if err != nil {
			PrintDBConnectionStatus(dbType, false, err)
			connectedDBs[dbType] = false
		} else {
			PrintDBConnectionStatus(dbType, true, nil)
			connectedDBs[dbType] = true
			sqlDB, _ := db.DB()
			sqlDB.Close()
		}
	}
	fmt.Println()

	// 各DBでベンチマーク実行
	for _, dbType := range dbTypes {
		if !connectedDBs[dbType] {
			fmt.Printf("Skipping %s (接続できません)\n", GetDBTypeName(dbType))
			continue
		}

		db, err := ConnectDB(dbType, config)
		if err != nil {
			fmt.Printf("Error: %s への接続に失敗: %v\n", GetDBTypeName(dbType), err)
			continue
		}

		if err := SetupTable(db); err != nil {
			fmt.Printf("Error: テーブルセットアップに失敗: %v\n", err)
			continue
		}

		// ウォームアップ実行
		WarmupDB(db, recordCount)

		fmt.Printf("Running: %s (%d件 x 5回)...\n", GetDBTypeName(dbType), recordCount)

		var insertStats, updateStats []BenchmarkStats

		if runInsert {
			insertStats = RunInsertBenchmarks(db, recordCount)
		}

		if runUpdate {
			updateStats = RunUpdateBenchmarks(db, recordCount)
		}

		PrintResults(dbType, recordCount, insertStats, updateStats, runInsert, runUpdate)

		sqlDB, _ := db.DB()
		sqlDB.Close()
	}

	fmt.Println()
	fmt.Println("ベンチマーク完了")
}
