package model

type TaskStatus string

const (
	PENDING     TaskStatus = "PENDING"
	IN_PROGRESS TaskStatus = "IN_PROGRESS"
	DONE        TaskStatus = "DONE"
)

type Task struct {
	ID      string     `json:"id"`
	Payload string     `json:"payload"`
	Status  TaskStatus `json:"status"`
}
