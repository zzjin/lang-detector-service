package api

// DetectRequest represents a language detection request
type DetectRequest struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Explain bool   `json:"explain"`
}
