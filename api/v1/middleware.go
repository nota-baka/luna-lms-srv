package apiv1

import (
	"encoding/base64"
	"log"
	"net/http"

	"Luna.LMS/server/cryptohelpers"
	"Luna.LMS/server/db"
	"github.com/gin-gonic/gin"
)

type MiddlewareWrapper struct {
	dbw db.DB
}

func (w *MiddlewareWrapper) Authenticator() gin.HandlerFunc {
	return func(g *gin.Context) {
		token, err := g.Cookie("token")
		if err != nil {
			g.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		deviceId, err := g.Cookie("device_id")
		if err != nil {
			g.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		device, err := w.dbw.Devices().GetById(g.Request.Context(), deviceId)
		if err != nil {
			g.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		tokenBytes, err := base64.StdEncoding.DecodeString(token)
		if err != nil {
			log.Println(token)
			g.AbortWithStatus(http.StatusBadRequest)
			return
		}
		// TODO: Check expiry and make rotation
		if !cryptohelpers.VerifyToken(tokenBytes, device.TokenHash) {
			g.AbortWithStatus(http.StatusUnauthorized)
		}
		// TODO: attach role and account id
		g.Next()
	}
}
