package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/uas-arkam/infrastructure-monitoring/internal/realtime"
	"github.com/uas-arkam/infrastructure-monitoring/internal/service"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type DashboardWSHandler struct {
	dashboard   *service.DashboardService
	hub         *realtime.Hub
	broadcaster *realtime.Broadcaster
}

func NewDashboardWSHandler(
	dashboard *service.DashboardService,
	hub *realtime.Hub,
	broadcaster *realtime.Broadcaster,
) *DashboardWSHandler {
	return &DashboardWSHandler{
		dashboard:   dashboard,
		hub:         hub,
		broadcaster: broadcaster,
	}
}

func (h *DashboardWSHandler) Stream(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.hub.Register(conn)
	defer h.hub.Unregister(conn)

	data, err := h.dashboard.GetDashboardLive(c.Request.Context())
	if err != nil {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, err.Error()))
		return
	}
	if err := conn.WriteJSON(data); err != nil {
		return
	}

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}
