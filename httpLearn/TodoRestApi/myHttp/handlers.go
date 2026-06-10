package myHttp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"todoRestApi/todo"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.List
}

func NewHTTPHandlers(todoList *todo.List) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

/*
pattern: /tasks
method: post
info: json in HTTP request body

succeed:
-statusode
-response body {json}

failed:
-statusCode
-response body
*/
//✅
func (h *HTTPHandlers) HandleCreateTasks(w http.ResponseWriter, r *http.Request) {
	var Task TaskDTO
	if err := json.NewDecoder(r.Body).Decode(&Task); err != nil {
		errDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDto.ToString(), http.StatusBadRequest)
		return
	}

	if err := Task.ValidateForCreate(); err != nil {
		errDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDto.ToString(), http.StatusBadRequest)
		return
	}

	todoTask := todo.NewTask(Task.Title, Task.Description)
	if err := h.todoList.CreateTask(todoTask); err != nil {
		if errors.Is(err, todo.NewTaskAlreadyExists) {
			errDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}
			http.Error(w, errDto.ToString(), http.StatusConflict)
			return
		} else {
			errDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
			return
		}
	}

	b, err := json.MarshalIndent(todoTask, "", "  ")

	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.todoList.ListTasks()
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {

	title := mux.Vars(r)["title"]
	res, err := h.todoList.GetTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusNotFound)
		return
	}

	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Error writing response:", err)
		return
	}

}

func (h *HTTPHandlers) HandleGetAllCompliteTasks(w http.ResponseWriter, r *http.Request) {
	completedTAsk := h.todoList.ListDoneTask()
	b, err := json.MarshalIndent(completedTAsk, "", "  ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Error writing response:", err)
		return
	}
}

func (h *HTTPHandlers) HandleGetAllUnCompliteTasks(w http.ResponseWriter, r *http.Request) {
	unComplitedTask := h.todoList.ListNotDoneTask()
	b, err := json.MarshalIndent(unComplitedTask, "", "  ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Error writing response:", err)
	}
}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	var CompleteTaskDTO CompleteTaskDTO
	if err := json.NewDecoder(r.Body).Decode(&CompleteTaskDTO); err != nil {
		errDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDto.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]
	if CompleteTaskDTO.IsDone {
		if err := h.todoList.DoneTask(title); err != nil {
			errDTO := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDTO.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
			}
			return
		}
	} else {
		if err := h.todoList.UndoneTask(title); err != nil {
			errDTO := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDTO.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
			}
			return
		}
	}

	w.Write([]byte("Изменения применины"))
	w.WriteHeader(http.StatusOK)

}

func (h *HTTPHandlers) HandleDeleteTasks(w http.ResponseWriter, r *http.Request) {

	title := mux.Vars(r)["title"]
	if err := h.todoList.DeleteTask(title); err != nil {
		errDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if err := json.NewEncoder(w).Encode(errDto); err != nil {
			http.Error(w, errDto.ToString(), http.StatusNotFound)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}
