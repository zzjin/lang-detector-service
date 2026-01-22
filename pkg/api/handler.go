package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/labring/lang-detector-service/pkg/service"
)

// Handler represents the HTTP handler
type Handler struct {
	detectorService *service.DetectorService
}

// NewHandler creates a new Handler instance
func NewHandler(detectorService *service.DetectorService) *Handler {
	return &Handler{
		detectorService: detectorService,
	}
}

// writeJSON writes a JSON response
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func isValidGitURL(path string) bool {
	if path == "" {
		return false
	}
	return strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") ||
		strings.HasPrefix(path, "git@")
}

func (h *Handler) validateGitPath(path string, w http.ResponseWriter) bool {
	if path == "" {
		writeJSON(w, http.StatusBadRequest, Error(
			CodeValidationError,
			MsgValidationError,
			"path is required",
		))
		return false
	}

	if !isValidGitURL(path) {
		writeJSON(w, http.StatusBadRequest, Error(
			CodeValidationError,
			MsgValidationError,
			"path must be a valid Git URL (http://, https://, or git@)",
		))
		return false
	}

	return true
}

func (h *Handler) handleDetectionError(err error, w http.ResponseWriter) {
	var code int
	var msg string
	switch err.Error() {
	case "no supported language detected":
		code = CodeDetectionError
		msg = MsgDetectionError
	default:
		if strings.Contains(err.Error(), "failed to p") {
			code = CodeGitError
			msg = MsgGitError
		} else {
			code = CodeDetectionError
			msg = MsgDetectionError
		}
	}

	writeJSON(w, http.StatusInternalServerError, Error(
		code,
		msg,
		err.Error(),
	))
}

func (h *Handler) detect(path, ref string, explain bool, w http.ResponseWriter) {
	if !h.validateGitPath(path, w) {
		return
	}

	result, err := h.detectorService.DetectLanguageWithDetails(path, ref)
	if err != nil {
		h.handleDetectionError(err, w)
		return
	}

	detectResult := &DetectResult{
		Language: result.Language,
	}

	if explain {
		detectResult.Confidence = &result.Confidence
		detectResult.Evidence = &Evidence{
			Files:  result.Evidence.Files,
			Reason: result.Evidence.Reason,
		}
	}

	writeJSON(w, http.StatusOK, Success(
		CodeSuccess,
		MsgSuccess,
		detectResult,
	))
}

// DetectLanguagePOST handles POST /api/v1/detect
func (h *Handler) DetectLanguagePOST(w http.ResponseWriter, r *http.Request) {
	var req DetectRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, Error(
			CodeValidationError,
			MsgValidationError,
			err.Error(),
		))
		return
	}

	h.detect(req.Path, req.Ref, req.Explain, w)
}

// DetectLanguageGET handles GET /api/v1/detect
func (h *Handler) DetectLanguageGET(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	ref := r.URL.Query().Get("ref")
	explain := r.URL.Query().Get("explain") == "true"

	h.detect(path, ref, explain, w)
}

// GetLanguages handles GET /api/v1/languages
func (h *Handler) GetLanguages(w http.ResponseWriter, r *http.Request) {
	languages := h.detectorService.GetSupportedLanguages()

	writeJSON(w, http.StatusOK, Success(
		CodeSuccess,
		MsgSuccess,
		&LanguageList{Languages: languages},
	))
}
