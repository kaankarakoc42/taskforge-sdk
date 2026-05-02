package models

// TaskExecutionContext is a Deprecated payload type for executor.InvokeLegacy only.
//
// Deprecated: Prefer executor.Invoke with *executor.InvokeOptions. This struct is not placed on context.Context.
type TaskExecutionContext struct {
	Task *Task `json:"task,omitempty"`
	// Deprecated: Assign a value that implements executor.TaskLogger (e.g. logger.NewConsoleLogger()).
	Logger any `json:"-"`
}
