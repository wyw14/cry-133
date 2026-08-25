package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-133/internal/chamber"
	cleaning "github.com/wyw14/cry-133/internal/clean"
	"github.com/wyw14/cry-133/internal/model"
)

type pressureRequest struct {
	Sources map[string]float64 `json:"sources"`
}

type plasmaRequest struct {
	Capacity int `json:"capacity"`
}

type gasRequest struct {
	LineID string  `json:"line_id"`
	Flow   float64 `json:"flow"`
}

type windowRequest struct {
	Threshold float64 `json:"threshold"`
	DwellMS   int64   `json:"dwell_ms"`
	MaxGapMS  int64   `json:"max_gap_ms"`
}

type sampleRequest struct {
	SourceID string  `json:"source_id"`
	Value    float64 `json:"value"`
	Trace    any     `json:"trace"`
}

type cleanRequest struct {
	Mode           cleaning.Mode `json:"mode"`
	RecipeRevision uint64        `json:"recipe_revision"`
}

type baselineRequest struct {
	RecipeID       string         `json:"recipe_id"`
	RecipeRevision uint64         `json:"recipe_revision"`
	LotID          model.Identity `json:"lot_id"`
	Mean           float64        `json:"mean"`
}

type recoveryIncidentRequest struct {
	Message string `json:"message"`
}

func operationID(request *http.Request) (model.Identity, error) {
	return model.ParseIdentity(chi.URLParam(request, "operationID"))
}

func (server *Server) retryVacuum(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	if err == nil {
		var command any
		command, err = server.runtime.RetryVacuum(id)
		if err == nil {
			writeJSON(writer, http.StatusOK, command)
			return
		}
	}
	writeError(writer, http.StatusConflict, err)
}

func (server *Server) confirmPressure(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input pressureRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		var state any
		state, err = server.runtime.ConfirmPressure(id, input.Sources)
		if err == nil {
			writeJSON(writer, http.StatusOK, state)
			return
		}
	}
	writeError(writer, http.StatusConflict, err)
}

func (server *Server) startPlasma(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input plasmaRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		var lease any
		lease, err = server.runtime.StartPlasma(id, input.Capacity)
		if err == nil {
			writeJSON(writer, http.StatusOK, lease)
			return
		}
	}
	writeError(writer, http.StatusConflict, err)
}

func (server *Server) advanceGas(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input gasRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		err = server.runtime.AdvanceGas(id, input.LineID, input.Flow)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "switched"})
}

func (server *Server) bindEndpointWindow(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input windowRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		err = server.runtime.BindEndpointWindow(id, input.Threshold, time.Duration(input.DwellMS)*time.Millisecond, time.Duration(input.MaxGapMS)*time.Millisecond)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]string{"status": "bound"})
}

func (server *Server) endpointWindow(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	if err == nil {
		var view any
		view, err = server.runtime.EndpointWindow(id)
		if err == nil {
			writeJSON(writer, http.StatusOK, view)
			return
		}
	}
	writeError(writer, http.StatusNotFound, err)
}

func (server *Server) resetEndpointWindow(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	if err == nil {
		err = server.runtime.ResetEndpointWindow(id)
	}
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "reset"})
}

func (server *Server) observeEndpoint(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input sampleRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		var reached bool
		reached, err = server.runtime.ObserveEndpoint(id, input.SourceID, input.Value)
		if err == nil {
			writeJSON(writer, http.StatusOK, map[string]bool{"reached": reached})
			return
		}
	}
	writeError(writer, http.StatusConflict, err)
}

func (server *Server) completeEndpoint(writer http.ResponseWriter, request *http.Request) {
	id, err := operationID(request)
	var input sampleRequest
	if err == nil {
		err = decodeJSON(request, &input)
	}
	if err == nil {
		err = server.runtime.CompleteEndpointSample(id, input.SourceID, input.Value, input.Trace)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "complete"})
}

func (server *Server) cleanChamber(writer http.ResponseWriter, request *http.Request) {
	var input cleanRequest
	err := decodeJSON(request, &input)
	if err == nil {
		var state any
		state, err = server.runtime.CleanChamber(chi.URLParam(request, "chamberID"), input.Mode, input.RecipeRevision)
		if err == nil {
			writeJSON(writer, http.StatusOK, state)
			return
		}
	}
	writeError(writer, http.StatusConflict, err)
}

func (server *Server) recordBaseline(writer http.ResponseWriter, request *http.Request) {
	var input baselineRequest
	err := decodeJSON(request, &input)
	if err == nil {
		err = server.runtime.RecordBaseline(chi.URLParam(request, "chamberID"), input.RecipeID, input.RecipeRevision, input.LotID, input.Mean)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]string{"status": "recorded"})
}

func (server *Server) recoverySnapshot(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := server.runtime.LoadSnapshot()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}

func (server *Server) restoreChambers(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Chambers []chamber.State `json:"chambers"`
	}
	err := decodeJSON(request, &input)
	if err == nil {
		err = server.runtime.RestoreChambers(input.Chambers)
	}
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]int{"restored": len(input.Chambers)})
}

func (server *Server) recoveryIncident(writer http.ResponseWriter, request *http.Request) {
	var input recoveryIncidentRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, server.runtime.RecoveryIncident(input.Message))
}
