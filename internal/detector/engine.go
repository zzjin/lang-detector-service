package detector

import (
	"sort"

	"github.com/labring/lang-detector-service/internal/providers"
	"github.com/labring/lang-detector-service/internal/types"
)

// DetectionEngine detection engine - simplified version
// Uses configuration-driven providers for all languages
type DetectionEngine struct {
	providers map[string]*providers.Provider
}

// NewDetectionEngine creates a new detection engine
func NewDetectionEngine() *DetectionEngine {
	engine := &DetectionEngine{
		providers: make(map[string]*providers.Provider),
	}
	engine.initializeProviders()
	return engine
}

// initializeProviders initializes all language providers from configuration
func (e *DetectionEngine) initializeProviders() {
	configs := providers.GetAllLanguageConfigs()

	for language := range configs {
		provider := providers.NewProvider(language)
		e.providers[language] = provider
	}
}

// GetAvailableProviders gets all available provider names
func (e *DetectionEngine) GetAvailableProviders() []string {
	var names []string
	for name := range e.providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Detect detects the best matching language for a project
func (e *DetectionEngine) Detect(
	projectPath string,
	files []types.FileInfo,
	gitHandler interface{},
) (*types.DetectResult, error) {
	var bestResult *types.DetectResult

	// Sort providers by priority
	providerList := e.getProvidersByPriority()

	for _, provider := range providerList {
		result, err := provider.Detect(projectPath, files, gitHandler)
		if err != nil {
			// Skip providers that error
			continue
		}

		if result != nil && result.Matched {
			// Update best result if this one has higher confidence
			if bestResult == nil || result.Confidence > bestResult.Confidence {
				bestResult = result
			}
		}
	}

	return bestResult, nil
}

// getProvidersByPriority gets provider list sorted by priority
func (e *DetectionEngine) getProvidersByPriority() []*providers.Provider {
	var providerList []*providers.Provider
	for _, provider := range e.providers {
		providerList = append(providerList, provider)
	}

	// Sort by priority (smaller number means higher priority)
	sort.Slice(providerList, func(i, j int) bool {
		return providerList[i].GetPriority() < providerList[j].GetPriority()
	})

	return providerList
}
