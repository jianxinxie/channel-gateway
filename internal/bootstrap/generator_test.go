package bootstrap

import (
	"testing"
	"time"

	"channel-gateway/internal/direct_messages"
)

func TestBuildDirectMessageGenerator(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		want any
	}{
		{
			name: "default llm",
			cfg: &Config{
				DMBotGenerator: "llm",
				LLMBaseURL:     "http://localhost:11434/v1",
				LLMModel:       "mock-model",
				LLMTimeout:     time.Second,
			},
			want: &direct_messages.LLMReplyGenerator{},
		},
		{
			name: "fallback",
			cfg: &Config{
				DMBotGenerator: "fallback",
			},
			want: &direct_messages.RuleBasedFallbackGenerator{},
		},
		{
			name: "openclaw",
			cfg: &Config{
				DMBotGenerator:   "openclaw",
				OpenClawEndpoint: "http://localhost:8088/api/agent/direct-message",
				OpenClawTimeout:  time.Second,
				OpenClawAgentID:  "agent_test",
				OpenClawToken:    "token",
			},
			want: &direct_messages.OpenClawAgentReplyGenerator{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildDirectMessageGenerator(tt.cfg)
			switch tt.want.(type) {
			case *direct_messages.LLMReplyGenerator:
				if _, ok := got.(*direct_messages.LLMReplyGenerator); !ok {
					t.Fatalf("generator = %T, want LLMReplyGenerator", got)
				}
			case *direct_messages.RuleBasedFallbackGenerator:
				if _, ok := got.(*direct_messages.RuleBasedFallbackGenerator); !ok {
					t.Fatalf("generator = %T, want RuleBasedFallbackGenerator", got)
				}
			case *direct_messages.OpenClawAgentReplyGenerator:
				if _, ok := got.(*direct_messages.OpenClawAgentReplyGenerator); !ok {
					t.Fatalf("generator = %T, want OpenClawAgentReplyGenerator", got)
				}
			}
		})
	}
}
