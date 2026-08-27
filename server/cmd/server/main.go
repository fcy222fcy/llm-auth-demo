package main

import (
	"context"
	"llm-auth-demo/server/internal/account"
	"llm-auth-demo/server/internal/config"
	"llm-auth-demo/server/internal/httpapi"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	c, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	db, e := store.Open(context.Background(), c.DatabasePath)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	var m moderation.Moderator = moderation.Fake{}
	if os.Getenv("APP_ENV") != "test" {
		m = moderation.Client{BaseURL: c.LLMBaseURL, APIKey: c.LLMAPIKey, Model: c.LLMModel, HTTP: &http.Client{Timeout: c.LLMTimeout}}
	}
	users := store.UserRepository{DB: db}
	if e = account.EnsureAdmin(context.Background(), users, c.AdminUsername, c.AdminPassword); e != nil {
		log.Fatal(e)
	}
	svc := account.Service{Users: users, Sessions: store.SessionRepository{DB: db}, Moderator: m, TTL: c.SessionTTL}
	s := &http.Server{Addr: c.Addr, Handler: httpapi.NewRouter(httpapi.Dependencies{Accounts: svc, CookieSecure: c.CookieSecure, WebDistDir: c.WebDistDir, AppEnv: c.AppEnv, SessionTTL: c.SessionTTL}), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Shutdown(shutdown); err != nil {
		log.Print(err)
	}
}
