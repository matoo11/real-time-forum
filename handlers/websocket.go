package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Response struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type ChatData struct {
	Message          string    `json:"message"`
	RecieverID       int       `json:"recieverID"`
	SenderID         int       `json:"senderID"`
	SenderUsername   string    `json:"senderUsername"`
	RecieverUsername string    `json:"recieverUsername"`
	Time             time.Time `json:"time"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients sync.Map

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {

	var LoggedInUserID int
	var LoggedInUsername string
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		// http.Redirect(w, r, "/", http.StatusFound)
		return
	} else {
		LoggedInUserID = session.UserID
		_, err := dbConn.GetUserByID(LoggedInUserID)
		if err != nil {
			fmt.Println("super fuck error")
			return
		}
		// LoggedInUsername = User.Username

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

		updateOnlineUsers()
		session, err := dbConn.GetSessionFromCookie(r)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			// http.Redirect(w, r, "/", http.StatusFound)
			return
		} else {
			LoggedInUserID = session.UserID
			User, err := dbConn.GetUserByID(LoggedInUserID)
			if err != nil {
				fmt.Println("super fuck error")
				return
			}
			LoggedInUsername = User.Username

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
					if len(message) >= 100 {
						chat := ChatData{
							Message: "The message is too long",
						}
						response := Response{
							Type: "chat",
							Data: chat,
						}
						conn.WriteJSON(response)
					} else if len(strings.TrimSpace(message)) == 0 || len(message) == 0 {
						chat := ChatData{
							Message: "Enter a valid message",
						}
						response := Response{
							Type: "chat",
							Data: chat,
						}
						conn.WriteJSON(response)
					} else {
						sendChatMessage(LoggedInUserID, LoggedInUsername, sento, message)

					}
				} else {
					log.Println("Invalid type in WebSocket message")
				}
			}
		case "typing":

			if dataMap, ok := msg.Data.(map[string]interface{}); ok {

				sentom, ok2 := dataMap["sento"].(string)
				fmt.Println("sento: " + sentom)
				if ok2 {
					sento, err := strconv.Atoi(sentom)
					if err != nil {
						fmt.Println("sendchat error")
						return
					}

					sendTypingNotification(LoggedInUserID, LoggedInUsername, sento)
				} else {
					log.Println("Invalid type in WebSocket message")
				}
			}
		}

		log.Printf("Received: %+v", msg.Data)

	}

	log.Println("Client disconnected")
	clients.Delete(LoggedInUserID)
	updateOnlineUsers()

}

// TODO write a func retrieve the messages from the database
// then load it into the chat
func sendTypingNotification(owner int, ownerUsername string, sento int) {
	sentoConn := GetClientConn(sento)
	if sentoConn == nil {
		fmt.Println("the user is not online")
		conn := GetClientConn(owner)
		if conn == nil {
			fmt.Println("fuck error")
			return
		}

		chat := ChatData{
			Message: "user is not online",
		}
		response := Response{
			Type: "chat",
			Data: chat,
		}
		conn.WriteJSON(response)
		return
	}
	chat := ChatData{
		RecieverID:     sento,
		SenderID:       owner,
		SenderUsername: ownerUsername,
	}

	response := Response{
		Type: "typing",
		Data: chat,
	}
	// add to the database function
	sentoConn.WriteJSON(response)
}
func sendChatMessage(owner int, ownerUsername string, sento int, message string) {

	sentoConn := GetClientConn(sento)
	if sentoConn == nil {
		fmt.Println("the user is not online")
		conn := GetClientConn(owner)
		if conn == nil {
			fmt.Println("fuck error")
			return
		}

		chat := ChatData{
			Message: "user is not online",
		}
		response := Response{
			Type: "chat",
			Data: chat,
		}
		conn.WriteJSON(response)
		return
	}
	chat := ChatData{
		Message:        message,
		RecieverID:     sento,
		SenderID:       owner,
		SenderUsername: ownerUsername,
	}
	dbchat := dbConn.Chat{
		SenderID:    chat.SenderID,
		ReceiverID:  chat.RecieverID,
		MessageText: chat.Message,
		CreatedByID: chat.SenderID,
	}
	dbConn.CreateChatMessage(dbchat)
	response := Response{
		Type: "chat",
		Data: chat,
	}
	//add to the database function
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
