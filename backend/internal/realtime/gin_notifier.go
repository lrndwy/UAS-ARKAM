package realtime

import "github.com/gin-gonic/gin"

type GinNotifier struct {
	broadcaster *Broadcaster
}

func NewGinNotifier(broadcaster *Broadcaster) *GinNotifier {
	return &GinNotifier{broadcaster: broadcaster}
}

func (n *GinNotifier) Notify(c *gin.Context) {
	n.broadcaster.Notify(c.Request.Context())
}
