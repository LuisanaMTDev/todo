package middleware

import (
	"log"
	"net/http"
	"os"
	"text/template"

	"github.com/golang-jwt/jwt/v5"
)

func Authorize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authTokenCookie, err := r.Cookie("AuthToken")
		if err != nil {
			// The Auth cookie doesn't exist OR the JWToken is invalid.
			tmpl := template.Must(template.ParseFiles("./frontend/views/login.html"))
			tmpl.Execute(w, "")
			return
		}
		JWToken, err := jwt.Parse(authTokenCookie.Value, func(t *jwt.Token) (any, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil {
			log.Printf("Error while parsing the jwtoken: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Check if the JWToken on the Auth cookie is valid, if not return an Unauthorized,
		// if it is continue with the normal executation (happy path, serve index.html).
		if !JWToken.Valid {
			// The Auth cookie doesn't exist OR the JWToken is invalid.
			tmpl := template.Must(template.ParseFiles("./frontend/views/login.html"))
			tmpl.Execute(w, "")
			return
		}
		next.ServeHTTP(w, r)
	}
}
