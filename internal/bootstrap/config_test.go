package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigLoadsDotEnv(t *testing.T) {
	preserveEnv(t,
		"APP_PORT",
		"RUN_MODE",
		"REDIS_DB",
		"AUTO_SEND_COMMENT_REPLY",
		"LLM_MODEL",
		"CONFIG_FILE",
		"ENV_FILE",
	)
	rootDir := t.TempDir()

	err := os.WriteFile(filepath.Join(rootDir, "go.mod"), []byte("module test\n"), 0600)
	if err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	err = os.WriteFile(filepath.Join(rootDir, ".env"), []byte(`
APP_PORT=9090
RUN_MODE=all
REDIS_DB=12
AUTO_SEND_COMMENT_REPLY=true
LLM_MODEL="local model" # comment
`), 0600)
	if err != nil {
		t.Fatalf("write .env: %v", err)
	}

	nestedDir := filepath.Join(rootDir, "cmd", "server")
	if err := os.MkdirAll(nestedDir, 0700); err != nil {
		t.Fatalf("mkdir nested dir: %v", err)
	}
	t.Chdir(nestedDir)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.AppPort != "9090" {
		t.Fatalf("AppPort = %q, want 9090", cfg.AppPort)
	}
	if cfg.RedisDB != 12 {
		t.Fatalf("RedisDB = %d, want 12", cfg.RedisDB)
	}
	if !cfg.AutoSendCommentReply {
		t.Fatalf("AutoSendCommentReply = false, want true")
	}
	if cfg.LLMModel != "local model" {
		t.Fatalf("LLMModel = %q, want local model", cfg.LLMModel)
	}
}

func TestLoadDotEnvDoesNotOverrideExistingEnv(t *testing.T) {
	preserveEnv(t, "APP_PORT")

	if err := os.Setenv("APP_PORT", "7777"); err != nil {
		t.Fatalf("set APP_PORT: %v", err)
	}

	path := filepath.Join(t.TempDir(), ".env")
	err := os.WriteFile(path, []byte("APP_PORT=9090\n"), 0600)
	if err != nil {
		t.Fatalf("write .env: %v", err)
	}

	if err := loadDotEnv(path); err != nil {
		t.Fatalf("loadDotEnv() error = %v", err)
	}

	if got := os.Getenv("APP_PORT"); got != "7777" {
		t.Fatalf("APP_PORT = %q, want 7777", got)
	}
}

func preserveEnv(t *testing.T, keys ...string) {
	t.Helper()

	original := make(map[string]*string, len(keys))
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			copyValue := value
			original[key] = &copyValue
		}
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for _, key := range keys {
			value := original[key]
			if value == nil {
				_ = os.Unsetenv(key)
				continue
			}
			_ = os.Setenv(key, *value)
		}
	})
}
