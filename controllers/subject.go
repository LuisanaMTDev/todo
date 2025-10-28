package controllers

import (
	"html/template"
	"log"
	"net/http"

	"github.com/LuisanaMTDev/todo/database/gosql_queries"
	"github.com/LuisanaMTDev/todo/helpers"
)

func AddSubject(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		lastSubjectID, err := sc.DbConnection.GetLastSubjectId(r.Context())

		if err != nil {
			log.Printf("Error getting last subject ID: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		newSubjectID, err := helpers.IncreaseID(lastSubjectID)

		if err != nil {
			log.Printf("Error generating new subject ID: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		newSubjectData := gosql_queries.AddSubjectParams{ID: newSubjectID, Name: r.FormValue("name")}

		err = sc.DbConnection.AddSubject(r.Context(), newSubjectData)

		if err != nil {
			log.Printf("Error adding a new subject: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		w.Header().Add("Hx-Redirect", "/")
	}
}


func ChangeSubjectName(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		_, err := sc.DbConnection.ModifySubjectName(r.Context(), gosql_queries.ModifySubjectNameParams{
			ID:   r.FormValue("subject_id"),
			Name: r.FormValue("new_name"),
		})
		if err != nil {
			log.Printf("Error modifing task's due date: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		tmpl := template.Must(template.ParseFiles("./frontend/templates/subjects.go.html"))
		tmpl.ExecuteTemplate(w, "NewName", r.FormValue("new_name"))
	}
}

func DeleteSubject(sc *helpers.ServerConfig) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			log.Printf("Error decoding request body: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			// TODO: Return some html indicating the error that occurs and what the user can do next.
			return
		}

		_, err := sc.DbConnection.DeleteSubject(r.Context(), r.FormValue("subject_id"))
		if err != nil {
			log.Printf("Error while deleting subject: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Add("Hx-Redirect", "/")
	}
}
