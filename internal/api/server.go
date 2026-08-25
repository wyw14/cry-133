package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wyw14/cry-133/internal/service"
)

type Server struct {
	runtime *service.Runtime
	router  chi.Router
}

func NewServer(runtime *service.Runtime) (*Server, error) {
	if runtime == nil {
		return nil, errors.New("runtime is required")
	}
	server := &Server{runtime: runtime, router: chi.NewRouter()}
	server.routes()
	return server, nil
}

func (server *Server) routes() {
	server.router.Use(middleware.RequestID)
	server.router.Use(middleware.RealIP)
	server.router.Use(middleware.Recoverer)
	server.router.Use(middleware.Timeout(15 * time.Second))
	server.router.Get("/healthz", server.health)
	server.router.Route("/api", func(router chi.Router) {
		router.Get("/operations", server.operations)
		router.Post("/operations", server.startOperation)
		router.Post("/operations/{operationID}/abort", server.abortOperation)
		router.Post("/operations/{operationID}/vacuum/retry", server.retryVacuum)
		router.Post("/operations/{operationID}/pressure", server.confirmPressure)
		router.Post("/operations/{operationID}/plasma", server.startPlasma)
		router.Post("/operations/{operationID}/gas", server.advanceGas)
		router.Post("/operations/{operationID}/endpoint/window", server.bindEndpointWindow)
		router.Get("/operations/{operationID}/endpoint/window", server.endpointWindow)
		router.Delete("/operations/{operationID}/endpoint/window", server.resetEndpointWindow)
		router.Post("/operations/{operationID}/endpoint/sample", server.observeEndpoint)
		router.Post("/operations/{operationID}/endpoint/complete", server.completeEndpoint)
		router.Get("/equipment", server.equipment)
		router.Post("/equipment/{chamberID}/clean", server.cleanChamber)
		router.Post("/equipment/{chamberID}/baseline", server.recordBaseline)
		router.Get("/interlocks", server.interlocks)
		router.Get("/incidents", server.incidents)
		router.Get("/events", server.events)
		router.Get("/recovery", server.recovery)
		router.Get("/recovery/snapshot", server.recoverySnapshot)
		router.Post("/recovery/chambers", server.restoreChambers)
		router.Post("/recovery/incidents", server.recoveryIncident)
	})
}

func (server *Server) Handler() http.Handler {
	return server.router
}

func (server *Server) health(writer http.ResponseWriter, request *http.Request) {
	if err := server.runtime.Healthy(); err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"status":     "ok",
		"uptime_ms":  server.runtime.Uptime().Milliseconds(),
		"request_id": middleware.GetReqID(request.Context()),
	})
}
