package todo

import "errors"

var ErrTaskNotFound = errors.New("task not found")
var NewTaskAlreadyExists = errors.New("task already exists")
