package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBType string

const (
	DBTypeSQLite   DBType = "sqlite"
	DBTypePostgres DBType = "postgres"
	DBTypeMySQL    DBType = "mysql"
)

// DBConfig はデータベース接続設定
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// DefaultConfig はデフォルトの接続設定を返す
func DefaultConfig() DBConfig {
	return DBConfig{
		Host:     "127.0.0.1",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "benchmark",
	}
}

// ConnectDB は指定されたDBタイプに接続する
func ConnectDB(dbType DBType, config DBConfig) (*gorm.DB, error) {
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		PrepareStmt: false,
	}

	var db *gorm.DB
	var err error

	switch dbType {
	case DBTypeSQLite:
		db, err = gorm.Open(sqlite.Open(":memory:"), gormConfig)
	case DBTypePostgres:
		dsn := fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			config.Host, config.Port, config.User, config.Password, config.DBName,
		)
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)
	case DBTypeMySQL:
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			"root", config.Password, config.Host, 3307, config.DBName,
		)
		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", dbType, err)
	}

	return db, nil
}

// SetupTable はテーブルをセットアップする
func SetupTable(db *gorm.DB) error {
	// テーブルを削除して再作成
	if err := db.Migrator().DropTable(&User{}); err != nil {
		log.Printf("Warning: failed to drop table: %v", err)
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		return fmt.Errorf("failed to migrate: %w", err)
	}
	return nil
}

// CleanupTable はテーブルのデータをクリアする
func CleanupTable(db *gorm.DB) error {
	return db.Exec("DELETE FROM users").Error
}

// GetDBTypeName はDBタイプの表示名を返す
func GetDBTypeName(dbType DBType) string {
	switch dbType {
	case DBTypeSQLite:
		return "SQLite (in-memory)"
	case DBTypePostgres:
		return "PostgreSQL"
	case DBTypeMySQL:
		return "MySQL"
	default:
		return string(dbType)
	}
}
