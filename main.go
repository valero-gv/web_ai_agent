package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"web_ai_agent/agent"
	"web_ai_agent/browser"
	"web_ai_agent/llm"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: OPENAI_API_KEY environment variable is not set.")
		fmt.Println("Please export OPENAI_API_KEY=your_key_here")
		os.Exit(1)
	}

	fmt.Println("Initializing Browser...")
	b := browser.NewBrowserService()
	if err := b.Start(false); err != nil { // Headless = false to see it working
		fmt.Printf("Failed to start browser: %v\n", err)
		os.Exit(1)
	}
	defer b.Stop()

	fmt.Println("Initializing LLM Client...")
	l := llm.NewLLMClient(apiKey)

	a := agent.NewAgent(b, l)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("\n🤖 AI Browser Agent Ready!")
	fmt.Println("Enter a task (or 'quit' to exit):")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" || input == "exit" {
			break
		}
		if input == "" {
			continue
		}

		fmt.Printf("Executing task: %s\n", input)
		err := a.Run(context.Background(), input)
		if err != nil {
			fmt.Printf("Task failed: %v\n", err)
		}

		fmt.Println("\nReady for next task.")
	}
}
