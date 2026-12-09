package auth

import (
	"net/http"

	"github.com/osugodbless/forum-backend/internal/auth/adapters/postgres"
	"github.com/osugodbless/forum-backend/internal/auth/adapters/restapi"
	"github.com/osugodbless/forum-backend/internal/auth/domain"
	"github.com/osugodbless/forum-backend/internal/platform/database"
	"github.com/osugodbless/forum-backend/internal/platform/jsonutil"
)

type Module struct {
	httpHandler *restapi.Handler
}

type Deps struct {
	Responder *jsonutil.Responder
	DB        database.DBTX
}

func New(d Deps) *Module {
	store := postgres.NewUserModel(d.DB)

	authService := domain.NewAuthService(store)
	authHandler := restapi.NewHandler(authService, d.Responder)

	return &Module{httpHandler: authHandler}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.httpHandler.RegisterAuthRoutes(mux)
}
