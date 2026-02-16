package os

import (
	"bytes"
	"encoding/json"
	"os/exec"

	"github.com/codecrafters-io/claude-code-starter-go/utils"
	"github.com/openai/openai-go/v3"
)

const BashToolName = "bash"

type BashTool struct{}

var _ utils.ToolCall = (*BashTool)(nil)

type bashToolArgs struct {
	CommandName      string   `json:"command_name,required"`
	CommandArguments []string `json:"command_arguments,omitempty"`
}

func (b BashTool) Call(args string) (string, error) {
	var toolArgs bashToolArgs
	if err := json.Unmarshal([]byte(args), &toolArgs); err != nil {
		return "", err
	}

	return bash(&toolArgs)
}

var BashToolFunction = &openai.ChatCompletionFunctionToolParam{
	Type: "function",
	Function: openai.FunctionDefinitionParam{
		Name:        BashToolName,
		Description: openai.String("Runs a bash command"),
		Parameters: openai.FunctionParameters{
			"type": "object",
			"properties": map[string]any{
				"command_name": map[string]any{
					"type":        "string",
					"description": "The command to run.",
				},
				"command_arguments": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "string",
					},
					"description": "The arguments to pass to the command.",
				},
			},
			"required":             []string{"command_name"},
			"additionalProperties": false,
		},
	},
}

func bash(args *bashToolArgs) (string, error) {
	cmd := exec.Command(args.CommandName, args.CommandArguments...)
	var output bytes.Buffer
	cmd.Stdout = &output

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	return output.String(), nil
}
