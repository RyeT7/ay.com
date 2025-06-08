package handler

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/socket/model"
	"github.com/gorilla/websocket"
)

type ClientHandler struct {
	Client *model.Client
}

func NewClientHandler(conn *websocket.Conn, room string) *ClientHandler {
	return &ClientHandler{
		Client: &model.Client{
			Conn: conn,
			Send: make(chan []byte),
			Room: room,
		},
	}
}

func (c *ClientHandler) ReadPump(h *HubHandler) {
	defer func() {
		h.Hub.Unregister <- c.Client
		c.Client.Conn.Close()
	}()

	for {
		_, message, err := c.Client.Conn.ReadMessage()
		if err != nil {
			log.Print(err)
			break
		}

		h.Hub.Broadcast <- &model.Broadcast{
			Room:    c.Client.Room,
			Message: message,
		}
	}
}

func (c *ClientHandler) WritePump() {
	defer func() {
		c.Client.Conn.Close()
	}()

	for {
		message, ok := <-c.Client.Send
		if !ok {
			c.Client.Conn.WriteMessage(websocket.CloseMessage, make([]byte, 0))
			return
		}

		err := c.Client.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Print(err)
			return
		}
	}
}
