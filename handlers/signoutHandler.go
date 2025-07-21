package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"time"
)

func SignoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		err := dbConn.DeleteSession(cookie.Value)
		if err != nil {
			ErrorPage(w, http.StatusInternalServerError)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
	})


	http.Redirect(w, r, "/", http.StatusFound)
}
