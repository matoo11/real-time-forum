package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
)

var loadError error

var templates = map[string]string{
	"index":  "./web/templates/index.html",
	"error":  "./web/templates/error.html",
	"signin": "./web/templates/signin.html",
	"signup": "./web/templates/signup.html",
	"home":   "./web/templates/home.html",
	"test":   "./web/templates/main.html",
}

func MainHandler(w http.ResponseWriter, r *http.Request) {
	if loadError != nil {
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	switch r.URL.Path {
	case "/":
		RenderTemplate(w, "./web/templates/main.html", nil)
	case "/auth":
		cookieAuth(w, r)
	case "/test":
		fmt.Println("test")
		jsHandler(w)
	case "/login":
		// fmt.Println("routes")
		loginHandler(w, r)
	case "/signup":
		signUpHandlerJs(w, r)
	case "/catigories":

	case "/post":
		HomeHandler(w, r)
	case "/api/createPost":
		fmt.Println("worked")
		CreatePostHandler(w, r)
	case "/api/createComment":
		CreateCommentHandler(w, r)
	case "/api/post_like":
		PostLikeHandler(w, r)
	case "/api/post_dislike":
		PostDislikeHandler(w, r)
	case "/api/comment_like":
		CommentLikeHandler(w, r)
	case "/api/comment_dislike":
		CommentDislikeHandler(w, r)
	case "/api/ws":
		WebsocketHandler(w, r)
	case "/api/chatMessages":
		LoadMessagesFromDatabase(w, r)
	case "/signout":
		SignoutHandler(w, r)
	default:
		ErrorPage(w, http.StatusNotFound)
	}
}

func ErrorPage(w http.ResponseWriter, status int) {
	_, err := os.Stat("./web/templates/error.html")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	RenderTemplate(w, templates["error"], struct {
		ErrorStatus int
		ErrorMsg    string
	}{
		ErrorStatus: status,
		ErrorMsg:    http.StatusText(status),
	})
}

func RenderTemplate(w http.ResponseWriter, path string, data interface{}) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		ErrorPage(w, http.StatusInternalServerError)
	}
}
