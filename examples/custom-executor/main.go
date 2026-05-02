package main

import (
	"context"
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
	"github.com/kaankarakoc42/taskforge-sdk/pkg/logger"
)

type HelloExecutor struct{}

func (h *HelloExecutor) Name() string {
	return "hello"
}

func (h *HelloExecutor) Execute(goCtx context.Context, params map[string]interface{}) (executor.Result, error) {
	log := executor.LoggerFromContext(goCtx)
	log.Info("running executor")

	meta, ok := executor.TaskMetadataFromContext(goCtx)
	if ok {
		log.Debug("task id: " + meta.TaskID)
	}

	name, _ := params["name"].(string)
	if name == "" {
		name = "TaskForge SDK"
	}

	return executor.Result{
		Output: map[string]interface{}{
			"message": fmt.Sprintf("hello, %s", name),
		},
		Success: true,
	}, nil
}

func main() {
	executor.Register(&HelloExecutor{})

	opts := &executor.InvokeOptions{
		Logger: logger.NewConsoleLogger(),
		Metadata: &executor.TaskMetadata{
			TaskID: "example-task-001",
			Attempt: 1,
		},
	}

	result, err := executor.Invoke(context.Background(), "hello", map[string]interface{}{"name": "developer"}, opts)
	if err != nil {
		panic(err)
	}

	fmt.Printf("success=%t output=%v\n", result.Success, result.Output)
}
