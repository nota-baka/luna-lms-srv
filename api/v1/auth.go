package apiv1

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"Luna.LMS/server/cryptohelpers"
	"Luna.LMS/server/db"
	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type AuthWrapper struct {
	dbw       db.DB
	debugMode bool
}

type RequestLogin struct {
	Email    string `json:"email" binding:"email,required"`
	Password string `json:"password" binding:"required"`
}

type ResponseLogin struct {
	AccountId string               `json:"account_id"`
	Email     string               `json:"email"`
	Name      string               `json:"name"`
	Role      entities.AccountRole `json:"role"`
}

func (w *AuthWrapper) Login(g *gin.Context) {
	var body RequestLogin
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}
	account, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.Email)
	if err != nil {
		g.Error(fmt.Errorf("failed to get account by email: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}
	if !cryptohelpers.VerifyPassword(body.Password, account.PasswordHash) {
		g.Error(fmt.Errorf("failed to verify password: %w", err))
		g.AbortWithStatusJSON(http.StatusUnauthorized, RespErrInvalidPassword.Pretty())
		return
	}
	if _, err := w.dbw.TOTPs().GetByAccountId(g.Request.Context(), account.Id); err != nil {
		token, err := cryptohelpers.GenerateToken()
		if err != nil {
			g.Error(fmt.Errorf("failed to get account by id: %w", err))
			g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
			return
		}
		curTime := time.Now()
		device := entities.Device{
			Id:             uuid.NewV7().String(),
			AccountId:      account.Id,
			LastOnlineAt:   curTime,
			TokenHash:      cryptohelpers.HashToken(token),
			TokenExpiresAt: curTime.Add(time.Minute * 10),
		}
		if err := w.dbw.Devices().Add(g.Request.Context(), &device); err != nil {
			g.Error(fmt.Errorf("failed to add device: %w", err))
			g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
			return
		}

		if !w.debugMode {
			g.SetSameSite(http.SameSiteLaxMode)
		}

		// TODO: Make domain configurable
		g.SetCookie("token", base64.StdEncoding.EncodeToString(token), 60*60*24*60, "/", "", !w.debugMode, true)
		g.SetCookie("device_id", device.Id, 60*60*24*60, "/", "", !w.debugMode, false)
		g.JSON(http.StatusOK, ResponseLogin{
			AccountId: account.Id,
			Email:     account.Email,
			Name:      account.Name,
			Role:      account.Role,
		})
		return
	}

	totpAttempt := entities.TOTPAttempt{
		Id:        uuid.NewV7().String(),
		AccountId: account.Id,
		ExpiresAt: time.Now().Add(time.Minute * 5),
	}
	err = w.dbw.TOTPsAttempts().Add(g.Request.Context(), &totpAttempt)
	if err != nil {
		g.Error(fmt.Errorf("failed to add totp attempt: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}
	g.SetCookie("totp_attempt_id", totpAttempt.Id, int(time.Until(totpAttempt.ExpiresAt)), "/", "", !w.debugMode, true)
	g.Status(http.StatusNoContent)
}

func (w *AuthWrapper) Logout(g *gin.Context) {
	deviceId, _ := g.Cookie("device_id")
	err := w.dbw.Devices().RemoveById(g.Request.Context(), deviceId)
	if err != nil {
		g.Error(fmt.Errorf("failed to remove device by id: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}
	g.SetCookie("token", "", -1, "/", "", !w.debugMode, true)
	g.SetCookie("device_id", "", -1, "/", "", !w.debugMode, false)
	g.Status(http.StatusNoContent)
}

func (w *AuthWrapper) LoginWithTOTP(g *gin.Context) {
	// TODO: implement me
	panic("implement me")
}

func (w *AuthWrapper) SetupTOTPInit(g *gin.Context) {
	// TODO: implement me
	panic("implement me")
}

func (w *AuthWrapper) SetupTOTPConfirm(g *gin.Context) {
	// TODO: implement me
	panic("implement me")
}
