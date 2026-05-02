package executor

import (
	"context"
	"fmt"

	"github.com/kaankarakoc42/taskforge-sdk/pkg/models"
)

// InvokeOptions configures optional executor-scoped values carried on context.Context.
type InvokeOptions struct {
	Logger   TaskLogger
	Metadata *TaskMetadata
}

// Invoke runs the named registered executor after optionally attaching logger and metadata to ctx.
//
// opts may be nil; it is normalized to &InvokeOptions{} so callers avoid nil-pointer pitfalls.
func Invoke(ctx context.Context, name string, params map[string]interface{}, opts *InvokeOptions) (Result, error) {
	if opts == nil {
		opts = &InvokeOptions{}
	}

	e, ok := Get(name)
	if !ok {
		return Result{}, fmt.Errorf("executor not found: %s", name)
	}

	wrapped := ctx
	if opts.Logger != nil {
		wrapped = WithLogger(wrapped, opts.Logger)
	}
	if opts.Metadata != nil {
		wrapped = WithTaskMetadata(wrapped, *opts.Metadata)
	}

	return e.Execute(wrapped, params)
}

// Deprecated: Use Invoke with *InvokeOptions instead. InvokeLegacy translates *models.TaskExecutionContext
// into Invoke options (logger and derived metadata); it does not attach TaskExecutionContext to context.Context.
func InvokeLegacy(ctx context.Context, name string, execCtx *models.TaskExecutionContext, params map[string]interface{}) (Result, error) {
	opts := &InvokeOptions{}
	if execCtx != nil {
		if execCtx.Logger != nil {
			if l, ok := execCtx.Logger.(TaskLogger); ok {
				opts.Logger = l
			}
		}
		if execCtx.Task != nil {
			opts.Metadata = &TaskMetadata{
				TaskID:   execCtx.Task.ID,
				TaskType: execCtx.Task.Name,
			}
		}
	}
	return Invoke(ctx, name, params, opts)
}
