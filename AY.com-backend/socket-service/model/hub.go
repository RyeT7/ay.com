package model

type Hub struct {
	Rooms      map[string]map[*Client]bool
	Broadcast  chan *Broadcast
	Register   chan *Client
	Unregister chan *Client
}

type Broadcast struct {
	Room    string
	Message []byte
}
