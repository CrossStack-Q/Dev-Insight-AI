package ai

import (
	"context"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
)

func AnalyzeLogs(apiKey, logs string) (string, error) {
	client := openai.NewClient(apiKey)
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4o-mini",
			Messages: []openai.ChatCompletionMessage{
				{Role: "system", Content: "You are an AI DevOps assistant analyzing logs."},
				{Role: "user", Content: fmt.Sprintf("Analyze these logs and suggest fix:\n%s", logs)},
			},
		},
	)
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}
