package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"api-gateway/internal/config"
)

var DB *sql.DB

// Init 初始化数据库连接
func Init() error {
	dbPath := config.Cfg.DBPath
	
	// 确保数据目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}

	// 测试连接
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	// 运行迁移
	if err := runMigrations(); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	fmt.Println("✓ 数据库初始化成功")
	return nil
}

// Close 关闭数据库连接
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// runMigrations 运行数据库迁移
func runMigrations() error {
	migrationSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username VARCHAR(50) NOT NULL UNIQUE,
		password VARCHAR(255) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		role INTEGER NOT NULL DEFAULT 0,
		quota BIGINT NOT NULL DEFAULT 0,
		used_quota BIGINT NOT NULL DEFAULT 0,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		status INTEGER NOT NULL DEFAULT 1
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

	CREATE TABLE IF NOT EXISTS tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		key CHAR(48) NOT NULL UNIQUE,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		name VARCHAR(100),
		remain_quota BIGINT NOT NULL DEFAULT 0,
		used_quota BIGINT NOT NULL DEFAULT 0,
		models TEXT,
		expired_time TIMESTAMP,
		subnet VARCHAR(100),
		unlimited_quota BOOLEAN DEFAULT FALSE,
		status INTEGER DEFAULT 1,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE INDEX IF NOT EXISTS idx_tokens_key ON tokens(key);
	CREATE INDEX IF NOT EXISTS idx_tokens_user_id ON tokens(user_id);

	CREATE TABLE IF NOT EXISTS channels (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type INTEGER NOT NULL,
		name VARCHAR(100) NOT NULL,
		key TEXT NOT NULL,
		base_url VARCHAR(255),
		models TEXT,
		groups TEXT DEFAULT '["default"]',
		used_quota BIGINT DEFAULT 0,
		model_mapping TEXT,
		priority INTEGER DEFAULT 0,
		weight INTEGER DEFAULT 1,
		config TEXT,
		status INTEGER DEFAULT 1,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_channels_type ON channels(type);
	CREATE INDEX IF NOT EXISTS idx_channels_status ON channels(status);

	CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		username VARCHAR(50),
		token_name VARCHAR(100),
		channel_id INTEGER,
		model VARCHAR(100),
		prompt_tokens INTEGER DEFAULT 0,
		completion_tokens INTEGER DEFAULT 0,
		quota INTEGER DEFAULT 0,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		ip VARCHAR(45),
		status INTEGER DEFAULT 1
	);

	CREATE INDEX IF NOT EXISTS idx_logs_user_id ON logs(user_id);
	CREATE INDEX IF NOT EXISTS idx_logs_created_time ON logs(created_time);

	CREATE TABLE IF NOT EXISTS redemptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key CHAR(32) NOT NULL UNIQUE,
		quota BIGINT NOT NULL,
		status INTEGER DEFAULT 1,
		used_time TIMESTAMP,
		used_by INTEGER,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_redemptions_key ON redemptions(key);
	CREATE INDEX IF NOT EXISTS idx_redemptions_status ON redemptions(status);

	CREATE TABLE IF NOT EXISTS options (
		key VARCHAR(100) PRIMARY KEY,
		value TEXT,
		created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS abilities (
		group_name VARCHAR(50) NOT NULL,
		model VARCHAR(100) NOT NULL,
		channel_id INTEGER NOT NULL,
		PRIMARY KEY (group_name, model, channel_id),
		FOREIGN KEY (channel_id) REFERENCES channels(id)
	);
	`

	_, err := DB.Exec(migrationSQL)
	if err != nil {
		return fmt.Errorf("执行迁移 SQL 失败: %w", err)
	}

	// 插入默认配置
	defaultOptions := map[string]string{
		"site_name":        "API Gateway",
		"site_logo":         "",
		" quota_per_unit":    "0.002",
		"default_quota":    "100000",
		"enable_register":   "true",
		"enable_github_oauth": "false",
	}

	for key, value := range defaultOptions {
		_, err := DB.Exec(
			"INSERT OR IGNORE INTO options (key, value) VALUES (?, ?)",
			key, value,
		)
		if err != nil {
			return fmt.Errorf("插入默认配置失败 %s: %w", key, err)
		}
	}

	return nil
}
