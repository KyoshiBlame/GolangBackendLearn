package todo

import "time"

type Task struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	IsDone      bool       `json:"done"`
	CreatedAt   time.Time  `json:"time"`
	DoneAt      *time.Time `json:"done_at"`
}

func NewTask(title, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		IsDone:      false,
		CreatedAt:   time.Now(),
		DoneAt:      nil,
	}
}

func (t *Task) Done() {
	doneAt := time.Now()
	t.DoneAt = &doneAt
	t.IsDone = true
}

func (t *Task) UnDone() {
	doneAt := time.Time{}
	t.DoneAt = &doneAt
	t.IsDone = false
}
