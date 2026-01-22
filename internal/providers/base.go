package providers

import (
	"math"
	"regexp"
	"strings"

	"github.com/labring/lang-detector-service/internal/types"
)

// CompilePattern compiles a pattern into a regex
func CompilePattern(pattern string) (*regexp.Regexp, error) {
	var regexPattern string
	if strings.HasPrefix(pattern, "*.") {
		ext := pattern[2:]
		regexPattern = `.*\.` + regexp.QuoteMeta(ext) + `$`
	} else if strings.HasSuffix(pattern, "/") {
		regexPattern = `^` + regexp.QuoteMeta(pattern) + `.*`
	} else if strings.Contains(pattern, "*") {
		regexPattern = strings.ReplaceAll(pattern, "*", ".*")
	} else {
		return nil, nil
	}

	return regexp.Compile(regexPattern)
}

// HasMatchingFile checks if a file matching the pattern exists
func HasMatchingFile(files []types.FileInfo, pattern string) bool {
	if !strings.Contains(pattern, "*") {
		for _, file := range files {
			if file.Path == pattern {
				return true
			}
		}
		return false
	}

	regex, err := CompilePattern(pattern)
	if err != nil {
		return false
	}

	for _, file := range files {
		if !file.IsDirectory && regex.MatchString(file.Path) {
			return true
		}
	}
	return false
}

// GetMatchingFiles returns all files matching the pattern
func GetMatchingFiles(files []types.FileInfo, pattern string) []types.FileInfo {
	var matched []types.FileInfo

	if !strings.Contains(pattern, "*") {
		for _, file := range files {
			if !file.IsDirectory && file.Path == pattern {
				matched = append(matched, file)
			}
		}
		return matched
	}

	regex, err := CompilePattern(pattern)
	if err != nil {
		return matched
	}

	for _, file := range files {
		if !file.IsDirectory && regex.MatchString(file.Path) {
			matched = append(matched, file)
		}
	}
	return matched
}

// CalculateConfidenceWithThreshold applies a Tanh curve for smooth confidence scaling.
// scaleFactor controls steepness; smaller makes the curve rise faster.
func CalculateConfidenceWithThreshold(indicators []types.ConfidenceIndicator, maxWeightThreshold int) float64 {
	if maxWeightThreshold <= 0 {
		return 0.0
	}

	satisfiedWeight := 0
	for _, indicator := range indicators {
		if indicator.Satisfied {
			satisfiedWeight += indicator.Weight
		}
	}

	if satisfiedWeight <= 0 {
		return 0.0
	}

	scaleFactor := 0.3
	normalized := float64(satisfiedWeight) / (float64(maxWeightThreshold) * scaleFactor)
	return math.Tanh(normalized)
}

// CalculateConfidence sums weights for a default threshold.
func CalculateConfidence(indicators []types.ConfidenceIndicator) float64 {
	maxWeight := 0
	for _, ind := range indicators {
		maxWeight += ind.Weight
	}
	return CalculateConfidenceWithThreshold(indicators, maxWeight)
}
