package profile

import (
	"net/http"

	"github.com/osugodbless/forum-backend/internal/platform/database"
	"github.com/osugodbless/forum-backend/internal/platform/jsonutil"
)

type Module struct {
	Service     *ProfileService
	httpHandler *Handler
}

type Deps struct {
	Responder *jsonutil.Responder
	DB        database.DBTX
}

func New(d Deps) *Module {
	store := NewProfileModel(d.DB)

	profileService := NewProfileService(store)
	profileHandler := NewHandler(profileService, d.Responder)

	return &Module{
		Service:     profileService,
		httpHandler: profileHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.httpHandler.RegisterProfileRoutes(mux)
}
