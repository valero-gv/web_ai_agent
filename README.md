# AI Browser Agent

This is an autonomous AI agent that can control a web browser to perform tasks. It uses **Playwright** for browser automation and **OpenAI GPT-4o** for reasoning and decision-making.

## Features

-   **Autonomous Navigation**: The agent decides where to click, what to type, and where to navigate based on the task.
-   **DOM Distillation**: It injects a script to simplify the page into a list of interactive elements with numeric IDs, allowing the LLM to interact accurately without complex selectors.
-   **Self-Correction**: The agent receives feedback on its actions and can retry or change strategy.
-   **Headless/Headful Mode**: Configured to run in headful mode (visible browser) for demonstration.

## Prerequisites

-   Go 1.21+
-   OpenAI API Key

## Installation

1.  Clone the repository.
2.  Install dependencies:
    ```bash
    go mod download
    go run github.com/playwright-community/playwright-go/cmd/playwright install
    ```

## Usage

1.  Export your OpenAI API Key:
    ```bash
    export OPENAI_API_KEY=sk-your-api-key...
    ```

2.  Run the agent:
    ```bash
    go run main.go
    ```

3.  Enter a task when prompted. Examples:
    -   "Go to google.com and search for 'Go programming language'"
    -   "Find the latest news on news.ycombinator.com"
    -   "Go to wikipedia.org, search for 'AI', and tell me the first heading"

## Architecture

-   **`browser/`**: Wraps Playwright. Implements `GetInteractiveTree()` to generate a text-based accessibility tree for the AI.
-   **`llm/`**: Handles OpenAI API communication and tool definitions (`click_element`, `fill_input`, etc.).
-   **`agent/`**: Implements the Observe-Think-Act loop.
-   **`main.go`**: CLI entrypoint.

