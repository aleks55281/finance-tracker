package app

import (
	"github.com/aleks55281/finance-tracker.git/internal/postgres"
	"github.com/aleks55281/finance-tracker.git/internal/service"
	transport "github.com/aleks55281/finance-tracker.git/internal/transport/handlers"
	"github.com/aleks55281/finance-tracker.git/pkg/datab"
	"github.com/aleks55281/finance-tracker.git/pkg/hasher"
	"log/slog"
	"net/http"
)

func RunServer() {
	db, err := datab.ConPostgDatab(datab.PostgrDatab{
		Host:     "127.0.0.1",
		Port:     "5432",
		User:     "postgres",
		Dbname:   "financetracker",
		Password: "goLANGninja",
		Sslmode:  "disable",
	})
	if err != nil {
		slog.Error("database dont downoload")
	}
	users := postgres.NewUsers(db)
	newHash := hasher.NewHasherSha1("Nozdrin")

	auth := service.NewAuthService(users, newHash)
	handler := transport.NewHandler(auth)
	mux := handler.InitRouter()
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server dont starting", "error", err)
	}
}
