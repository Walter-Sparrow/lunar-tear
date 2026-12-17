package main

import (
	"log"
	"net/http"

	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/service"
	"lunar-tear/server/internal/store"
)

func startWeb(listen string, users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *http.Server {
	srv := &http.Server{
		Addr:    listen,
		Handler: service.NewPanelMissionWebServer(users, sessions, holder).Handler(),
	}

	log.Printf("[web] panel mission API listening on %s", listen)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[web] listener failed: %v", err)
		}
	}()

	return srv
}
