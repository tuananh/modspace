package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultAIBaseURL   = "https://api.openai.com/v1"
	defaultAIModel     = "gpt-4o-mini"
	defaultAIReasoning = "medium"
	maxAIResponseBytes = 2 << 20
	maxAIChats         = 40
)

type aiMessage struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
	At      int64  `json:"at,omitempty"`
}

type aiChat struct {
	ID        string      `json:"id"`
	Title     string      `json:"title"`
	Model     string      `json:"model,omitempty"`
	Messages  []aiMessage `json:"messages"`
	UpdatedAt int64       `json:"updatedAt"`
}

type aiChatFile struct {
	Chats []aiChat `json:"chats"`
}

func aiBaseURL(cfg *config) string {
	if strings.TrimSpace(cfg.AIBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.AIBaseURL), "/")
	}
	return defaultAIBaseURL
}

func aiModel(cfg *config) string {
	if strings.TrimSpace(cfg.AIModel) != "" {
		return strings.TrimSpace(cfg.AIModel)
	}
	return defaultAIModel
}

func aiReasoning(cfg *config) string {
	switch strings.ToLower(strings.TrimSpace(cfg.AIReasoning)) {
	case "minimal", "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(cfg.AIReasoning))
	default:
		return defaultAIReasoning
	}
}

var aiModelChoices = []string{"gpt-4o-mini", "gpt-4.1-mini", "gpt-4.1", "o4-mini"}

func aiReasoningSupported(model string) bool {
	m := strings.ToLower(model)
	return strings.HasPrefix(m, "o1") || strings.HasPrefix(m, "o3") ||
		strings.HasPrefix(m, "o4") || strings.HasPrefix(m, "gpt-5") || strings.HasPrefix(m, "gpt-6")
}

type aiDelta struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// streamAI sends one turn to an OpenAI-compatible chat completions endpoint.
// The callback runs on the network goroutine.
func streamAI(ctx context.Context, cfg *config, messages []aiMessage, onDelta func(string)) error {
	key := strings.TrimSpace(cfg.AIKey)
	if key == "" {
		return errors.New("add an API key in Preferences → AI")
	}
	body := map[string]any{
		"model":    aiModel(cfg),
		"messages": messages,
		"stream":   true,
	}
	if aiReasoningSupported(aiModel(cfg)) {
		body["reasoning_effort"] = aiReasoning(cfg)
	}
	raw, _ := json.Marshal(body)
	endpoint := aiBaseURL(cfg)
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	client := &http.Client{Timeout: 0}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("AI request failed (%d): %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	ct := res.Header.Get("Content-Type")
	if !strings.Contains(ct, "text/event-stream") && !strings.Contains(ct, "stream") {
		var whole aiDelta
		if err := json.NewDecoder(io.LimitReader(res.Body, maxAIResponseBytes)).Decode(&whole); err != nil {
			return err
		}
		if len(whole.Choices) > 0 {
			text := whole.Choices[0].Message.Content
			if text == "" {
				text = whole.Choices[0].Delta.Content
			}
			if text != "" {
				onDelta(text)
			}
		}
		return nil
	}

	scanner := bufio.NewScanner(res.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}
		var chunk aiDelta
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		text := chunk.Choices[0].Delta.Content
		if text == "" {
			text = chunk.Choices[0].Message.Content
		}
		if text != "" {
			onDelta(text)
		}
	}
	return scanner.Err()
}

func aiChatsPath() (string, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "modspace", "ai-chats.json"), nil
}

func loadAIChats() []aiChat {
	path, err := aiChatsPath()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var f aiChatFile
	if json.Unmarshal(data, &f) != nil {
		return nil
	}
	return f.Chats
}

func saveAIChats(chats []aiChat) error {
	path, err := aiChatsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(aiChatFile{Chats: chats})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func newAIMessage(role, content string) aiMessage {
	return aiMessage{ID: fmt.Sprintf("%d-%d", time.Now().UnixNano(), len(role)), Role: role, Content: content, At: time.Now().Unix()}
}

func newAIChatID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func aiChatTitle(messages []aiMessage) string {
	for _, m := range messages {
		if m.Role == "user" && strings.TrimSpace(m.Content) != "" {
			title := strings.TrimSpace(strings.ReplaceAll(m.Content, "\n", " "))
			if len([]rune(title)) > 56 {
				title = string([]rune(title)[:56]) + "…"
			}
			return title
		}
	}
	return "New chat"
}
