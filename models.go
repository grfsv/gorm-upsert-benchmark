package main

import (
	"fmt"
	"time"
)

// User はベンチマーク用のテストモデル
type User struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"uniqueIndex;size:255"`
	Name      string    `gorm:"size:255"`
	Age       int
	UpdatedAt time.Time
}

// GenerateUsers は指定された数のUserを生成する
func GenerateUsers(count, offset int) []User {
	users := make([]User, count)
	now := time.Now()
	for i := range users {
		id := offset + i + 1
		users[i] = User{
			ID:        uint(id),
			Email:     fmt.Sprintf("user%d@example.com", id),
			Name:      fmt.Sprintf("User%d", id),
			Age:       20 + (i % 50),
			UpdatedAt: now,
		}
	}
	return users
}

// GenerateUpdatedUsers は既存ユーザーの更新版を生成する
func GenerateUpdatedUsers(count, offset int) []User {
	users := make([]User, count)
	now := time.Now()
	for i := range users {
		id := offset + i + 1
		users[i] = User{
			ID:        uint(id),
			Email:     fmt.Sprintf("user%d@example.com", id),
			Name:      fmt.Sprintf("User%d_updated", id),
			Age:       30 + (i % 50),
			UpdatedAt: now,
		}
	}
	return users
}
