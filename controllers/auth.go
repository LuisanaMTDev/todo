package controllers

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Printf("Error decoding request body: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		// TODO: Return some html indicating the error that occurs and what the user can do next.
		return
	}

	if r.FormValue("username") != os.Getenv("USERNAME") || r.FormValue("password") != os.Getenv("PASSWORD") {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Invalid username or password"))
		return
	}

	token := jwt.New(jwt.SigningMethodHS256)
	JWToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		log.Printf("Error while signing jwtoken: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		// TODO: Return some html indicating the error that occurs and what the user can do next.
		return
	}

	if (os.Getenv("PLATFORM") == "DEV") {
		http.SetCookie(w, &http.Cookie{
			Name: "AuthToken",
			Value: JWToken,
			Expires: time.Now().Add(6 * time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Path: "/",
		})
	} else {
		http.SetCookie(w, &http.Cookie{
			Name: "AuthToken",
			Value: JWToken,
			Expires: time.Now().Add(6 * time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
			Secure: true,
			Path: "/",
		})
	}

	w.Write([]byte("Successfully logged in"))
}

func Logout(w http.ResponseWriter, r *http.Request) {
	if (os.Getenv("PLATFORM") == "DEV") {
		http.SetCookie(w, &http.Cookie{
			Name: "AuthToken",
			Value: "",
			Expires: time.Now().Add(-time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Path: "/",
		})
	} else {
		http.SetCookie(w, &http.Cookie{
			Name: "AuthToken",
			Value: "",
			Expires: time.Now().Add(-time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
			Secure: true,
			Path: "/",
		})
	}

	w.Header().Add("Hx-Redirect", "/")
}
