package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labring/lang-detector-service/internal/detector"
	"github.com/labring/lang-detector-service/internal/git"
	"github.com/labring/lang-detector-service/internal/types"
	"github.com/labring/lang-detector-service/pkg/service"
)

const (
	railpackRepoURL = "https://github.com/railwayapp/railpack"
	railpackRepoDir = "railpack"
	outputDir       = "test_results"
)

var (
	detectorService *service.DetectorService
	examplesBaseDir string
)

// TestMain manages the test lifecycle
func TestMain(m *testing.M) {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get working directory: %v\n", err)
		os.Exit(1)
	}

	railpackPath := filepath.Join(wd, railpackRepoDir)
	examplesBaseDir = filepath.Join(railpackPath, "examples")

	// Initialize detector service (no cache for tests)
	detectorService = service.NewDetectorService(nil)

	if err := ensureRailpackRepo(railpackPath); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to prepare railpack repo: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	os.Exit(code)
}

// ensureRailpackRepo checks out the railpack repository locally for integration tests.
// If the repository already exists, it is reused; otherwise, a shallow clone is performed.
func ensureRailpackRepo(repoPath string) error {
	// Reuse existing clone when .git exists
	if info, err := os.Stat(repoPath); err == nil && info.IsDir() {
		if _, err := os.Stat(filepath.Join(repoPath, ".git")); err == nil {
			return nil
		}
		return fmt.Errorf("existing %s is not a git repository; remove it and re-run tests", repoPath)
	}

	cmd := exec.Command("git", "clone", "--depth", "1", railpackRepoURL, repoPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to clone railpack repo: %v: %s", err, strings.TrimSpace(string(output)))
	}

	if _, err := os.Stat(filepath.Join(repoPath, "examples")); err != nil {
		return fmt.Errorf("railpack repo missing examples directory at %s", filepath.Join(repoPath, "examples"))
	}

	return nil
}

// TestLanguageDetection tests language detection for all example directories
func TestLanguageDetection(t *testing.T) {
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Get all example directories
	exampleDirs, err := getExampleDirectories()
	if err != nil {
		t.Fatalf("Failed to get example directories: %v", err)
	}

	if len(exampleDirs) == 0 {
		t.Fatal("No example directories found")
	}

	t.Logf("Found %d example directories to test", len(exampleDirs))

	// Test each example directory
	successCount := 0
	failCount := 0
	results := make(map[string]*TestResult)

	for _, dir := range exampleDirs {
		t.Run(dir, func(t *testing.T) {
			result := testDirectory(t, dir)
			results[dir] = result

			if result.Success {
				successCount++
			} else {
				failCount++
			}

			// Write individual result file
			if err := writeResult(dir, result); err != nil {
				t.Errorf("Failed to write result for %s: %v", dir, err)
			}
		})
	}

	// Write summary report
	if err := writeSummary(results, successCount, failCount); err != nil {
		t.Errorf("Failed to write summary: %v", err)
	}

	t.Logf("\n=== Test Summary ===")
	t.Logf("Total: %d", len(exampleDirs))
	t.Logf("Success: %d", successCount)
	t.Logf("Failed: %d", failCount)
	t.Logf("Results written to: %s", outputDir)
}

// TestResult represents the result of testing a single directory
type TestResult struct {
	Directory    string          `json:"directory"`
	AbsolutePath string          `json:"absolute_path"`
	Success      bool            `json:"success"`
	Error        string          `json:"error,omitempty"`
	DetectResult *DetectResponse `json:"detect_result,omitempty"`
	Timestamp    time.Time       `json:"timestamp"`
	Duration     time.Duration   `json:"duration"`
}

// DetectRequest represents a language detection request
// DetectResponse represents the API response
type DetectResponse struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    *DetectResult `json:"data,omitempty"`
	Error   string        `json:"error,omitempty"`
}

// DetectResult represents the detection result
type DetectResult struct {
	Language   string    `json:"language"`
	Confidence float64   `json:"confidence"`
	Evidence   *Evidence `json:"evidence"`
}

// Evidence represents detection evidence
type Evidence struct {
	Files  []string `json:"files,omitempty"`
	Reason string   `json:"reason"`
}

// getExampleDirectories returns all directories under railpack/examples
func getExampleDirectories() ([]string, error) {
	entries, err := os.ReadDir(examplesBaseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read examples directory: %v", err)
	}

	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}

	return dirs, nil
}

