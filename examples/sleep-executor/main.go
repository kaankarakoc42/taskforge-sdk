package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
	"github.com/kaankarakoc42/taskforge-sdk/pkg/logger"
)

type SleepExecutor struct{}

func (e *SleepExecutor) Name() string {
	return "sleep"
}

func floatSeconds(raw interface{}) float64 {
	switch v := raw.(type) {
	case nil:
		return 2
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 2
	}
}

func clampDuration(seconds float64) time.Duration {
	if seconds <= 0 {
		seconds = 1
	}
	if seconds > 30 {
		seconds = 30
	}
	return time.Duration(seconds * float64(time.Second))
}

// Execute sleeps for duration_seconds unless the context is cancelled (cancellation-safe).
func (e *SleepExecutor) Execute(ctx context.Context, params map[string]interface{}) (executor.Result, error) {
	log := executor.LoggerFromContext(ctx)

	if meta, ok := executor.TaskMetadataFromContext(ctx); ok {
		log.Debug(fmt.Sprintf("metadata task_id=%s attempt=%d", meta.TaskID, meta.Attempt))
	}

	sec := floatSeconds(params["duration_seconds"])
	d := clampDuration(sec)
	log.Info(fmt.Sprintf("sleeping for %s (or until cancelled)", d))

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		log.Error("sleep cancelled: " + ctx.Err().Error())
		return executor.Result{
			Success: false,
			Error:   ctx.Err().Error(),
			Output: map[string]interface{}{
				"requested_seconds": sec,
				"cancelled":         true,
			},
		}, ctx.Err()
	case <-timer.C:
		log.Info("sleep finished")
	}

	return executor.Result{
		Success: true,
		Output: map[string]interface{}{
			"slept_seconds": sec,
		},
	}, nil
}

func main() {
	executor.Register(&SleepExecutor{})

	opts := &executor.InvokeOptions{
		Logger: logger.NewConsoleLogger(),
		Metadata: &executor.TaskMetadata{
			TaskID:   "sleep-demo",
			Attempt:  1,
			TaskType: "sleep",
		},
	}

	// Parent deadline shows cancellation: sleeps 3s while context expires after ~1s.
	parent, cancel := context.WithTimeout(context.Background(), 1100*time.Millisecond)
	defer cancel()

	result, err := executor.Invoke(parent, "sleep", map[string]interface{}{"duration_seconds": 3}, opts)

	fmt.Printf("(first run expects timeout) success=%t err=%v output=%+v error=%q\n",
		result.Success, err, result.Output, result.Error)

	// Second run completes normally.
	parent2 := context.Background()
	result2, err2 := executor.Invoke(parent2, "sleep", map[string]interface{}{"duration_seconds": 1}, opts)
	fmt.Printf("(second run succeeds) success=%t err=%v output=%+v error=%q\n",
		result2.Success, err2, result2.Output, result2.Error)
}
