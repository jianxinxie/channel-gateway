package bootstrap

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

	if err := loadEnvFile(); err != nil {
		return nil, fmt.Errorf("load env file: %w", err)
	}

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

func loadEnvFile() error {
	path := os.Getenv("ENV_FILE")
	if path != "" {
		return loadDotEnv(path)
	}

	path, ok, err := findDefaultEnvFile()
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	return loadDotEnv(path)
}

func findDefaultEnvFile() (string, bool, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false, err
	}

	for {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			return envPath, true, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", false, err
		}

		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return "", false, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", false, err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false, nil
		}
		dir = parent
	}
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: invalid env line", path, lineNumber)
		}

		key = strings.TrimSpace(key)
		if key == "" || strings.ContainsAny(key, " \t") {
			return fmt.Errorf("%s:%d: invalid env key", path, lineNumber)
		}

		parsedValue, err := parseDotEnvValue(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNumber, err)
		}

		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, parsedValue); err != nil {
				return fmt.Errorf("%s:%d: set %s: %w", path, lineNumber, key, err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func parseDotEnvValue(value string) (string, error) {
	if value == "" {
		return "", nil
	}

	switch value[0] {
	case '"', '\'':
		return parseQuotedDotEnvValue(value, value[0])
	default:
		return stripDotEnvComment(value), nil
	}
}

func parseQuotedDotEnvValue(value string, quote byte) (string, error) {
	var builder strings.Builder
	escaped := false

	for i := 1; i < len(value); i++ {
		char := value[i]
		if quote == '"' && escaped {
			switch char {
			case 'n':
				builder.WriteByte('\n')
			case 'r':
				builder.WriteByte('\r')
			case 't':
				builder.WriteByte('\t')
			default:
				builder.WriteByte(char)
			}
			escaped = false
			continue
		}
		if quote == '"' && char == '\\' {
			escaped = true
			continue
		}
		if char == quote {
			trailing := strings.TrimSpace(value[i+1:])
			if trailing != "" && !strings.HasPrefix(trailing, "#") {
				return "", fmt.Errorf("unexpected characters after quoted value")
			}
			return builder.String(), nil
		}
		builder.WriteByte(char)
	}

	return "", fmt.Errorf("unterminated quoted value")
}

func stripDotEnvComment(value string) string {
	for i := 0; i < len(value); i++ {
		if value[i] == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
			return strings.TrimSpace(value[:i])
		}
	}
	return strings.TrimSpace(value)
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
