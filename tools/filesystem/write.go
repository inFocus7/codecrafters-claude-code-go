package filesystem

import (
	"encoding/json"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/utils"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

const WriteToolName = "write_file"

type WriteTool struct{}

var _ utils.ToolCall = (*WriteTool)(nil)

type writeToolArgs struct {
	FilePath string `json:"file_path,required"`
	// content is optional, in case we're creating a new file without content (e.g. 'touch')
	Content string `json:"content,omitempty"`
}

func (w WriteTool) Call(args string) (string, error) {
	toolArgs := writeToolArgs{}
	err := json.Unmarshal([]byte(args), &toolArgs)
	if err != nil {
		return "", err
	}

	return "", write(&toolArgs)
}

var WriteToolFunction = &openai.ChatCompletionFunctionToolParam{
	Type: "function",
	Function: shared.FunctionDefinitionParam{
		Name:        WriteToolName,
		Description: openai.String("Writes the given content to a file"),
		Parameters: openai.FunctionParameters{
			"type": "object",
			"properties": map[string]any{
				"file_path": map[string]any{
					"type":        "string",
					"description": "The path to the file to write to.",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "The content to write to the file.",
				},
			},
			"required":             []string{"file_path"},
			"additionalProperties": false,
		},
	},
}

func write(request *writeToolArgs) error {
	file, err := os.Create(request.FilePath)
	if err != nil {
		return err
	}
	defer func() {
		err := file.Close()
		if err != nil {
			panic(err) // todo - clean
		}
	}()

	_, err = file.WriteString(request.Content)
	return err
}
