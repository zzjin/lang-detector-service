package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/labring/lang-detector-service/internal/types"
)

// Scan configuration constants
const (
	DefaultDepth = 3
	MaxFiles     = 1000
)

// GitHandler manages repository access and local clones.
type GitHandler struct{}

// NewGitHandler creates a new Git handler instance
func NewGitHandler() *GitHandler {
	return &GitHandler{}
}

// execGit executes Git commands
func (g *GitHandler) execGit(args []string, cwd string) (string, error) {
	cmd := exec.Command("git", args...)
	if cwd != "" {
		cmd.Dir = cwd
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", types.NewDetectorError(
			fmt.Sprintf("Git operation failed: %s", string(output)),
			types.ErrorCodeGitError,
			map[string]interface{}{
				"command": strings.Join(args, " "),
				"output":  string(output),
			},
		)
	}

	return strings.TrimSpace(string(output)), nil
}

// PrepareProject prepares project directory from Git repository
func (g *GitHandler) PrepareProject(repoPath string) (string, error) {
	repo := g.parseRepository(repoPath)
	return g.cloneRepository(repo)
}

// parseRepository parses repository path
func (g *GitHandler) parseRepository(repoPath string) *types.GitRepository {
	return &types.GitRepository{
		URL: repoPath,
	}
}

// cloneRepository clones remote repository
func (g *GitHandler) cloneRepository(repo *types.GitRepository) (string, error) {
	tempDir, err := g.createTempDir()
	if err != nil {
		return "", err
	}

	repoName := g.extractRepoName(repo.URL)
	clonePath := filepath.Join(tempDir, repoName)

	var cloneArgs []string
	if repo.Ref != nil {
		cloneArgs = []string{"clone", "--depth", "1", "--single-branch", "--branch", *repo.Ref, repo.URL, clonePath}
	} else {
		cloneArgs = []string{"clone", "--depth", "1", "--single-branch", repo.URL, clonePath}
	}

	cloneArgs = append(cloneArgs, "--filter=blob:none")
	cloneArgs = append(cloneArgs, "--no-checkout")

	_, err = g.execGit(cloneArgs, "")
	if err != nil {
		g.cleanupTempDir(tempDir)
		return "", types.NewDetectorError(
			fmt.Sprintf("repository clone failed: %s", err.Error()),
			types.ErrorCodeCloneError,
			map[string]interface{}{"url": repo.URL},
		)
	}

	return clonePath, nil
}

// extractRepoName extracts repository name from URL
func (g *GitHandler) extractRepoName(url string) string {
	if strings.Contains(url, "@") && strings.Contains(url, ":") {
		parts := strings.Split(url, ":")
		if len(parts) > 0 {
			repoPath := parts[len(parts)-1]
			return strings.TrimSuffix(filepath.Base(repoPath), ".git")
		}
	}

	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		repoName := parts[len(parts)-1]
		return strings.TrimSuffix(repoName, ".git")
	}

	return "repo"
}

// createTempDir creates temporary directory
func (g *GitHandler) createTempDir() (string, error) {
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("devbox-pack-%d-%d", time.Now().UnixNano(), os.Getpid()))
	err := os.MkdirAll(tempDir, 0755)
	if err != nil {
		return "", types.NewDetectorError(
			fmt.Sprintf("failed to create temporary directory: %s", err.Error()),
			types.ErrorCodeTempDirError,
			nil,
		)
	}
	return tempDir, nil
}

// ScanProject scans project files using git ls-tree
// This service only supports Git repositories
func (g *GitHandler) ScanProject(projectPath string, options *types.ScanOptions) ([]*types.FileInfo, error) {
	if options == nil {
		options = &types.ScanOptions{
			Depth:    DefaultDepth,
			MaxFiles: MaxFiles,
		}
	}

	// Scan using git ls-tree (requires a Git repository)
	files, err := g.scanWithGitLsTree(projectPath, options)
	if err != nil {
		return nil, types.NewDetectorError(
			fmt.Sprintf("Git repository scan failed: %s. This service only supports Git repositories.", err.Error()),
			types.ErrorCodeScanError,
			nil,
		)
	}

	return files, nil
}

// scanWithGitLsTree scans files using git ls-tree (for git repositories)
func (g *GitHandler) scanWithGitLsTree(projectPath string, options *types.ScanOptions) ([]*types.FileInfo, error) {
	maxFiles := MaxFiles
	if options != nil && options.MaxFiles > 0 {
		maxFiles = options.MaxFiles
	}

	maxDepth := DefaultDepth
	if options != nil && options.Depth > 0 {
		maxDepth = options.Depth
	}

	_, err := g.execGit([]string{"rev-parse", "--git-dir"}, projectPath)
	if err != nil {
		return nil, err
	}

	output, err := g.execGit([]string{"ls-tree", "-r", "--name-only", "HEAD"}, projectPath)
	if err != nil {
		return nil, err
	}

	if output == "" {
		return []*types.FileInfo{}, nil
	}

	lines := strings.Split(output, "\n")
	files := make([]*types.FileInfo, 0, len(lines))

	for _, line := range lines {
		if len(files) >= maxFiles {
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.Count(line, "/") > maxDepth {
			continue
		}

		filename := filepath.Base(line)

		if strings.HasPrefix(filename, ".") && !g.isImportantDotFile(filename) {
			continue
		}

		if g.shouldIgnorePath(line) {
			continue
		}

		ext := g.getFileExtension(filename)
		files = append(files, &types.FileInfo{
			Path:        line,
			Name:        filename,
			Size:        nil,
			IsDirectory: false,
			Extension:   &ext,
		})
	}

	return files, nil
}

// shouldIgnorePath checks if path contains ignored directories
func (g *GitHandler) shouldIgnorePath(path string) bool {
	ignoredDirs := []string{
		"node_modules/", ".git/", ".svn/", "dist/", "build/", "__pycache__/",
		".pytest_cache/", "target/", "vendor/", ".next/", ".nuxt/",
	}
	for _, dir := range ignoredDirs {
		if strings.Contains(path, dir) {
			return true
		}
	}
	return false
}

// getFileExtension gets file extension
func (g *GitHandler) getFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext != "" {
		return strings.ToLower(ext)
	}
	return ""
}

// isImportantDotFile checks if it's an important dot file
func (g *GitHandler) isImportantDotFile(name string) bool {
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

// cleanupTempDir cleans up single temporary directory
func (g *GitHandler) cleanupTempDir(tempDir string) {
	_ = os.RemoveAll(tempDir)
}
