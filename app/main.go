package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/tools/filesystem"
	osTools "github.com/codecrafters-io/claude-code-starter-go/tools/os"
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
		filesystem.ReadToolName:  &filesystem.ReadTool{},
		filesystem.WriteToolName: &filesystem.WriteTool{},
		osTools.BashToolName:     &osTools.BashTool{},
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(prompt),
				},
			},
		},
	}

	output := ""
	// todo: for safety, could add a limit to the number of iterations
	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    "anthropic/claude-haiku-4.5",
				Messages: messages,
				Tools: []openai.ChatCompletionToolUnionParam{
					{
						OfFunction: filesystem.ReadToolFunction,
					},
					{
						OfFunction: filesystem.WriteToolFunction,
					},
					{
						OfFunction: osTools.BashToolFunction,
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

		firstChoice := resp.Choices[0]

		assistantMessage := firstChoice.Message.ToAssistantMessageParam()
		messages = append(messages, openai.ChatCompletionMessageParamUnion{
			OfAssistant: &assistantMessage,
		})

		if len(firstChoice.Message.ToolCalls) == 0 {
			// once no tool calls are done, we reached final output
			output = firstChoice.Message.Content
			break
		} else {
			for _, toolCall := range firstChoice.Message.ToolCalls {
				callMessage := openai.ChatCompletionMessageParamUnion{
					OfTool: &openai.ChatCompletionToolMessageParam{
						Role:       "tool",
						ToolCallID: toolCall.ID,
					},
				}

				tool := tools[toolCall.Function.Name]
				if tool == nil {
					callMessage.OfTool.Content.OfArrayOfContentParts = []openai.ChatCompletionContentPartTextParam{
						{
							Type: "error",
							Text: fmt.Sprintf("tool '%s' not found", toolCall.Function.Name),
						},
					}
					messages = append(messages, callMessage)
					continue
				}

				resp, err := tool.Call(toolCall.Function.Arguments)
				if err != nil {
					callMessage.OfTool.Content.OfArrayOfContentParts = []openai.ChatCompletionContentPartTextParam{
						{
							Type: "error",
							Text: err.Error(),
						},
					}
				} else {
					callMessage.OfTool.Content.OfString = openai.String(resp)
				}

				messages = append(messages, callMessage)
			}
		}
	}

	// printing message history for debugging purposes
	//for _, message := range messages {
	//	json, _ := message.MarshalJSON()
	//	fmt.Println(string(json))
	//	fmt.Println()
	//}
	//fmt.Println("================")

	fmt.Println(output)
}
