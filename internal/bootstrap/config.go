package bootstrap

import (
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AppEnv  string `yaml:"app_env"`
	AppPort string `yaml:"app_port"`
	RunMode string `yaml:"run_mode"`

	DatabaseURL string `yaml:"database_url"`

	RedisAddr     string `yaml:"redis_addr"`
	RedisPassword string `yaml:"redis_password"`
	RedisDB       int    `yaml:"redis_db"`

	TokenEncryptionKey string `yaml:"token_encryption_key"`

	DouyinClientKey    string `yaml:"douyin_client_key"`
	DouyinClientSecret string `yaml:"douyin_client_secret"`
	DouyinRedirectURI  string `yaml:"douyin_redirect_uri"`
	DouyinUseMock      bool   `yaml:"douyin_use_mock"`

	XHSUseMock bool `yaml:"xhs_use_mock"`

	AutoSendCommentReply       bool `yaml:"auto_send_comment_reply"`
	AutoSendDirectMessageReply bool `yaml:"auto_send_direct_message_reply"`

	DMBotGenerator string `yaml:"dm_bot_generator"`

	LLMBaseURL        string        `yaml:"llm_base_url"`
	LLMAPIKey         string        `yaml:"llm_api_key"`
	LLMModel          string        `yaml:"llm_model"`
	LLMTimeout        time.Duration `yaml:"llm_timeout_seconds"`
	OpenClawEndpoint  string        `yaml:"openclaw_agent_endpoint"`
	OpenClawToken     string        `yaml:"openclaw_agent_token"`
	OpenClawAgentID   string        `yaml:"openclaw_agent_id"`
	OpenClawTimeout   time.Duration `yaml:"openclaw_timeout_seconds"`
	CommentSyncEvery  time.Duration `yaml:"comment_sync_every_seconds"`
	ReplyTaskEvery    time.Duration `yaml:"reply_task_every_seconds"`
	DMWorkerEvery     time.Duration `yaml:"dm_worker_every_seconds"`
	OutboxEvery       time.Duration `yaml:"outbox_every_seconds"`
	TokenRefreshEvery time.Duration `yaml:"token_refresh_every_seconds"`
}

func LoadConfig() (*Config, error) {
	cfg := defaultConfig()

	if path := os.Getenv("CONFIG_FILE"); path != "" {
		if err := loadYAML(path, cfg); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat("configs/config.yaml"); err == nil {
		if err := loadYAML("configs/config.yaml", cfg); err != nil {
			return nil, err
		}
	}

	applyEnv(cfg)
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		AppEnv:                     "dev",
		AppPort:                    "8080",
		RunMode:                    "all",
		DatabaseURL:                "postgres://postgres:postgres@localhost:5432/social_gateway?sslmode=disable",
		RedisAddr:                  "localhost:6379",
		TokenEncryptionKey:         "change-me-32-bytes-key",
		DouyinRedirectURI:          "http://localhost:8080/api/v1/douyin/oauth/callback",
		DouyinUseMock:              true,
		XHSUseMock:                 true,
		AutoSendCommentReply:       false,
		AutoSendDirectMessageReply: true,
		DMBotGenerator:             "llm",
		LLMBaseURL:                 "http://localhost:11434/v1",
		LLMModel:                   "qwen2.5:7b",
		LLMTimeout:                 20 * time.Second,
		OpenClawTimeout:            30 * time.Second,
		CommentSyncEvery:           time.Minute,
		ReplyTaskEvery:             10 * time.Second,
		DMWorkerEvery:              5 * time.Second,
		OutboxEvery:                10 * time.Second,
		TokenRefreshEvery:          5 * time.Minute,
	}
}

func loadYAML(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, cfg)
}

func applyEnv(cfg *Config) {
	cfg.AppEnv = getEnv("APP_ENV", cfg.AppEnv)
	cfg.AppPort = getEnv("APP_PORT", cfg.AppPort)
	cfg.RunMode = getEnv("RUN_MODE", cfg.RunMode)
	cfg.DatabaseURL = getEnv("DATABASE_URL", cfg.DatabaseURL)
	cfg.RedisAddr = getEnv("REDIS_ADDR", cfg.RedisAddr)
	cfg.RedisPassword = getEnv("REDIS_PASSWORD", cfg.RedisPassword)
	cfg.RedisDB = getEnvInt("REDIS_DB", cfg.RedisDB)
	cfg.TokenEncryptionKey = getEnv("TOKEN_ENCRYPTION_KEY", cfg.TokenEncryptionKey)
	cfg.DouyinClientKey = getEnv("DOUYIN_CLIENT_KEY", cfg.DouyinClientKey)
	cfg.DouyinClientSecret = getEnv("DOUYIN_CLIENT_SECRET", cfg.DouyinClientSecret)
	cfg.DouyinRedirectURI = getEnv("DOUYIN_REDIRECT_URI", cfg.DouyinRedirectURI)
	cfg.DouyinUseMock = getEnvBool("DOUYIN_USE_MOCK", cfg.DouyinUseMock)
	cfg.XHSUseMock = getEnvBool("XHS_USE_MOCK", cfg.XHSUseMock)
	cfg.AutoSendCommentReply = getEnvBool("AUTO_SEND_COMMENT_REPLY", cfg.AutoSendCommentReply)
	cfg.AutoSendDirectMessageReply = getEnvBool("AUTO_SEND_DIRECT_MESSAGE_REPLY", cfg.AutoSendDirectMessageReply)
	cfg.DMBotGenerator = getEnv("DM_BOT_GENERATOR", cfg.DMBotGenerator)
	cfg.LLMBaseURL = getEnv("LLM_BASE_URL", cfg.LLMBaseURL)
	cfg.LLMAPIKey = getEnv("LLM_API_KEY", cfg.LLMAPIKey)
	cfg.LLMModel = getEnv("LLM_MODEL", cfg.LLMModel)
	cfg.LLMTimeout = time.Duration(getEnvInt("LLM_TIMEOUT_SECONDS", int(cfg.LLMTimeout.Seconds()))) * time.Second
	cfg.OpenClawEndpoint = getEnv("OPENCLAW_AGENT_ENDPOINT", cfg.OpenClawEndpoint)
	cfg.OpenClawToken = getEnv("OPENCLAW_AGENT_TOKEN", cfg.OpenClawToken)
	cfg.OpenClawAgentID = getEnv("OPENCLAW_AGENT_ID", cfg.OpenClawAgentID)
	cfg.OpenClawTimeout = time.Duration(getEnvInt("OPENCLAW_TIMEOUT_SECONDS", int(cfg.OpenClawTimeout.Seconds()))) * time.Second
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
