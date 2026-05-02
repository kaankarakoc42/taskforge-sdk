# TaskForge SDK

TaskForge SDK is a minimal Go library for building reusable task executors.

It is designed to let you write and test task logic **without needing a full backend or infrastructure**.

---

## 🚀 Why TaskForge SDK?

Most task systems require:
- queues
- workers
- infrastructure

TaskForge SDK lets you:
- write executors as plain Go code
- run them locally
- reuse the same logic in a distributed system later

---

## ⚡ Quick Example

```go
package main

import (
	"context"
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/executor"
)

type HelloExecutor struct{}

func (h *HelloExecutor) Name() string { return "hello" }

func (h *HelloExecutor) Execute(ctx context.Context, params map[string]interface{}) (executor.Result, error) {
	log := executor.LoggerFromContext(ctx)
	log.Info("running hello executor")

	return executor.Result{
		Output:  map[string]interface{}{"message": "hello from TaskForge SDK"},
		Success: true,
	}, nil
}

func main() {
	executor.Register(&HelloExecutor{})

	res, err := executor.Invoke(context.Background(), "hello", nil, nil)
	if err != nil {
		panic(err)
	}

	fmt.Println(res.Output)
}
```

---

## 🧩 Core Concepts

### Executor

```go
type Executor interface {
	Name() string
	Execute(ctx context.Context, params map[string]interface{}) (Result, error)
}
```

### Logger (via context)

```go
log := executor.LoggerFromContext(ctx)
log.Info("message")
```

### Task Metadata (optional)

```go
meta, ok := executor.TaskMetadataFromContext(ctx)
if ok {
	log.Debug("task id: " + meta.TaskID)
}
```

---

## 📦 Examples

See runnable example:

examples/custom-executor/main.go

---

## 🤝 Contributing

Want to build your own executor?

👉 Start here: https://github.com/kaankarakoc42/taskforge-sdk/issues/1

We are actively looking for contributors.

---

## 🎯 Use Cases

- API health checks
- background jobs
- automation tasks
- distributed worker systems

---

## 🧠 Philosophy

- simple abstractions
- no hidden magic
- reusable logic
- infrastructure optional

---

## 📄 License

MIT
