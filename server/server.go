package server

import (
    "fmt"
    "forum/handlers"
    "log"
    "net/http"
)

func StartServer() {
    http.HandleFunc("/", handlers.MainHandler)
    http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
    fmt.Println("Starting server on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}