// testDirectory tests language detection for a single directory
func testDirectory(t *testing.T, dirName string) *TestResult {
	startTime := time.Now()
	result := &TestResult{
		Directory: dirName,
		Timestamp: startTime,
	}

	// Get absolute path
	absPath, err := filepath.Abs(filepath.Join(examplesBaseDir, dirName))
	if err != nil {
		result.Error = fmt.Sprintf("Failed to get absolute path: %v", err)
		result.Duration = time.Since(startTime)
		return result
	}
	result.AbsolutePath = absPath

	// Call detection service using test helper
	detectResult, err := detectLanguageFromLocalPath(absPath)
	if err != nil {
		result.Error = fmt.Sprintf("Detection failed: %v", err)
		result.Duration = time.Since(startTime)
		return result
	}

	// Convert to response format for consistency
	detectResp := &DetectResponse{
		Code:    0,
		Message: "success",
		Data: &DetectResult{
			Language:   detectResult.Language,
			Confidence: detectResult.Confidence,
			Evidence: &Evidence{
				Files:  detectResult.Evidence.Files,
				Reason: detectResult.Evidence.Reason,
			},
		},
	}

	result.DetectResult = detectResp
	result.Duration = time.Since(startTime)

	// Check if detection was successful
	if detectResp.Code == 0 && detectResp.Data != nil {
		result.Success = true
		t.Logf("✓ %s: detected as %s (confidence: %.2f)",
			dirName, detectResp.Data.Language, detectResp.Data.Confidence)
	} else {
		result.Success = false
		result.Error = fmt.Sprintf("Detection failed: code=%d, message=%s, error=%s",
			detectResp.Code, detectResp.Message, detectResp.Error)
		t.Logf("✗ %s: %s", dirName, result.Error)
	}

	return result
}

// writeResult writes the test result to a JSON file
func writeResult(dirName string, result *TestResult) error {
	// Create output file path
	outputFile := filepath.Join(outputDir, dirName+".json")

	// Marshal to JSON with indentation
	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal result: %v", err)
	}

	// Write to file
	if err := os.WriteFile(outputFile, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}

	return nil
}

// SummaryReport represents the overall test summary
type SummaryReport struct {
	Timestamp     time.Time              `json:"timestamp"`
	TotalTests    int                    `json:"total_tests"`
	SuccessCount  int                    `json:"success_count"`
	FailCount     int                    `json:"fail_count"`
	SuccessRate   float64                `json:"success_rate"`
	Results       map[string]*TestResult `json:"results"`
	LanguageStats map[string]int         `json:"language_stats"`
}

// writeSummary writes the overall test summary
func writeSummary(results map[string]*TestResult, successCount, failCount int) error {
	total := successCount + failCount
	successRate := 0.0
	if total > 0 {
		successRate = float64(successCount) / float64(total) * 100
	}

	// Calculate language statistics
	languageStats := make(map[string]int)
	for _, result := range results {
		if result.Success && result.DetectResult != nil && result.DetectResult.Data != nil {
			lang := result.DetectResult.Data.Language
			languageStats[lang]++
		}
	}

	summary := SummaryReport{
		Timestamp:     time.Now(),
		TotalTests:    total,
		SuccessCount:  successCount,
		FailCount:     failCount,
		SuccessRate:   successRate,
		Results:       results,
		LanguageStats: languageStats,
	}

	// Write summary JSON
	jsonData, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal summary: %v", err)
	}

	outputFile := filepath.Join(outputDir, "summary.json")
	if err := os.WriteFile(outputFile, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write summary file: %v", err)
	}

	// Write summary text report
	return writeSummaryText(summary)
}

// writeSummaryText writes a human-readable summary report
func writeSummaryText(summary SummaryReport) error {
	outputFile := filepath.Join(outputDir, "summary.txt")
	f, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create summary text file: %v", err)
	}
	defer f.Close()

	// Write header
	fmt.Fprintf(f, "Language Detection Integration Test Summary\n")
	fmt.Fprintf(f, "===========================================\n\n")
	fmt.Fprintf(f, "Timestamp: %s\n\n", summary.Timestamp.Format(time.RFC3339))

	// Write statistics
	fmt.Fprintf(f, "Statistics:\n")
	fmt.Fprintf(f, "  Total Tests:    %d\n", summary.TotalTests)
	fmt.Fprintf(f, "  Success:        %d\n", summary.SuccessCount)
	fmt.Fprintf(f, "  Failed:         %d\n", summary.FailCount)
	fmt.Fprintf(f, "  Success Rate:   %.2f%%\n\n", summary.SuccessRate)

	// Write language statistics
	fmt.Fprintf(f, "Detected Languages:\n")
	for lang, count := range summary.LanguageStats {
		fmt.Fprintf(f, "  %-15s: %d\n", lang, count)
	}
	fmt.Fprintf(f, "\n")

	// Write detailed results
	fmt.Fprintf(f, "Detailed Results:\n")
	fmt.Fprintf(f, "=================\n\n")

	for dir, result := range summary.Results {
		if result.Success {
			fmt.Fprintf(f, "✓ %s\n", dir)
			if result.DetectResult != nil && result.DetectResult.Data != nil {
				fmt.Fprintf(f, "  Language:   %s\n", result.DetectResult.Data.Language)
				fmt.Fprintf(f, "  Confidence: %.2f\n", result.DetectResult.Data.Confidence)
				if result.DetectResult.Data.Evidence != nil {
					fmt.Fprintf(f, "  Evidence:   %s\n", result.DetectResult.Data.Evidence.Reason)
					if len(result.DetectResult.Data.Evidence.Files) > 0 {
						fmt.Fprintf(f, "  Files:      %v\n", result.DetectResult.Data.Evidence.Files)
					}
				}
			}
			fmt.Fprintf(f, "  Duration:   %v\n", result.Duration)
		} else {
			fmt.Fprintf(f, "✗ %s\n", dir)
			fmt.Fprintf(f, "  Error:      %s\n", result.Error)
			fmt.Fprintf(f, "  Duration:   %v\n", result.Duration)
		}
		fmt.Fprintf(f, "\n")
	}

	return nil
}

