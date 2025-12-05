package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"web_ai_agent/browser"
	"web_ai_agent/llm"

	"github.com/sashabaranov/go-openai"
)

const SystemPrompt = `You are an autonomous browser agent.
Your goal is to complete tasks on the web by navigating, clicking, and typing.

You will be provided with:
1. The current Page URL.
2. A list of "Interactive Elements" on the page, each with a numeric ID, Tag, and Text content.

RULES:
- ONLY interact with elements using the provided numeric IDs.
- To click a button or link, use the 'click_element' tool with the corresponding ID.
- To type into a field, use the 'fill_input' tool with the ID and the text.
- If you need to search, find the search input, fill it, and then click the search button (or submit).
- If the element you need is not listed, it might not be visible or interactive. You can try scrolling.
- If you are stuck, try to search for alternative ways or report the issue.
- When you have completed the task, call the 'done' tool with the result.

Be persistent. If a step fails, try a different approach.
`

type Agent struct {
	browser *browser.BrowserService
	llm     *llm.LLMClient
	history []openai.ChatCompletionMessage
}

func NewAgent(b *browser.BrowserService, l *llm.LLMClient) *Agent {
	return &Agent{
		browser: b,
		llm:     l,
		history: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: SystemPrompt,
			},
		},
	}
}

func (a *Agent) Run(ctx context.Context, task string) error {
	// Add user task to history
	a.history = append(a.history, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: fmt.Sprintf("Task: %s", task),
	})

	// Main Loop
	step := 0
	maxSteps := 50

	for step < maxSteps {
		step++
		fmt.Printf("\n--- Step %d ---\n", step)

		// 1. Observe
		// Get page state
		tree, err := a.browser.GetInteractiveTree()
		if err != nil {
			return fmt.Errorf("failed to get page state: %w", err)
		}

		// We append the observation as a system/user message to inform the AI of the CURRENT state.
		// To avoid context bloating, we might want to replace the last "State" message or just append.
		// For simplicity, we append a "System" message with the current state.
		// Note: OpenAI doesn't always like multiple System messages, but it usually works.
		// Alternatively, we can treat it as a User message "Current Page State: ..."
		stateMsg := openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleUser,
			Content: fmt.Sprintf("Current Page State:\n%s", tree),
		}
		// Append state temporarily for this turn? Or keep it?
		// If we keep appending, context grows fast.
		// Let's append it to the history.
		a.history = append(a.history, stateMsg)

		// 2. Think
		fmt.Println("Thinking...")
		resp, err := a.llm.Chat(ctx, a.history)
		if err != nil {
			return fmt.Errorf("llm error: %w", err)
		}

		// Add assistant response to history
		a.history = append(a.history, resp)

		if resp.Content != "" {
			fmt.Printf("Agent: %s\n", resp.Content)
		}

		// 3. Act
		if len(resp.ToolCalls) > 0 {
			for _, toolCall := range resp.ToolCalls {
				fmt.Printf("Tool Call: %s %s\n", toolCall.Function.Name, toolCall.Function.Arguments)

				resultStr := ""
				var cmdErr error

				switch toolCall.Function.Name {
				case "click_element":
					var args struct {
						ID int `json:"id"`
					}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						cmdErr = err
					} else {
						cmdErr = a.browser.Click(args.ID)
						if cmdErr == nil {
							resultStr = fmt.Sprintf("Clicked element %d", args.ID)
							// Wait a bit for navigation/loading
							time.Sleep(2 * time.Second)
						}
					}

				case "fill_input":
					var args struct {
						ID   int    `json:"id"`
						Text string `json:"text"`
					}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						cmdErr = err
					} else {
						cmdErr = a.browser.Type(args.ID, args.Text)
						if cmdErr == nil {
							resultStr = fmt.Sprintf("Typed '%s' into element %d", args.Text, args.ID)
						}
					}

				case "navigate":
					var args struct {
						URL string `json:"url"`
					}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						cmdErr = err
					} else {
						cmdErr = a.browser.Navigate(args.URL)
						if cmdErr == nil {
							resultStr = fmt.Sprintf("Navigated to %s", args.URL)
						}
					}
				
				case "scroll":
					var args struct {
						Direction string `json:"direction"`
					}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						cmdErr = err
					} else {
						cmdErr = a.browser.Scroll(args.Direction)
						if cmdErr == nil {
							resultStr = fmt.Sprintf("Scrolled %s", args.Direction)
						}
					}

				case "done":
					var args struct {
						Result string `json:"result"`
					}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						log.Printf("Error parsing done args: %v", err)
					}
					fmt.Printf("\nTask Completed: %s\n", args.Result)

					// Critical: We must add the tool result to history before returning,
					// otherwise the next run will fail because of an open tool call.
					a.history = append(a.history, openai.ChatCompletionMessage{
						Role:       openai.ChatMessageRoleTool,
						Content:    "Task marked as done.",
						ToolCallID: toolCall.ID,
					})

					return nil

				default:
					cmdErr = fmt.Errorf("unknown tool: %s", toolCall.Function.Name)
				}

				if cmdErr != nil {
					resultStr = fmt.Sprintf("Error: %s", cmdErr.Error())
					fmt.Printf("Tool Error: %s\n", cmdErr)
				}

				// 4. Feedback (Self-Correction)
				// Add tool output to history so LLM knows what happened
				a.history = append(a.history, openai.ChatCompletionMessage{
					Role:       openai.ChatMessageRoleTool,
					Content:    resultStr,
					ToolCallID: toolCall.ID,
				})
			}
		} else {
			// No tool calls, maybe just thinking or asking question?
			// If it loops without actions, it might be stuck.
			// For now, we just continue to next loop which will show updated state.
		}
	}

	return fmt.Errorf("max steps reached")
}

