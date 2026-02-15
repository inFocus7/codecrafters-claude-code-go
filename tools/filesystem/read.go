package filesystem

import (
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

// todo(infocus7) better setup
var ReadTool = &openai.ChatCompletionFunctionToolParam{
	Type: "function",
	Function: shared.FunctionDefinitionParam{
		Name:        "read_file",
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
}
