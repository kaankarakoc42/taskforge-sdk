package main

import (
	"context"
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
	"github.com/kaankarakoc42/taskforge-sdk/pkg/logger"
)

type EchoExecutor struct{}

func (e *EchoExecutor) Name() string {
	return "echo"
}

func (e *EchoExecutor) Execute(ctx context.Context, params map[string]interface{}) (executor.Result, error) {
	log := executor.LoggerFromContext(ctx)
	log.Info(fmt.Sprintf("echo input params: %+v", params))

	if meta, ok := executor.TaskMetadataFromContext(ctx); ok {
		log.Debug(fmt.Sprintf("metadata task_type=%s task_id=%s", meta.TaskType, meta.TaskID))
	}

	return executor.Result{
		Output:  params,
		Success: true,
	}, nil
}

func main() {
	executor.Register(&EchoExecutor{})

	opts := &executor.InvokeOptions{
		Logger: logger.NewConsoleLogger(),
		Metadata: &executor.TaskMetadata{
			TaskID:   "echo-demo",
			TaskType: "echo",
		},
	}

	params := map[string]interface{}{
		"message": "hello",
		"count":   3,
	}

	result, err := executor.Invoke(context.Background(), "echo", params, opts)
	if err != nil {
		fmt.Printf("invoke error: %v\nresult: %+v\n", err, result)
		return
	}

	fmt.Printf("success=%t output=%+v error=%q\n", result.Success, result.Output, result.Error)
}
