package httpapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"niko-hub/core-service/internal/kim"
)

type chatTransport func(*http.Request) (*http.Response, error)

func (f chatTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGenerateHint(t *testing.T) {
	client := &http.Client{Transport: chatTransport(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) > 15*time.Second || r.URL.String() != yandexURL ||
			r.Header.Get("Authorization") != "Api-Key test-key" {
			t.Fatal("invalid provider request")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), "Пример задания") ||
			!strings.Contains(string(body), "первый шаг") {
			t.Fatal("missing retrieved context or hint level")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
			`{"result":{"alternatives":[{"message":{"text":"Подумай о правиле"},"status":"ALTERNATIVE_STATUS_FINAL"}]}}`))}, nil
	})}
	got, err := generateHint(context.Background(), client, "test-key", "folder",
		kim.Question{Prompt: "Пример задания"}, chatRequest{HintLevel: 3, Text: "Помоги"})
	if err != nil || got != "Подумай о правиле" {
		t.Fatalf("hint = %q, err = %v", got, err)
	}
}

func TestGenerateHintRejectsInvalidLevel(t *testing.T) {
	if _, err := generateHint(context.Background(), nil, "", "", kim.Question{}, chatRequest{HintLevel: 5}); err == nil {
		t.Fatal("accepted invalid level")
	}
}
