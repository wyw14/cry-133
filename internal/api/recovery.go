package api

import (
	"net/http"
)

func (server *Server) recovery(writer http.ResponseWriter, request *http.Request) {
	report, err := server.runtime.RecoveryReport()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, report)
}
