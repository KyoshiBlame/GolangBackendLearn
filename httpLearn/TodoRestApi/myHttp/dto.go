package myHttp

import (
	"encoding/json"
	"errors"
	"time"
)

//структура для принятия только нужных полей из request body
//dto - data transfer object

type TaskDTO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CompleteTaskDTO struct {
	IsDone bool `json:"done"`
}

type ErrorDTO struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

func (e *ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}

	return string(b)
}

func (t *TaskDTO) ValidateForCreate() error {
	if t.Title == "" {
		return errors.New("missing Title")
	}

	if t.Description == "" {
		return errors.New("missing Description")
	}

	return nil
}
