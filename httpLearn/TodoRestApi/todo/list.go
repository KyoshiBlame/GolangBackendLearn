package todo

import "sync"

type List struct {
	tasks map[string]Task
	mtx   sync.RWMutex
}

func NewList() *List {
	return &List{tasks: make(map[string]Task)}
}

func (l *List) CreateTask(task Task) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.tasks[task.Title]; ok {
		return NewTaskAlreadyExists
	}

	l.tasks[task.Title] = task
	return nil
}

func (l *List) ListTasks() map[string]Task {
	newTasks := make(map[string]Task)
	l.mtx.RLock()
	for title, task := range l.tasks {
		newTasks[title] = task
	}
	l.mtx.RUnlock()

	return newTasks
}

func (l *List) GetTask(title string) (Task, error) {
	l.mtx.RLock()
	task, ok := l.tasks[title]
	l.mtx.RUnlock()
	if !ok {
		return Task{}, ErrTaskNotFound
	}

	return task, nil
}

func (l *List) ListNotDoneTask() map[string]Task {
	newTasks := make(map[string]Task)
	l.mtx.RLock()
	for k, v := range l.tasks {
		if !v.IsDone {
			newTasks[k] = v
		}
	}
	l.mtx.RUnlock()
	return newTasks
}

func (l *List) ListDoneTask() map[string]Task {
	newTasks := make(map[string]Task)
	l.mtx.RLock()
	for k, v := range l.tasks {
		if v.IsDone {
			newTasks[k] = v
		}
	}
	l.mtx.RUnlock()
	return newTasks
}

func (l *List) DeleteTask(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.tasks[title]; ok {
		l.mtx.Lock()
		delete(l.tasks, title)
		return nil
	}
	return ErrTaskNotFound
}

func (l *List) DoneTask(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}

	task.Done()
	l.tasks[title] = task
	return nil
}

func (l *List) UndoneTask(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}

	task.UnDone()
	l.tasks[title] = task
	return nil
}
