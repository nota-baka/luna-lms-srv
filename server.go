package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"Luna.LMS/server/api"
	apiv1 "Luna.LMS/server/api/v1"
	"Luna.LMS/server/config"
	"Luna.LMS/server/db"
	"Luna.LMS/server/db/postgres"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	conf, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	dbw, err := prepareDB(&conf.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer func(dbw db.DB) {
		if err := dbw.Close(); err != nil {
			log.Fatal(err)
		}
	}(dbw)

	apiw, err := prepareAPI(dbw, conf.Server.Mode)
	if err != nil {
		log.Fatal(err)
	}

	server := prepareServer(&conf.Server, apiw)

	// TODO: add support for SSL/TLS
	err = server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
	defer func(server *http.Server) {
		if err := server.Close(); err != nil {
			log.Fatal(err)
		}
	}(server)
}

func prepareDB(c *config.DatabaseConfig) (db.DB, error) {
	switch c.Type {
	case config.DatabaseTypePostgres:
		postgres, err := postgres.NewPostgresWrapper(&c.Postgres)
		if err != nil {
			return nil, fmt.Errorf("failed to prepare database handler: %w", err)
		}
		return postgres, err
	default:
		return nil, fmt.Errorf("failed to prepare database handler: unhandled database type %q", c.Type)
	}
}

func prepareAPI(dbw db.DB, serverMode config.ServerMode) (api.API, error) {
	// NOTE: change in future if API gets new version
	api, err := apiv1.NewAPIv1Wrapper(dbw, serverMode)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare API: %wuassd")
	}
	return api, nil
}

func prepareServer(c *config.ServerConfig, apiw api.API) *http.Server {
	g := gin.Default()

	// TODO: Rewrite to not use hard-coded values
	g.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"Content-Lenght"},
		MaxAge:           12 * time.Hour,
	}))

	// Service API
	g.GET("/api/v1/srv/ping", apiw.Srv().Ping)

	// Auth API
	g.POST("/api/v1/auth/login", apiw.Auth().Login)
	g.POST("/api/v1/auth/logout", apiw.Middleware().Authenticator(), apiw.Auth().Logout)

	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", c.Port),
		Handler:      g,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	return s
}
