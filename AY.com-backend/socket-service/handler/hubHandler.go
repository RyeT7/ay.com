package handler

import "github.com/RyeT7/WEB-RU-242/socket/model"

type HubHandler struct {
	Hub *model.Hub
}

func NewHub() *HubHandler {
	return &HubHandler{
		Hub: &model.Hub{
			Rooms:      map[string]map[*model.Client]bool{},
			Broadcast:  make(chan *model.Broadcast),
			Register:   make(chan *model.Client),
			Unregister: make(chan *model.Client),
		},
	}
}

func (h *HubHandler) RunHub() {
	for {
		select {
		case client := <-h.Hub.Register:
			if _, exists := h.Hub.Rooms[client.Room]; !exists {
				h.Hub.Rooms[client.Room] = make(map[*model.Client]bool)
			}
			h.Hub.Rooms[client.Room][client] = true

		case client := <-h.Hub.Unregister:
			if room, exists := h.Hub.Rooms[client.Room]; exists {
				delete(room, client)
				if len(room) == 0 {
					delete(h.Hub.Rooms, client.Room)
				}
			}

			close(client.Send)

		case message := <-h.Hub.Broadcast:
			if room, exists := h.Hub.Rooms[message.Room]; exists {
				for client := range room {
					select {
					case client.Send <- message.Message:
					default:
						close(client.Send)
						delete(room, client)
					}
				}
			}
		}
	}
}
