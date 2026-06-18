-- 用户表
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

-- API Key 表（Token）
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

-- 渠道表（后端代理池）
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

-- 请求日志表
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

-- 兑换码表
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

-- 系统配置表（EAV 模式）
CREATE TABLE IF NOT EXISTS options (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT,
    created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 能力表（模型-渠道映射，自动从 channels 生成）
CREATE TABLE IF NOT EXISTS abilities (
    group_name VARCHAR(50) NOT NULL,
    model VARCHAR(100) NOT NULL,
    channel_id INTEGER NOT NULL,
    PRIMARY KEY (group_name, model, channel_id),
    FOREIGN KEY (channel_id) REFERENCES channels(id)
);
