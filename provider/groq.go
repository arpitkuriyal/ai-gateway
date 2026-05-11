package provider

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Request struct {
	Model    string        `json:"model"`
	Messages []GroqMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type GroqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GroqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func buildGroqRequest(prompt, apiKey string) (*http.Request, error) {
	url := "https://api.groq.com/openai/v1/chat/completions"

	reqBody := Request{
		Model:  "llama-3.3-70b-versatile",
		Stream: true,
		Messages: []GroqMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	return req, nil
}

func CallGroqStream(prompt, apiKey string, w http.ResponseWriter) error {

	req, err := buildGroqRequest(prompt, apiKey)
	if err != nil {
		return err
	}

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: %s", resp.Status)
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming unsupported")
	}

	type StreamChunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
		} `json:"choices"`
	}

	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {

		line := scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		if line == "data: [DONE]" {
			break
		}

		jsonStr := strings.TrimPrefix(line, "data: ")

		var chunk StreamChunk

		err := json.Unmarshal([]byte(jsonStr), &chunk)
		if err != nil {
			continue
		}

		if len(chunk.Choices) > 0 {

			content := chunk.Choices[0].Delta.Content

			if content != "" {

				fmt.Fprintf(w, "%s", content)

				flusher.Flush()
			}
		}
	}

	return scanner.Err()
}
