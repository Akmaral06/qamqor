package service

import (
	"testing"

	"github.com/qamqor/backend/internal/config"
)

// If the AI API is unreachable (network hiccup, wrong key, provider outage),
// the dialogue must never break - it should fall back to the rule-based
// engine instead of returning an error to the client.
func TestLLMAIEngine_FallsBackToMockWhenAPIUnreachable(t *testing.T) {
	e := NewLLMAIEngine(config.AIConfig{
		APIKey:  "test-key",
		BaseURL: "http://127.0.0.1:1", // nothing listens here - connection refused
		Model:   "does-not-matter",
	})

	q, done := e.NextQuestion("labor", IntakeContext{KnownText: "Проблема с работодателем."})
	if done || q == "" {
		t.Fatalf("expected a graceful fallback to the mock's first question, got (%q, %v)", q, done)
	}

	advice := e.Advice("labor", IntakeContext{KnownText: "Проблема с работодателем."})
	if advice == "" {
		t.Fatalf("expected a graceful fallback advice string, got empty")
	}
}

func TestParseIntakeJSON_StripsMarkdownFences(t *testing.T) {
	raw := "```json\n{\"done\": false, \"message\": \"Когда это произошло?\"}\n```"
	out, err := parseIntakeJSON(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Done || out.Message != "Когда это произошло?" {
		t.Fatalf("unexpected parse result: %+v", out)
	}
}

func TestParseIntakeJSON_Done(t *testing.T) {
	out, err := parseIntakeJSON(`{"done": true, "message": ""}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !out.Done {
		t.Fatalf("expected done=true")
	}
}

func TestParseEventsJSON_Basic(t *testing.T) {
	raw := "```json\n[{\"date\":\"2026-03-15\",\"title\":\"Инцидент\",\"description\":\"Произошёл инцидент\"}]\n```"
	out, err := parseEventsJSON(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 1 || out[0].Date != "2026-03-15" {
		t.Fatalf("unexpected parse result: %+v", out)
	}
}

// Same fallback guarantee as NextQuestion/Advice, but for event extraction:
// if the AI API is unreachable, ExtractEvents must fall back to the
// rule-based extractor instead of erroring out or panicking.
func TestLLMAIEngine_ExtractEvents_FallsBackOnUnreachable(t *testing.T) {
	e := NewLLMAIEngine(config.AIConfig{
		APIKey:  "test-key",
		BaseURL: "http://127.0.0.1:1",
		Model:   "does-not-matter",
	})
	_ = e.ExtractEvents("Вопрос ИИ: когда это произошло?\nОтвет клиента: вчера")
}
