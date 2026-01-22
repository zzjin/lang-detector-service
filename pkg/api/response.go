package api

// APIResponse represents a unified API response structure
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// DetectResult represents the detection result
type DetectResult struct {
	Language   string    `json:"language"`
	Confidence *float64  `json:"confidence,omitempty"`
	Evidence   *Evidence `json:"evidence,omitempty"`
}

// Evidence represents detection evidence
type Evidence struct {
	Files  []string `json:"files,omitempty"`
	Reason string   `json:"reason"`
}

// LanguageList represents the list of supported languages
type LanguageList struct {
	Languages []string `json:"languages"`
}

// Success creates a success response
func Success(code int, message string, data interface{}) *APIResponse {
	return &APIResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// Error creates an error response
func Error(code int, message string, errDetail string) *APIResponse {
	return &APIResponse{
		Code:    code,
		Message: message,
		Error:   errDetail,
	}
}

// HTTP Status Codes and Messages
const (
	CodeSuccess         = 0
	CodeValidationError = 400
	CodeGitError        = 500
	CodeDetectionError  = 500

	MsgSuccess         = "success"
	MsgValidationError = "validation_error"
	MsgGitError        = "git_error"
	MsgDetectionError  = "detection_error"
)
