package service

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/labring/lang-detector-service/internal/database"
	"github.com/labring/lang-detector-service/internal/detector"
	"github.com/labring/lang-detector-service/internal/git"
	"github.com/labring/lang-detector-service/internal/types"
)

// DetectorService is the main service for language detection
type DetectorService struct {
	gitHandler      *git.GitHandler
	detectionEngine *detector.DetectionEngine
	cache           *database.Cache
}

// NewDetectorService creates a new DetectorService instance
func NewDetectorService(cache *database.Cache) *DetectorService {
	return &DetectorService{
		gitHandler:      git.NewGitHandler(),
		detectionEngine: detector.NewDetectionEngine(),
		cache:           cache,
	}
}

// DetectLanguageWithDetails detects language and returns full details.
// Callers decide which fields to expose in responses.
func (d *DetectorService) DetectLanguageWithDetails(path string, ref string) (*types.DetectResult, error) {
	ctx := context.Background()

	// Try to get from stored result first (if database is enabled)
	if d.cache != nil {
		cachedResult, err := d.cache.Get(ctx, path, ref)
		if err != nil {
			log.Printf("DB lookup error (continuing without DB): %v", err)
		} else if cachedResult != nil {
			log.Printf("DB hit for repo=%s ref=%s", path, ref)
			return &types.DetectResult{
				Matched:    true,
				Confidence: cachedResult.Confidence,
				Evidence:   cachedResult.Evidence,
				Language:   cachedResult.Language,
			}, nil
		}
	}

	log.Printf("DB miss for repo=%s ref=%s, performing detection", path, ref)

	// Cache miss or cache disabled, perform detection
	projectPath, err := d.gitHandler.PrepareProject(path)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare project: %w", err)
	}
	defer d.cleanup(projectPath)

	scanOptions := &types.ScanOptions{
		Depth:    5,
		MaxFiles: 1000,
	}
	files, err := d.gitHandler.ScanProject(projectPath, scanOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to scan project: %w", err)
	}

	result, err := d.doDetect(projectPath, files)
	if err != nil {
		return nil, err
	}

	// Store result in DB (if enabled)
	if d.cache != nil && result != nil {
		if err := d.cache.Set(ctx, path, ref, result); err != nil {
			log.Printf("DB store error (continuing without persistence): %v", err)
		} else {
			log.Printf("Stored result for repo=%s ref=%s", path, ref)
		}
	}

	return result, nil
}

// GetSupportedLanguages returns a list of supported languages
func (d *DetectorService) GetSupportedLanguages() []string {
	providers := d.detectionEngine.GetAvailableProviders()
	return providers
}

func (d *DetectorService) doDetect(projectPath string, files []*types.FileInfo) (*types.DetectResult, error) {
	fileInfos := make([]types.FileInfo, len(files))
	for i, file := range files {
		fileInfos[i] = *file
	}

	// Detection engine now always returns full evidence.
	detectResult, err := d.detectionEngine.Detect(projectPath, fileInfos, d.gitHandler)
	if err != nil {
		return nil, fmt.Errorf("detection failed: %w", err)
	}

	if detectResult == nil || detectResult.Language == "" {
		return nil, fmt.Errorf("no supported language detected")
	}

	return detectResult, nil
}

// cleanup removes temporary directories
func (d *DetectorService) cleanup(projectPath string) {
	tempDir := os.TempDir()
	if len(projectPath) > len(tempDir) && projectPath[:len(tempDir)] == tempDir {
		os.RemoveAll(projectPath)
	}
}
