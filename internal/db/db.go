package db

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create db dir: %w", err)
	}

	slog.Info("initializing database", "path", dbPath)

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("get sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := DB.AutoMigrate(
		&SystemConfig{},
		&Issue{},
		&PrometheusSource{},
		&SessionStore{},
		&K8sCluster{},
	); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	seedDefaults()
	slog.Info("database initialized")
	return nil
}

func seedDefaults() {
	defaults := map[string]struct {
		Value    string
		Category string
		Label    string
	}{
		// LLM Provider
		"llm.provider": {"openai", "llm", "LLM 提供商 (openai/anthropic/ollama/googleai/deepseek/tongyi)"},
		"llm.api_key":  {"sk-MRM1IuuyTRkIdfm1OnDO9HsfUcR65PCG43eFizXYp-8", "llm", "API 密钥"},
		"llm.base_url": {"http://192.168.10.142:38009/v1", "llm", "API 地址"},
		"llm.model":    {"Qwen3.5-397B", "llm", "模型名称"},
		"llm.max_tokens":  {"8192", "llm", "最大 Token"},
		"llm.temperature": {"0.7", "llm", "温度参数"},
		"llm.timeout":     {"120", "llm", "超时时间(秒)"},

		// Provider-specific
		"llm.deepseek_api_key":  {"", "llm", "DeepSeek API Key (不填则复用 api_key)"},
		"llm.deepseek_model":    {"deepseek-chat", "llm", "DeepSeek 模型名"},
		"llm.deepseek_base_url": {"https://api.deepseek.com/v1", "llm", "DeepSeek API 地址"},
		"llm.tongyi_api_key":    {"", "llm", "通义千问 API Key"},
		"llm.tongyi_model":      {"qwen-plus", "llm", "通义千问模型名"},
		"llm.tongyi_base_url":   {"https://dashscope.aliyuncs.com/compatible-mode/v1", "llm", "通义千问 API 地址"},
		"llm.anthropic_model":   {"claude-sonnet-4-20250514", "llm", "Claude 模型名"},
		"llm.ollama_model":      {"llama3", "llm", "Ollama 模型名"},
		"llm.ollama_base_url":   {"http://localhost:11434", "llm", "Ollama 服务地址"},
		"llm.googleai_model":    {"gemini-2.0-flash", "llm", "Google Gemini 模型名"},

		// WeWork
		"wework.bot_id": {"aibM3Cm8V68cm5lsLoXqreLeW51vF77WaG9", "wework", "企业微信机器人 ID"},
		"wework.secret": {"6y4a7ZMyNVcKeFtWDovFzXKuR2VNyWg03VwwAleNVfv", "wework", "企业微信机器人 Secret"},

		// Agent
		"agent.max_iterations": {"10", "agent", "最大迭代次数"},
		"agent.max_tokens":     {"4096", "agent", "Agent 最大 Token"},

		// Server
		"server.port": {"8080", "server", "HTTP 服务端口"},

		// App
		"app.name":    {"WeAgent", "app", "应用名称"},
		"app.version": {"0.1.0", "app", "应用版本"},

		// Notification
		"notification.issue_completed_title":   {"问题已解决", "notification", "问题完成通知标题"},
		"notification.issue_completed_template": {"您好，您反馈的问题「%s」已处理完成，请确认。\n\n问题描述：%s\n处理人：%s", "notification", "问题完成通知模板"},
	}

	for key, d := range defaults {
		var count int64
		DB.Model(&SystemConfig{}).Where("key = ?", key).Count(&count)
		if count == 0 {
			DB.Create(&SystemConfig{
				Key:      key,
				Value:    d.Value,
				Category: d.Category,
				Label:    d.Label,
			})
		}
	}
}

func GetConfig(key string) string {
	var cfg SystemConfig
	if err := DB.Where("key = ?", key).First(&cfg).Error; err != nil {
		return ""
	}
	return cfg.Value
}

func SetConfig(key, value string) error {
	return DB.Where("key = ?", key).Assign(SystemConfig{Value: value}).FirstOrCreate(&SystemConfig{Key: key}).Error
}

func Close() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}
