package httpapi

import (
	"errors"
	"net/http"

	"lyra/internal/priority"
)

func (s *Server) handleSourcePriorityGet(w http.ResponseWriter, r *http.Request, _ session) {
	writeJSON(w, http.StatusOK, priority.Load(s.Cfg))
}

func (s *Server) handleSourcePriorityPut(w http.ResponseWriter, r *http.Request, _ session) {
	var req priority.Request
	if err := decodeJSON(w, r, &req, 64<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	res, err := priority.Save(s.Cfg, req)
	if err != nil {
		var ve *priority.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "invalid_source_priority", "message": ve.Message,
				"details": map[string]any{"field": ve.Field, "message": ve.Message},
			})
			return
		}
		writeErr(w, http.StatusInternalServerError, "source_priority_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
