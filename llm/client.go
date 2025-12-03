package llm

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type Message struct {
	Role    string
	Content string
	// For tool calls
	ToolCalls []ToolCall
	// For tool responses
	ToolCallID string
	Name       string
}

type ToolCall struct {
	ID   string
	Name string
	Args string // JSON string
}

type LLMClient struct {
	client *openai.Client
	model  string
}

func NewLLMClient(apiKey string) *LLMClient {
	return &LLMClient{
		client: openai.NewClient(apiKey),
		model:  openai.GPT4o, // Use a smart model for reasoning
	}
}

// Defined tools for the agent
var AgentTools = []openai.Tool{
	{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "click_element",
			Description: "Click on an element on the page using its ID.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "integer",
						"description": "The numeric ID of the element to click.",
					},
				},
				"required": []string{"id"},
			},
		},
	},
	{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "fill_input",
			Description: "Fill a text input field or textarea.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "integer",
						"description": "The numeric ID of the input element.",
					},
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to type into the input.",
					},
				},
				"required": []string{"id", "text"},
			},
		},
	},
	{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "navigate",
			Description: "Navigate to a specific URL.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"url": map[string]interface{}{
						"type":        "string",
						"description": "The full URL to navigate to.",
					},
				},
				"required": []string{"url"},
			},
		},
	},
	{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "scroll",
			Description: "Scroll the page up or down.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"direction": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"up", "down"},
						"description": "Direction to scroll.",
					},
				},
				"required": []string{"direction"},
			},
		},
	},
	{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "done",
			Description: "Call this when the task is completed successfully or if it cannot be completed.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"result": map[string]interface{}{
						"type":        "string",
						"description": "The final result or answer to the user's request.",
					},
				},
				"required": []string{"result"},
			},
		},
	},
}

func (c *LLMClient) Chat(ctx context.Context, history []openai.ChatCompletionMessage) (openai.ChatCompletionMessage, error) {
	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    c.model,
			Messages: history,
			Tools:    AgentTools,
		},
	)

	if err != nil {
		return openai.ChatCompletionMessage{}, fmt.Errorf("chat completion error: %w", err)
	}

	return resp.Choices[0].Message, nil
}

