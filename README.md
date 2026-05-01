# TaskForge SDK

TaskForge SDK provides a minimal, reusable executor abstraction for building task handlers in Go.

## Installation

```bash
go get github.com/kaankarakoc42/taskforge-sdk
```

## Example

```go
package main

import (
	"context"
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
)

type HelloExecutor struct{}

func (h *HelloExecutor) Name() string { return "hello" }

func (h *HelloExecutor) Execute(_ context.Context, params map[string]interface{}) (executor.Result, error) {
	return executor.Result{
		Output:  map[string]interface{}{"message": "hello from TaskForge SDK"},
		Success: true,
	}, nil
}

func main() {
	executor.Register(&HelloExecutor{})
	e, _ := executor.Get("hello")
	res, _ := e.Execute(context.Background(), map[string]interface{}{})
	fmt.Println(res.Output)
}
```

See `examples/custom-executor/main.go` for a runnable sample.
