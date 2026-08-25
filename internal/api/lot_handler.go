package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/service"
)

type abortRequest struct {
	Reason string `json:"reason"`
}

func (server *Server) operations(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"operations": server.runtime.Operations()})
}

func (server *Server) startOperation(writer http.ResponseWriter, request *http.Request) {
	var input service.StartRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	result, err := server.runtime.StartOperation(request.Context(), input)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, result)
}

func (server *Server) abortOperation(writer http.ResponseWriter, request *http.Request) {
	operationID, err := model.ParseIdentity(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input abortRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Reason == "" {
		writeError(writer, http.StatusBadRequest, errors.New("abort reason is required"))
		return
	}
	state, err := server.runtime.Abort(operationID, input.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}
