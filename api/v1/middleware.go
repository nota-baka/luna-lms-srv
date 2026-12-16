package apiv1

import (
	"context"
	"encoding/base64"
	"net/http"
	"time"

	"Luna.LMS/server/cryptohelpers"
	"Luna.LMS/server/db"
	"github.com/gin-gonic/gin"
)

type MiddlewareWrapper struct {
	dbw       db.DB
	debugMode bool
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
			g.AbortWithStatus(http.StatusBadRequest)
			return
		}
		if !cryptohelpers.VerifyToken(tokenBytes, device.TokenHash) {
			g.AbortWithStatus(http.StatusUnauthorized)
		}
		if device.TokenExpiresAt.Before(time.Now()) {
			newToken, err := cryptohelpers.GenerateToken()
			if err != nil {
				g.AbortWithError(http.StatusInternalServerError, err)
				return
			}
			newTokenHash := cryptohelpers.HashToken(newToken)
			cur := time.Now()
			device.LastOnlineAt = cur
			device.TokenHash = newTokenHash
			device.TokenExpiresAt = cur.Add(time.Minute * 10)
			if err := w.dbw.Devices().Modify(g.Request.Context(), device); err != nil {
				g.AbortWithError(http.StatusInternalServerError, err)
				return
			}
			g.SetCookie("token", base64.StdEncoding.EncodeToString(newToken), 60*5, "/", "", !w.debugMode, true)
		}
		account, err := w.dbw.Accounts().GetByDeviceId(g.Request.Context(), device.Id)
		if err != nil {
			g.AbortWithError(http.StatusInternalServerError, err)
			return
		}

		authCtx := g.Request.Context()
		authCtx = context.WithValue(authCtx, "account_id", account.Id)
		authCtx = context.WithValue(authCtx, "account_role", account.Role)

		g.Request = g.Request.WithContext(authCtx)

		g.Next()
	}
}
