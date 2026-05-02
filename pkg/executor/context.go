package executor

import "context"

// TaskLogger is a minimal logging surface for task execution (CLI, backends, tests).
//
// TODO: consider structured variants, e.g. Info(msg string, kv ...any), without breaking existing implementations.
type TaskLogger interface {
	Info(msg string)
	Error(msg string)
	Debug(msg string)
}

// NoopLogger discards log lines; used when no logger was attached.
type NoopLogger struct{}

func (NoopLogger) Info(msg string)  {}
func (NoopLogger) Error(msg string) {}
func (NoopLogger) Debug(msg string) {}

type loggerKeyType struct{}

var loggerKey = loggerKeyType{}

type metadataKeyType struct{}

var metadataKey = metadataKeyType{}

// TaskMetadata carries optional identifiers for one executor run (worker, retries, etc.).
type TaskMetadata struct {
	TaskID   string
	TaskType string
	WorkerID string
	Attempt  int
}

// WithLogger attaches a TaskLogger to ctx. Passing nil leaves ctx unchanged.
func WithLogger(ctx context.Context, log TaskLogger) context.Context {
	if log == nil {
		return ctx
	}
	return context.WithValue(ctx, loggerKey, log)
}

// LoggerFromContext returns the logger attached with WithLogger, or NoopLogger{} if absent.
func LoggerFromContext(ctx context.Context) TaskLogger {
	if ctx == nil {
		return NoopLogger{}
	}
	v := ctx.Value(loggerKey)
	if v == nil {
		return NoopLogger{}
	}
	l, ok := v.(TaskLogger)
	if !ok || l == nil {
		return NoopLogger{}
	}
	return l
}

// WithTaskMetadata attaches task metadata so executors can read it via TaskMetadataFromContext.
func WithTaskMetadata(ctx context.Context, meta TaskMetadata) context.Context {
	return context.WithValue(ctx, metadataKey, meta)
}

// TaskMetadataFromContext returns metadata attached with WithTaskMetadata.
func TaskMetadataFromContext(ctx context.Context) (TaskMetadata, bool) {
	if ctx == nil {
		return TaskMetadata{}, false
	}
	v := ctx.Value(metadataKey)
	meta, ok := v.(TaskMetadata)
	return meta, ok
}
