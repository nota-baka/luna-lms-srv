package apiv1

import (
	"context"
	"encoding/base64"
	"fmt"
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
			g.Error(fmt.Errorf("failed to get session token from cookie: %w", err))
			g.AbortWithStatusJSON(http.StatusUnauthorized, RespErrNoSessionToken.Pretty())
			return
		}
		deviceId, err := g.Cookie("device_id")
		if err != nil {
			g.Error(fmt.Errorf("failed to get device id from cookie: %w", err))
			g.AbortWithStatusJSON(http.StatusUnauthorized, RespErrNoDeviceId.Pretty())
			return
		}
		device, err := w.dbw.Devices().GetById(g.Request.Context(), deviceId)
		if err != nil {
			g.Error(fmt.Errorf("failed to get device by id: %w", err))
			g.AbortWithStatusJSON(http.StatusUnauthorized, RespErrDeviceNotFound.Pretty())
			return
		}
		tokenBytes, err := base64.StdEncoding.DecodeString(token)
		if err != nil {
			g.Error(fmt.Errorf("failed to decode session token: %w", err))
			g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidSessionToken.Pretty())
			return
		}
		if !cryptohelpers.VerifyToken(tokenBytes, device.TokenHash) {
			g.Error(fmt.Errorf("failed to verify session token: %w", err))
			g.AbortWithStatusJSON(http.StatusUnauthorized, RespErrInvalidSessionToken.Pretty())
			return
		}
		if device.TokenExpiresAt.Before(time.Now()) {
			newToken, err := cryptohelpers.GenerateToken()
			if err != nil {
				g.Error(fmt.Errorf("failed to generate session token: %w", err))
				g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
				return
			}
			newTokenHash := cryptohelpers.HashToken(newToken)
			cur := time.Now()
			device.LastOnlineAt = cur
			device.TokenHash = newTokenHash
			device.TokenExpiresAt = cur.Add(time.Minute * 10)
			if err := w.dbw.Devices().Modify(g.Request.Context(), device); err != nil {
				g.Error(fmt.Errorf("failed to modify device: %w", err))
				g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
				return
			}
			g.SetCookie("token", base64.StdEncoding.EncodeToString(newToken), 60*5, "/", "", !w.debugMode, true)
		}
		account, err := w.dbw.Accounts().GetByDeviceId(g.Request.Context(), device.Id)
		if err != nil {
			g.Error(fmt.Errorf("failed to get device by id: %w", err))
			g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
			return
		}

		authCtx := g.Request.Context()
		authCtx = context.WithValue(authCtx, "account_id", account.Id)
		authCtx = context.WithValue(authCtx, "account_role", account.Role)

		g.Request = g.Request.WithContext(authCtx)

		g.Next()
	}
}
