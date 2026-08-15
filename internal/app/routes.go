package app

import (
	"goVkMessanger/internal/http/handler"
	"goVkMessanger/internal/http/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func setupRoutes(
	userHandler *handler.UserHandler,
	authHandler *handler.AuthHandler,
	chatHandler *handler.ChatHandler,
	messageHandler *handler.MessageHandler,
	wsHandler *handler.WSHandler,
	postHandler *handler.PostHandler,
) http.Handler {

	r := chi.NewRouter()

	r.Use(middleware.Recover)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS)

	r.Get(
		"/health",
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
		},
	)

	r.Route(
		"/api/v1",
		func(r chi.Router) {
			authHandler.Register(r)
			userHandler.Register(r)
			chatHandler.Register(r)
			messageHandler.Register(r)
			wsHandler.Register(r)
			postHandler.Register(r)
		},
	)

	return r

}
