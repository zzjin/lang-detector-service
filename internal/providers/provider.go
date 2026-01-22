package providers

import (
	"fmt"

	"github.com/labring/lang-detector-service/internal/types"
)

// Provider is a configuration-driven language detector
type Provider struct {
	config LanguageConfig
}

// NewProvider creates a new Provider
func NewProvider(language string) *Provider {
	config, ok := GetLanguageConfig(language)
	if !ok {
		config = LanguageConfig{
			Name:          language,
			Language:      language,
			Priority:      90,
			KeyIndicators: make(map[string]int),
			MinConfidence: 0.5,
		}
	}
	return &Provider{config: config}
}

// GetName returns the provider name
func (p *Provider) GetName() string {
	return p.config.Name
}

// GetLanguage returns the provider language
func (p *Provider) GetLanguage() string {
	return p.config.Language
}

// GetPriority returns the provider priority
func (p *Provider) GetPriority() int {
	return p.config.Priority
}

// Detect detects if project uses this language
func (p *Provider) Detect(
	projectPath string,
	files []types.FileInfo,
	gitHandler interface{},
) (*types.DetectResult, error) {
	// Check for fallback extensions first (e.g., if we find *.py, it's python)
	if len(p.config.FallbackExtensions) > 0 {
		for _, ext := range p.config.FallbackExtensions {
			if HasMatchingFile(files, "*"+ext) {
				// Found a source file with language-specific extension
				evidence := p.buildFallbackEvidence(files, ext)
				return &types.DetectResult{
					Matched:    true,
					Confidence: 1.0, // High confidence for source file detection
					Language:   p.config.Language,
					Evidence:   evidence,
				}, nil
			}
		}
	}

	// Fall back to normal indicator-based detection
	indicators := p.buildIndicators(files)
	maxThreshold := p.config.CalculateMaxWeightThreshold()
	confidence := CalculateConfidenceWithThreshold(indicators, maxThreshold)

	detected := confidence >= p.config.MinConfidence

	if !detected {
		return &types.DetectResult{
			Matched:    false,
			Confidence: confidence,
			Language:   "",
			Evidence:   types.Evidence{},
		}, nil
	}

	evidence := p.buildEvidence(files, indicators)

	return &types.DetectResult{
		Matched:    true,
		Confidence: confidence,
		Language:   p.config.Language,
		Evidence:   evidence,
	}, nil
}

// buildIndicators builds confidence indicators from file detection
func (p *Provider) buildIndicators(files []types.FileInfo) []types.ConfidenceIndicator {
	var indicators []types.ConfidenceIndicator

	for pattern, weight := range p.config.KeyIndicators {
		satisfied := HasMatchingFile(files, pattern)
		indicators = append(indicators, types.ConfidenceIndicator{
			Weight:    weight,
			Satisfied: satisfied,
			Pattern:   pattern, // Add pattern to ConfidenceIndicator
		})
	}

	return indicators
}

// buildEvidence builds detection evidence from matched files
func (p *Provider) buildEvidence(
	files []types.FileInfo,
	indicators []types.ConfidenceIndicator,
) types.Evidence {
	var evidenceFiles []string

	// Use pattern from indicator to match correctly
	for _, indicator := range indicators {
		if indicator.Satisfied && indicator.Pattern != "" {
			matchedFiles := GetMatchingFiles(files, indicator.Pattern)
			for _, f := range matchedFiles {
				isDuplicate := false
				for _, existing := range evidenceFiles {
					if existing == f.Path {
						isDuplicate = true
						break
					}
				}
				if !isDuplicate {
					evidenceFiles = append(evidenceFiles, f.Path)
				}
				if len(evidenceFiles) >= 10 {
					break
				}
			}
			if len(evidenceFiles) >= 10 {
				break
			}
		}
	}

	reason := fmt.Sprintf("Detected %s project based on: ", p.config.Language)
	if len(evidenceFiles) > 0 {
		for i, file := range evidenceFiles {
			if i > 0 {
				reason += ", "
			}
			reason += file
		}
	} else {
		reason += "detected indicators"
	}

	return types.Evidence{
		Files:  evidenceFiles,
		Reason: reason,
	}
}

// buildFallbackEvidence builds evidence when detected via fallback extension
func (p *Provider) buildFallbackEvidence(files []types.FileInfo, ext string) types.Evidence {
	var evidenceFiles []string

	// Find all files with the matching extension
	pattern := "*" + ext
	matchedFiles := GetMatchingFiles(files, pattern)
	for i, f := range matchedFiles {
		evidenceFiles = append(evidenceFiles, f.Path)
		if i >= 4 { // Limit to 5 files as evidence
			break
		}
	}

	reason := fmt.Sprintf("Detected %s project based on source file: %s", p.config.Language, ext)
	if len(evidenceFiles) > 1 {
		reason = fmt.Sprintf("Detected %s project based on source files (%s)", p.config.Language, ext)
	}

	return types.Evidence{
		Files:  evidenceFiles,
		Reason: reason,
	}
}
