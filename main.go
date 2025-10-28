package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"

	// _ "modernc.org/sqlite"
	_ "github.com/tursodatabase/libsql-client-go/libsql"

	"github.com/LuisanaMTDev/todo/controllers"
	"github.com/LuisanaMTDev/todo/database/gosql_queries"
	"github.com/LuisanaMTDev/todo/helpers"
	"github.com/LuisanaMTDev/todo/middleware"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	platform := os.Getenv("PLATFORM")
	var db *sql.DB
		var err error

	if platform == "PROD" {
		dbURL := os.Getenv("DB_URL_PROD")
		db, err = sql.Open("libsql", dbURL)
		if err != nil {
			log.Printf("Error while opening db: %v", err)
			return
		}
	} else {
		dbURL := os.Getenv("DB_URL_DEV")
		db, err = sql.Open("sqlite", dbURL)
		if err != nil {
			log.Printf("Error while opening db: %v", err)
			return
		}
	}

	dbQueries := gosql_queries.New(db)
	handler := http.NewServeMux()
	serverConfig := helpers.ServerConfig{DbConnection: dbQueries, Platform: platform}
	server := http.Server{Handler: handler, Addr: ":8081"}
	log.Printf("Running platfotm: %s", serverConfig.Platform)

	handler.Handle("GET /app/", http.StripPrefix("/app/", http.FileServer(http.Dir("./frontend/assets/"))))

	handler.HandleFunc("GET /", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {

				subjects, err := serverConfig.DbConnection.GetAllSubjects(r.Context())

				if err != nil {
					log.Printf("Error while getting subjects: %s", err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}

				tasksBySubjects := make(map[string][]gosql_queries.Task)

				for _, subject := range subjects {
					subjectsTasks, err := serverConfig.DbConnection.GetAllTasksBySubject(r.Context(), subject.ID)

					if err != nil {
						log.Printf("Error while getting tasks by subjects: %s", err)
						w.WriteHeader(http.StatusInternalServerError)
						return
					}

					tasksBySubjects[subject.ID] = subjectsTasks
				}

				data := struct {
					Subjects       []gosql_queries.Subject
					TasksBySubject map[string][]gosql_queries.Task
				}{
					Subjects:       subjects,
					TasksBySubject: tasksBySubjects,
				}

				tmpl := template.Must(template.ParseFiles("./frontend/views/index.html"))
				tmpl.Execute(w, data)
			}))

	handler.HandleFunc("POST /login", controllers.Login)

	handler.HandleFunc("POST /logout", middleware.Authorize(controllers.Logout))

	handler.HandleFunc("GET /subject/add", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {
				tmpl := template.Must(template.ParseFiles("./frontend/templates/subjects.go.html"))
				tmpl.ExecuteTemplate(w, "AddSubject", "")
		}))

	handler.HandleFunc("POST /subject/add", middleware.Authorize(controllers.AddSubject(&serverConfig)))

	handler.HandleFunc("GET /task/add", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {
				tmpl := template.Must(template.ParseFiles("./frontend/templates/tasks.go.html"))
				tmpl.ExecuteTemplate(w, "AddTasks", "")
		}))

	handler.HandleFunc("POST /task/add", middleware.Authorize(controllers.AddTask(&serverConfig)))

	handler.HandleFunc("PUT /task/state", middleware.Authorize(controllers.ChangeTaskState(&serverConfig)))

	handler.HandleFunc("GET /task/description", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {
				tmpl := template.Must(template.ParseFiles("./frontend/templates/tasks.go.html"))
				tmpl.ExecuteTemplate(w, "ChangeTasksDescription", "")
		}))

	handler.HandleFunc("PUT /task/description", middleware.Authorize(controllers.ChangeTaskDescription(&serverConfig)))

	handler.HandleFunc("GET /task/due-date", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {
				tmpl := template.Must(template.ParseFiles("./frontend/templates/tasks.go.html"))
				tmpl.ExecuteTemplate(w, "ChangeDueDate", "")
		}))

	handler.HandleFunc("PUT /task/due-date", middleware.Authorize(controllers.ChangeTaskDueDate(&serverConfig)))

	handler.HandleFunc("GET /subject/name", middleware.Authorize(
		func(w http.ResponseWriter, r *http.Request) {
				tmpl := template.Must(template.ParseFiles("./frontend/templates/subjects.go.html"))
				tmpl.ExecuteTemplate(w, "ChangeSubjectName", "")
		}))

	handler.HandleFunc("PUT /subject/name", middleware.Authorize(controllers.ChangeSubjectName(&serverConfig)))

	handler.HandleFunc("DELETE /task/delete", middleware.Authorize(controllers.DeleteTask(&serverConfig)))

	handler.HandleFunc("DELETE /subject/delete", middleware.Authorize(controllers.DeleteSubject(&serverConfig)))

	log.Fatal(server.ListenAndServe())
}
