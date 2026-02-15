package utils

type ToolCall interface {
	Call(args string) (string, error)
}