// detectLanguageFromLocalPath detects language from a local directory (test helper)
// This function implements pure local file scanning and detection without any Git operations
// Specifically for test directories (regular directories that are not Git repositories)
func detectLanguageFromLocalPath(localPath string) (*types.DetectResult, error) {
	// Create Git handler for file scanning
	gitHandler := git.NewGitHandler()

	// Create detection engine
	detectionEngine := detector.NewDetectionEngine()

	// Directly scan the local filesystem (since test directories are not Git repositories)
	scanOptions := &types.ScanOptions{
		Depth:    5,
		MaxFiles: 1000,
	}

	// Call filesystem scanning directly, skip git ls-tree attempt
	files := make([]*types.FileInfo, 0)
	err := scanLocalDirectory(gitHandler, localPath, "", &files, 0, scanOptions.Depth, scanOptions.MaxFiles)
	if err != nil {
		return nil, fmt.Errorf("failed to scan local directory: %w", err)
	}

	// Convert []*types.FileInfo to []types.FileInfo
	fileInfos := make([]types.FileInfo, len(files))
	for i, file := range files {
		fileInfos[i] = *file
	}

	// Execute language detection
	detectResult, err := detectionEngine.Detect(localPath, fileInfos, gitHandler)
	if err != nil {
		return nil, fmt.Errorf("detection failed: %w", err)
	}

	if detectResult == nil || detectResult.Language == "" {
		return nil, fmt.Errorf("no supported language detected")
	}

	return detectResult, nil
}

// scanLocalDirectory directly scans a local directory (logic copied from git.GitHandler)
func scanLocalDirectory(gitHandler *git.GitHandler, basePath, currentPath string, files *[]*types.FileInfo, currentDepth, maxDepth, maxFiles int) error {
	if len(*files) >= maxFiles || currentDepth > maxDepth {
		return nil
	}

	fullPath := filepath.Join(basePath, currentPath)

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil // Ignore directories that cannot be read
	}

	for _, entry := range entries {
		if len(*files) >= maxFiles {
			break
		}

		entryPath := currentPath
		if entryPath != "" {
			entryPath = filepath.Join(entryPath, entry.Name())
		} else {
			entryPath = entry.Name()
		}

		if entry.IsDir() {
			if shouldIgnoreDirectory(entry.Name()) {
				continue
			}

			err = scanLocalDirectory(gitHandler, basePath, entryPath, files, currentDepth+1, maxDepth, maxFiles)
			if err != nil {
				return err
			}
		} else {
			if strings.HasPrefix(entry.Name(), ".") && !isImportantDotFile(entry.Name()) {
				continue
			}

			entryFullPath := filepath.Join(basePath, entryPath)
			stat, err := os.Stat(entryFullPath)
			if err != nil {
				continue
			}

			size := stat.Size()
			ext := getFileExtension(entry.Name())
			*files = append(*files, &types.FileInfo{
				Path:        entryPath,
				Name:        entry.Name(),
				Size:        &size,
				IsDirectory: false,
				Extension:   &ext,
			})
		}
	}

	return nil
}

// Helper functions
func getFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext != "" {
		return strings.ToLower(ext)
	}
	return ""
}

func isImportantDotFile(name string) bool {
	importantDotFiles := []string{
		".gitignore", ".dockerignore", ".env", ".env.example", ".nvmrc", ".python-version",
		".node-version", ".ruby-version", ".go-version",
		".eslintrc.js", ".eslintrc.json", ".eslintrc.yml", ".eslintrc.yaml",
		".prettierrc", ".prettierrc.js", ".prettierrc.json", ".prettierrc.yml", ".prettierrc.yaml",
		".babelrc", ".babelrc.js", ".babelrc.json",
	}
	for _, file := range importantDotFiles {
		if name == file {
			return true
		}
	}
	return false
}

func shouldIgnoreDirectory(name string) bool {
	ignoredDirs := []string{
		"node_modules", ".git", ".svn", "dist", "build", "__pycache__",
		".pytest_cache", "target", "vendor", ".next", ".nuxt",
	}
	for _, dir := range ignoredDirs {
		if name == dir {
			return true
		}
	}
	return false
}
