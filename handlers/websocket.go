package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
)

type Response struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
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
		updateOnlineUsers()
		var msg Response
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}

		switch msg.Type {
		case "chat":
			if dataMap, ok := msg.Data.(map[string]interface{}); ok {

				message, ok1 := dataMap["message"].(string)
				sentom, ok2 := dataMap["sento"].(string)
				fmt.Println("sento: " + sentom)
				if ok1 && ok2 {
					sento, err := strconv.Atoi(sentom)
					if err != nil {
						fmt.Println("sendchat error")
						return
					}
					sendChatMessage(LoggedInUserID, sento, message)
				} else {
					log.Println("Invalid type in WebSocket message")
				}
			}

		case "onlineUsers":

		}

		log.Printf("Received: %+v", msg.Data)

	}

	log.Println("Client disconnected")
	clients.Delete(LoggedInUserID)
	updateOnlineUsers()

}

func sendChatMessage(owner int, sento int, message string) {

	sentoConn := GetClientConn(sento)
	if sentoConn == nil {
		fmt.Println("the user is not online")
		conn := GetClientConn(owner)
		if conn == nil {
			fmt.Println("fuck error")
			return
		}
		response := Response {
			Type: "chat",
			Data: "user is not online",
		}
		conn.WriteJSON(response)
		return
	}
	response := Response{
		Type: "chat",
		Data: message,
	}
	sentoConn.WriteJSON(response)

}

func updateOnlineUsers() {
	var onlineUsers []int
	clients.Range(func(key, value interface{}) bool {

		onlineUsers = append(onlineUsers, key.(int))

		return true
	})
	response := Response{
		Type: "onlineUsers",
		Data: onlineUsers,
	}
	BroadCast(response)

}

func BroadCast(response interface{}) {
	clients.Range(func(key, value interface{}) bool {
		conn, ok := value.(*websocket.Conn)

		if ok {
			conn.WriteJSON(response)
		}
		return true
	})
}

func GetClientConn(id int) *websocket.Conn {
	value, ok := clients.Load(id)
	if !ok {
		return nil
	}
	conn, ok := value.(*websocket.Conn)
	if !ok {
		return nil
	}
	return conn
}
