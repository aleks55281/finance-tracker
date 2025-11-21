package app

import (
	"database/sql"
	"github.com/aleks55281/finance-tracker.git/internal/postgres"
	"github.com/aleks55281/finance-tracker.git/internal/service"
	transport "github.com/aleks55281/finance-tracker.git/internal/transport/ handlers"
	"log/slog"
	"net/http"
)

func RunServer() {
	var d *sql.DB
	users := postgres.NewUsers(d)
	auth := service.NewAuthService(users)
	handler := transport.NewHandler(auth)
	mux := handler.InitRouter()
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server dont starting", "error", err)
	}
}
