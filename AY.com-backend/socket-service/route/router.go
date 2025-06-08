package route

import (
	"github.com/RyeT7/WEB-RU-242/socket/handler"
	"github.com/gin-gonic/gin"
)

type Router struct {
	route            *gin.Engine
	WebSocketHandler *handler.WebSocketHandler
}

func NewRouter(
	r *gin.Engine,
	webSocketHandler *handler.WebSocketHandler,
) *Router {
	return &Router{
		route:            r,
		WebSocketHandler: webSocketHandler,
	}
}

func (r *Router) InitRouter() {
	r.route.GET("/ws/:chatroom-id", r.WebSocketHandler.ServeWS)
}
