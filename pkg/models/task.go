package models

// Task identifies work being executed (aligned with common backend payloads).
type Task struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}
