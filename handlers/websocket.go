package handlers

import (
	"forum/store/dbConn"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type Response struct {
	Type   string `json:"type"`
	UserID int    `json:"userID"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients sync.Map

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {

	var LoggedInUserID int

	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {

		http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {
		LoggedInUserID = session.UserID
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade: %v", err)
		return
	}
	defer conn.Close()

	clients.Store(LoggedInUserID, conn)
	log.Println("Client connected")

	for {
		var msg Response
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}

		switch msg.Type {
		case "chat":

		case "onlineUsers":

		}

		log.Printf("Received: %+v", msg)

		// Echo back
		response := Response{
			Type:   "test",
			UserID: 20,
		}

		if err := conn.WriteJSON(response); err != nil {
			log.Printf("Write error: %v", err)
			break
		}
	}

	log.Println("Client disconnected")
	clients.Delete(LoggedInUserID)
	//update online function
}
