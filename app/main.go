package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/tools/filesystem"
	"github.com/codecrafters-io/claude-code-starter-go/utils"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	// tool map to make referencing o(1)
	tools := map[string]utils.ToolCall{
		filesystem.ReadToolName: &filesystem.ReadTool{},
	}

	resp, err := client.Chat.Completions.New(context.Background(),
		openai.ChatCompletionNewParams{
			Model: "anthropic/claude-haiku-4.5",
			Messages: []openai.ChatCompletionMessageParamUnion{
				{
					OfUser: &openai.ChatCompletionUserMessageParam{
						Content: openai.ChatCompletionUserMessageParamContentUnion{
							OfString: openai.String(prompt),
						},
					},
				},
			},
			Tools: []openai.ChatCompletionToolUnionParam{
				{
					OfFunction: filesystem.ReadToolFunction,
				},
			},
		},
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if len(resp.Choices) == 0 {
		panic("No choices in response")
	}

	// just using the first choice
	output := ""
	firstChoice := resp.Choices[0]
	if len(firstChoice.Message.ToolCalls) == 0 {
		output = firstChoice.Message.Content
	} else {
		// do the tool call
		firstTool := firstChoice.Message.ToolCalls[0]
		tool := tools[firstTool.Function.Name]
		if tool == nil {
			panic("Tool not found") // todo - less intrusive error handling
		}

		resp, err := tool.Call(firstTool.Function.Arguments)
		if err != nil {
			panic(err) // todo - less intrusive error handling
		}
		output = resp
	}
	fmt.Println(output)
}
