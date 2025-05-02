package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Test struct {
	Text string `json:"text"`
}

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func jsHandler(w http.ResponseWriter) {
	data := Test{
		Text: "testing",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("here")
	var data Login
	
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)	
		return
	}
	SigninHandler(w, r, data)

}
