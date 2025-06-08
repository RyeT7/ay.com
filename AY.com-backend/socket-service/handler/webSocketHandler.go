package handler

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/socket/model"
	"github.com/gin-gonic/gin"
)

type WebSocketHandler struct {
	HubHandler *HubHandler
}

func NewWebSocketHandler(h *HubHandler) *WebSocketHandler {
	return &WebSocketHandler{
		HubHandler: h,
	}
}

func (h *WebSocketHandler) ServeWS(c *gin.Context) {
	conn, err := model.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Print(err)
		return
	}

	room := c.Param("chatroom-id")

	client := NewClientHandler(conn, room)
	h.HubHandler.Hub.Register <- client.Client

	go client.ReadPump(h.HubHandler)
	go client.WritePump()
}
