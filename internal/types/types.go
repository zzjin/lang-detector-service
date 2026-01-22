package types

import (
	"fmt"
)

// Evidence represents detection evidence
type Evidence struct {
	Files  []string `json:"files,omitempty"`
	Reason string   `json:"reason,omitempty"`
}

// DetectResult represents the result of project detection
type DetectResult struct {
	Matched    bool     `json:"matched"`
	Confidence float64  `json:"confidence"`
	Evidence   Evidence `json:"evidence"`
	Language   string   `json:"language"`
}

// GitRepository represents a Git repository
type GitRepository struct {
	URL string  `json:"url"`
	Ref *string `json:"ref,omitempty"`
}

// FileInfo represents file information
type FileInfo struct {
	Path        string  `json:"path"`
	Name        string  `json:"name"`
	IsDirectory bool    `json:"isDirectory"`
	Size        *int64  `json:"size,omitempty"`
	Extension   *string `json:"extension,omitempty"`
}

// DetectorError represents a custom error for language detection
type DetectorError struct {
	Message string
	Code    string
	Details interface{}
}

// ConfidenceIndicator confidence indicator
type ConfidenceIndicator struct {
	Weight    int    `json:"weight"`
	Satisfied bool   `json:"satisfied"`
	Pattern   string `json:"pattern,omitempty"` // Add pattern field
}

// ScanOptions represents scanning configuration
type ScanOptions struct {
	Depth    int `json:"depth"`
	MaxFiles int `json:"maxFiles"`
}

// Error codes
const (
	ErrorCodeGitError     = "GIT_ERROR"
	ErrorCodeCloneError   = "CLONE_ERROR"
	ErrorCodeTempDirError = "TEMP_DIR_ERROR"
	ErrorCodeScanError    = "SCAN_ERROR"
)

func (e *DetectorError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewDetectorError creates a new DetectorError
func NewDetectorError(message, code string, details interface{}) *DetectorError {
	return &DetectorError{
		Message: message,
		Code:    code,
		Details: details,
	}
}

// SupportedLanguage represents supported programming languages
type SupportedLanguage string

const (
	LanguageNode       SupportedLanguage = "node"
	LanguagePython     SupportedLanguage = "python"
	LanguageJava       SupportedLanguage = "java"
	LanguageGo         SupportedLanguage = "go"
	LanguagePHP        SupportedLanguage = "php"
	LanguageRuby       SupportedLanguage = "ruby"
	LanguageDeno       SupportedLanguage = "deno"
	LanguageRust       SupportedLanguage = "rust"
	LanguageStaticfile SupportedLanguage = "staticfile"
	LanguageShell      SupportedLanguage = "shell"
)
