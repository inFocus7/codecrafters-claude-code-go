package filesystem

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/utils"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

const ReadToolName = "read_file"

type ReadTool struct{}

var _ utils.ToolCall = (*ReadTool)(nil)

type readToolArgs struct {
	FilePath string `json:"file_path,required"`
}

func (r ReadTool) Call(args string) (string, error) {
	toolArgs := readToolArgs{}
	err := json.Unmarshal([]byte(args), &toolArgs)
	if err != nil {
		return "", err
	}

	return read(&toolArgs)
}

func read(request *readToolArgs) (string, error) {
	if request == nil {
		return "", errors.New("request cannot be nil")
	}

	if request.FilePath == "" {
		return "", errors.New("file path cannot be empty")
	}

	file, err := os.ReadFile(request.FilePath)
	if err != nil {
		return "", err
	}

	return string(file), nil
}

var ReadToolFunction = &openai.ChatCompletionFunctionToolParam{
	Type: "function",
	Function: shared.FunctionDefinitionParam{
		Name:        ReadToolName,
		Description: param.NewOpt[string]("Reads the content of a file and returns it as a string"),
		Parameters: openai.FunctionParameters{
			"type": "object",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"file_path": map[string]any{
						"type":        "string",
						"description": "The path to the file to read.",
					},
				},
				"required":             []string{"file_path"},
				"additionalProperties": false,
			},
		},
	},
	// todo: in python we could add a function invoke in the dunction definition, but looks like we can't in go or its done in a different manner?
	// currently manually calling the tools seems like extra work and management
}
