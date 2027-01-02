package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"Luna.LMS/server/api"
	apiv1 "Luna.LMS/server/api/v1"
	"Luna.LMS/server/config"
	"Luna.LMS/server/db"
	"Luna.LMS/server/db/postgres"
	"Luna.LMS/server/entities"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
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

	server := prepareServer(&conf.Server, apiw, dbw)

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
		connURL := fmt.Sprintf(
			"postgres://%s:%s@%s:%d/%s",
			c.Postgres.User,
			c.Postgres.Password,
			c.Postgres.Host,
			c.Postgres.Port,
			c.Postgres.DatabaseName,
		)
		pool, err := pgxpool.New(context.Background(), connURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create postgresql connection pool: %w", err)
		}
		postgres, err := postgres.NewPostgresWrapper(pool)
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
		return nil, fmt.Errorf("failed to prepare api: %w", err)
	}
	return api, nil
}

func prepareServer(c *config.ServerConfig, apiw api.API, dbw db.DB) *http.Server {
	gin.DisableConsoleColor()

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

	// /api
	api := g.Group("/api")
	{
		// /api/v1
		v1 := api.Group("/v1")
		{
			// /api/v1/srv
			srv := v1.Group("/srv")
			srv.GET("ping", apiw.Srv().Ping)

			// /api/v1/auth
			auth := v1.Group("/auth")
			auth.POST("/login", apiw.Auth().Login)
			auth.POST("/logout", apiw.Middleware().Authenticator(), apiw.Auth().Logout)

			// /api/v1/account
			acc := v1.Group("/account")
			acc.Use(dbw.TxMiddleware(), apiw.Middleware().Authenticator())
			acc.GET("/:id/get", apiw.Account().GetById)
			acc.PATCH("/modify", apiw.Account().SelfModify)

			// /api/v1/course
			crs := v1.Group("/course")
			crs.Use(dbw.TxMiddleware(), apiw.Middleware().Authenticator())
			crs.GET("/:id/get", apiw.Course().GetById)
			crs.GET("/get/paged", apiw.Middleware().PagedQueryParamsValidator(), apiw.Course().GetPaged)

			// /api/v1/course/:id/participants
			part := crs.Group("/:id/participants")
			part.GET("/get/paged", apiw.Middleware().PagedQueryParamsValidator(), apiw.Course().GetParticipantsPaged)

			// /api/v1/course/:id/managers
			man := crs.Group("/:id/managers")
			man.GET("/get/paged", apiw.Middleware().PagedQueryParamsValidator(), apiw.Course().GetManagersPaged)

			// /api/v1/course/:id/task
			task := crs.Group("/:id/task")
			crs.Use(dbw.TxMiddleware(), apiw.Middleware().Authenticator())
			task.PUT("/add", apiw.Task().Add)
			task.GET("/get/paged", apiw.Middleware().PagedQueryParamsValidator(), apiw.Task().GetPaged)

			// /api/v1/admin
			admin := v1.Group("/admin")
			admin.Use(dbw.TxMiddleware(), apiw.Middleware().Authenticator(), apiw.Middleware().Authoriser(entities.AccountRoleModerator))
			{
				// /api/v1/admin/account
				acc := admin.Group("/account")
				acc.PUT("/add", apiw.Account().Add)
				acc.GET("/get/paged", apiw.Account().GetPaged)
				acc.PATCH("/:id/modify", apiw.Account().Modify)
				acc.DELETE("/:id/remove", apiw.Account().Remove)
				acc.POST("/:id/restore", apiw.Account().Restore)

				// /api/v1/admin/course
				crs := admin.Group("/course")
				crs.PUT("/add", apiw.Course().Add)
				crs.PATCH("/:id/modify", apiw.Course().Modify)
				crs.DELETE("/:id/remove", apiw.Course().Remove)
				crs.POST("/:id/restore", apiw.Course().Restore)

				// /api/v1/admin/course/:id/participants
				part := crs.Group("/:id/participants")
				part.PUT("/add", apiw.Course().AddParticipants)
				part.POST("/remove", apiw.Course().RemoveParticipants)

				// /api/v1/admin/course/:id/managers
				man := crs.Group("/:id/managers")
				man.PUT("/add", apiw.Course().AddManagers)
				man.POST("/remove", apiw.Course().RemoveManagers)
			}
		}
	}

	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", c.Port),
		Handler:      g,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	return s
}
