package app

import (
	"context"
	"fmt"
	"goVkMessanger/internal/config"
	"goVkMessanger/internal/http/handler"
	"goVkMessanger/internal/platform/db"
	"goVkMessanger/internal/repository/postgres"
	"goVkMessanger/internal/service"
	"goVkMessanger/internal/ws"
	"net/http"
	"time"
)

func Run(ctx context.Context) error {
	cfg := config.Load()

	pool, err := db.NewPool(
		ctx,
		cfg.PostgresDSN(),
	)
	if err != nil {
		return err
	}

	defer pool.Close()

	hub := ws.NewHub()

	userRepo := postgres.NewUserRepo(pool)
	chatRepo := postgres.NewChatRepo(pool)
	messageRepo := postgres.NewMessageRepo(pool)
	postRepo := postgres.NewPostRepo(pool)

	userSvc := service.NewUserService(userRepo)
	authSvc := service.NewAuthService(userRepo, "my-super-secret-key")

	chatSvc := service.NewChatService(
		chatRepo,
		userRepo,
	)

	messageSvc := service.NewMessageService(
		messageRepo,
		chatRepo,
	)

	postSvc := service.NewPostService(
		postRepo,
	)

	userHandler := handler.NewUserHandler(
		userSvc,
	)

	authHandler := handler.NewAuthHandler(
		authSvc,
	)

	chatHandler := handler.NewChatHandler(
		chatSvc,
	)

	messageHandler := handler.NewMessageHandler(
		messageSvc,
		hub,
	)

	wsHandler := handler.NewWSHandler(
		hub,
	)

	postHandler := handler.NewPostHandler(
		postSvc,
	)

	router := setupRoutes(userHandler, authHandler, chatHandler, messageHandler, wsHandler, postHandler)

	srv := &http.Server{
		Addr:        ":" + cfg.AppPort,
		Handler:     router,
		ReadTimeout: 5 * time.Second,
	}

	fmt.Println(
		"Server running on:",
		srv.Addr,
	)

	return srv.ListenAndServe()

}
