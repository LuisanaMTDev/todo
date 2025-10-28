package controllers

import (
	"html/template"
	"log"
	"net/http"

	"github.com/LuisanaMTDev/todo/database/gosql_queries"
	"github.com/LuisanaMTDev/todo/helpers"
)

func AddTask(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		lastTaskID, err := sc.DbConnection.GetLastTaskID(r.Context())
		if err != nil {
			log.Printf("Error getting last task ID: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		newTaskID, err := helpers.IncreaseID(lastTaskID)
		if err != nil {
			log.Printf("Error generating new task ID: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		newTaskData := gosql_queries.AddTaskParams{
			ID:          newTaskID,
			Description: r.FormValue("description"),
			Datetime: r.FormValue("due_date"),
			State:       r.FormValue("state"),
			SubjectID:   r.FormValue("subject_id"),
		}

		err = sc.DbConnection.AddTask(r.Context(), newTaskData)
		if err != nil {
			log.Printf("Error adding a new task: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		w.Header().Add("Hx-Redirect", "/")
	}
}

func ChangeTaskState(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		_, err := sc.DbConnection.ModifyTaskState(r.Context(), gosql_queries.ModifyTaskStateParams{
			ID:    r.FormValue("task_id"),
			State: r.FormValue("state"),
		})
		if err != nil {
			log.Printf("Error modifing task's state: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func ChangeTaskDescription(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		_, err := sc.DbConnection.ModifyTaskDescription(r.Context(), gosql_queries.ModifyTaskDescriptionParams{
			ID:          r.FormValue("task_id"),
			Description: r.FormValue("new_description"),
		})
		if err != nil {
			log.Printf("Error modifing task's description : %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		tmpl := template.Must(template.ParseFiles("./frontend/templates/tasks.go.html"))
		tmpl.ExecuteTemplate(w, "NewDescription", r.FormValue("new_description"))
	}
}

func ChangeTaskDueDate(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		_, err := sc.DbConnection.ModifyTaskDueDate(r.Context(), gosql_queries.ModifyTaskDueDateParams{
			ID:          r.FormValue("task_id"),
			Datetime: r.FormValue("new_due_date"),
		})
		if err != nil {
			log.Printf("Error modifing task's due date: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		task, err := sc.DbConnection.GetTaskByID(r.Context(), r.FormValue("task_id"))
		if err != nil {
			log.Printf("Error while getting task: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		tmpl := template.Must(template.ParseFiles("./frontend/templates/tasks.go.html"))
		tmpl.ExecuteTemplate(w, "NewDueDate", task.DueDate)
	}
}

func DeleteTask(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		err := sc.DbConnection.DeleteTask(r.Context(), r.FormValue("task_id"))
		if err != nil {
			log.Printf("Error while deleting task: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Add("Hx-Redirect", "/")
	}
}
