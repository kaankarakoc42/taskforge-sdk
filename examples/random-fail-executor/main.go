package main

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
	"github.com/kaankarakoc42/taskforge-sdk/pkg/logger"
)

type RandomFailExecutor struct{}

func (e *RandomFailExecutor) Name() string {
	return "random_fail"
}

func failureRate(raw interface{}) float64 {
	var r float64
	switch v := raw.(type) {
	case nil:
		r = 0.3
	case float64:
		r = v
	case int:
		r = float64(v)
	default:
		r = 0.3
	}
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	return r
}

func (e *RandomFailExecutor) Execute(ctx context.Context, params map[string]interface{}) (executor.Result, error) {
	log := executor.LoggerFromContext(ctx)
	rate := failureRate(params["failure_rate"])
	log.Debug(fmt.Sprintf("failure_rate clamped to %g", rate))

	if meta, ok := executor.TaskMetadataFromContext(ctx); ok {
		log.Info(fmt.Sprintf("run with task_type=%s", meta.TaskType))
	}

	rolled := rand.Float64()
	if rolled < rate {
		msg := fmt.Sprintf("simulated failure (rolled=%g < rate=%g)", rolled, rate)
		log.Error(msg)
		out := map[string]interface{}{
			"rolled":        rolled,
			"failure_rate":  rate,
			"fate":          "fail",
		}
		return executor.Result{
			Output:  out,
			Success: false,
			Error:   msg,
		}, fmt.Errorf("%s", msg)
	}

	log.Info(fmt.Sprintf("success path (rolled=%g >= rate=%g)", rolled, rate))
	out := map[string]interface{}{
		"rolled":       rolled,
		"failure_rate": rate,
		"fate":         "success",
	}
	return executor.Result{
		Output:  out,
		Success: true,
	}, nil
}

func main() {
	executor.Register(&RandomFailExecutor{})

	opts := &executor.InvokeOptions{
		Logger: logger.NewConsoleLogger(),
		Metadata: &executor.TaskMetadata{
			TaskID:   "random-fail-demo",
			TaskType: "random_fail",
		},
	}

	result, err := executor.Invoke(context.Background(), "random_fail", map[string]interface{}{
		"failure_rate": 0.5,
	}, opts)

	fmt.Printf("success=%t err=%v output=%+v error=%q\n", result.Success, err, result.Output, result.Error)
}
