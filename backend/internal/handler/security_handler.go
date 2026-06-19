package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/uas-arkam/infrastructure-monitoring/internal/config"
	"github.com/uas-arkam/infrastructure-monitoring/internal/dto"
	"github.com/uas-arkam/infrastructure-monitoring/internal/realtime"
	"github.com/uas-arkam/infrastructure-monitoring/internal/service"
)

type SecurityHandler struct {
	cfg          *config.Config
	security     *service.SecurityService
	broadcaster  *realtime.SecurityBroadcaster
}

func NewSecurityHandler(cfg *config.Config, security *service.SecurityService, broadcaster *realtime.SecurityBroadcaster) *SecurityHandler {
	return &SecurityHandler{cfg: cfg, security: security, broadcaster: broadcaster}
}

func (h *SecurityHandler) Ingest(c *gin.Context) {
	key := c.GetHeader("X-Ingest-Key")
	if key == "" || key != h.cfg.SecurityIngestKey {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid ingest key"})
		return
	}

	var req dto.SecurityIngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	count, err := h.security.Ingest(c.Request.Context(), req.Events)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	h.broadcaster.Notify(c.Request.Context())
	c.JSON(http.StatusCreated, dto.MessageResponse{Message: strconv.Itoa(count) + " events ingested"})
}

func (h *SecurityHandler) Overview(c *gin.Context) {
	data, err := h.security.GetOverview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *SecurityHandler) ListEvents(c *gin.Context) {
	source := c.Query("source")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	events, err := h.security.ListEvents(c.Request.Context(), source, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}

type SecurityWSHandler struct {
	security    *service.SecurityService
	hub         *realtime.Hub
	broadcaster *realtime.SecurityBroadcaster
}

func NewSecurityWSHandler(security *service.SecurityService, hub *realtime.Hub, broadcaster *realtime.SecurityBroadcaster) *SecurityWSHandler {
	return &SecurityWSHandler{security: security, hub: hub, broadcaster: broadcaster}
}

func (h *SecurityWSHandler) Stream(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.hub.Register(conn)
	defer h.hub.Unregister(conn)

	data, err := h.security.GetOverview(c.Request.Context())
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
