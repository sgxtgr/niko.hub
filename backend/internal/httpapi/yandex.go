package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"niko-hub/core-service/internal/kim"
)

var yandexClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

const yandexURL = "https://llm.api.cloud.yandex.net/foundationModels/v1/completion"

func generateHint(ctx context.Context, client *http.Client, key, folder string, question kim.Question, request chatRequest) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	system := "Ты живой, внимательный школьный репетитор платформы Niko Hub. Отвечай кратко (1-2 емких предложения) по-русски. " +
		"Контекст текущей задачи: " + question.Prompt + ". " +
		"ПРАВИЛА ДИАЛОГА: " +
		"1. Категорически запрещено повторять одну и ту же фразу дважды. Каждый твой ответ должен быть новым и учитывать реплику ученика. " +
		"2. Если ученик пишет, что не понял, растерян или пишет междометия ('эээ', 'але', 'хз') — поддержи его, объясни задачу простыми словами без терминов и покажи, от чего отталкиваться. " +
		"3. Если ученик называет цифры (например, 100, 500, 20000) — прокомментируй их по отношению к числам в задаче (36 000 и 16 000). " +
		"4. Не выдавай готовый ответ прямо в лоб, а подводи ученика к действию вычитания."

	userPrompt := fmt.Sprintf("Реплика ученика: \"%s\". Сформулируй новую, понятную подсказку:", request.Text)

	body, err := json.Marshal(map[string]any{
		"modelUri": "gpt://" + folder + "/yandexgpt/latest",
		"completionOptions": map[string]any{
			"stream":      false,
			"temperature": 0.7,
			"maxTokens":   350,
		},
		"messages": []map[string]string{
			{"role": "system", "text": system},
			{"role": "user", "text": userPrompt},
		},
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, yandexURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Api-Key "+key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32769))
	if err != nil {
		return "", err
	}

	var result struct {
		Result struct {
			Alternatives []struct {
				Message struct {
					Text string `json:"text"`
				} `json:"message"`
				Status string `json:"status"`
			} `json:"alternatives"`
		} `json:"result"`
	}

	if err = json.Unmarshal(raw, &result); err != nil {
		return "", err
	}

	if len(result.Result.Alternatives) == 0 {
		return "", errors.New("empty AI response")
	}

	text := strings.TrimSpace(result.Result.Alternatives[0].Message.Text)
	if text == "" {
		return "", errors.New("invalid AI response")
	}

	return text, nil
}
