package providers

// LanguageConfig defines the detection configuration for a language
type LanguageConfig struct {
	Name               string
	Language           string
	Priority           int
	KeyIndicators      map[string]int
	MinConfidence      float64
	FrameworkMap       map[string]string
	VersionFile        string
	VersionField       string
	FallbackExtensions []string // Extensions that guarantee language detection if found
}

// CalculateMaxWeightThreshold returns the maximum weight threshold for this language config
// This is the sum of all indicator weights, ensuring confidence normalization is relative to the config size
func (lc *LanguageConfig) CalculateMaxWeightThreshold() int {
	totalWeight := 0
	for _, weight := range lc.KeyIndicators {
		totalWeight += weight
	}
	return totalWeight
}

// DetectionConfigs contains all language detection configurations
var DetectionConfigs = map[string]LanguageConfig{
	"node": {
		Name:     "node",
		Language: "node",
		Priority: 80,
		KeyIndicators: map[string]int{
			"package.json":      40,
			"package-lock.json": 20,
			"yarn.lock":         20,
			"pnpm-lock.yaml":    20,
			"bun.lockb":         20,
			"*.js":              10,
			"*.ts":              10,
			"*.jsx":             10,
			"*.tsx":             10,
			"tsconfig.json":     5,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".js", ".ts", ".jsx", ".tsx"},
		FrameworkMap: map[string]string{
			"@sveltejs/kit": "sveltekit",
			"astro":         "astro",
			"next":          "next",
			"nuxt":          "nuxt",
			"gatsby":        "gatsby",
			"nestjs":        "nestjs",
			"express":       "express",
			"koa":           "koa",
			"fastify":       "fastify",
			"svelte":        "svelte",
			"react":         "react",
			"vue":           "vue",
		},
		VersionFile:  "package.json",
		VersionField: "version",
	},

	"python": {
		Name:     "python",
		Language: "python",
		Priority: 60,
		KeyIndicators: map[string]int{
			"requirements.txt": 40,
			"pyproject.toml":   30,
			"setup.py":         30,
			"Pipfile":          25,
			"*.py":             25,
			"poetry.lock":      20,
			"pdm.lock":         20,
			"uv.lock":          20,
			"Pipfile.lock":     20,
			"manage.py":        20,
			"setup.cfg":        15,
			"tox.ini":          15,
			"wsgi.py":          15,
			"asgi.py":          15,
			"app.py":           10,
			".python-version":  10,
			"*.pyw":            5, // Python for Windows, fallback for basic detection
		},
		MinConfidence:      0.15, // Back to original threshold
		FallbackExtensions: []string{".py", ".pyw"},
		FrameworkMap: map[string]string{
			"django":  "django",
			"flask":   "flask",
			"fastapi": "fastapi",
			"pyramid": "pyramid",
			"tornado": "tornado",
			"aiohttp": "aiohttp",
			"bottle":  "bottle",
		},
		VersionFile:  "pyproject.toml",
		VersionField: "project.version",
	},

	"go": {
		Name:     "go",
		Language: "go",
		Priority: 20,
		KeyIndicators: map[string]int{
			"go.mod":      40,
			"go.sum":      25,
			"go.work":     35,
			"go.work.sum": 25,
			"*.go":        25,
			"main.go":     15,
			"cmd/":        10,
			"Makefile":    5,
		},
		MinConfidence:      0.2,
		FallbackExtensions: []string{".go"},
		FrameworkMap: map[string]string{
			"gin":         "gin",
			"echo":        "echo",
			"fiber":       "fiber",
			"chi":         "chi",
			"mux":         "mux",
			"gorilla/mux": "gorilla",
			"beego":       "beego",
		},
		VersionFile:  "go.mod",
		VersionField: "go",
	},

	"cpp": {
		Name:     "cpp",
		Language: "cpp",
		Priority: 25,
		KeyIndicators: map[string]int{
			"CMakeLists.txt": 40,
			"meson.build":    40,
			"*.cpp":          30,
			"*.cc":           30,
			"*.cxx":          30,
			"*.c++":          30,
			"*.h":            20,
			"*.hpp":          20,
			"*.hxx":          20,
			"Makefile":       15,
			"*.cmake":        15,
			"src/":           10,
			"include/":       10,
		},
		MinConfidence:      0.2,
		FallbackExtensions: []string{".cpp", ".cc", ".cxx", ".c++", ".h", ".hpp", ".hxx"},
		FrameworkMap: map[string]string{
			"boost":  "boost",
			"opencv": "opencv",
			"qt":     "qt",
			"cmake":  "cmake",
		},
		VersionFile:  "CMakeLists.txt",
		VersionField: "project",
	},

	"java": {
		Name:     "java",
		Language: "java",
		Priority: 50,
		KeyIndicators: map[string]int{
			"pom.xml":             40,
			"build.gradle":        40,
			"build.gradle.kts":    40,
			"*.java":              30,
			"src/":                20,
			"target/":             15,
			"gradle.properties":   15,
			"mvnw":                20,
			"gradlew":             20,
			"gradle/":             20,
			"settings.gradle":     20,
			"settings.gradle.kts": 20,
		},
		MinConfidence:      0.15,
		FallbackExtensions: []string{".java"},
		FrameworkMap: map[string]string{
			"spring-boot": "spring-boot",
			"spring":      "spring",
			"quarkus":     "quarkus",
			"micronaut":   "micronaut",
		},
		VersionFile:  "pom.xml",
		VersionField: "project.version",
	},

	"php": {
		Name:     "php",
		Language: "php",
		Priority: 70,
		KeyIndicators: map[string]int{
			"composer.json": 40,
			"composer.lock": 30,
			"*.php":         30,
			"index.php":     20,
			"config/":       10,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".php"},
		FrameworkMap: map[string]string{
			"laravel/framework": "laravel",
			"symfony/symfony":   "symfony",
			"yiisoft/yii2":      "yii2",
			"slim/slim":         "slim",
		},
		VersionFile:  "composer.json",
		VersionField: "require.php",
	},

	"ruby": {
		Name:     "ruby",
		Language: "ruby",
		Priority: 75,
		KeyIndicators: map[string]int{
			"Gemfile":      40,
			"Gemfile.lock": 30,
			"*.rb":         30,
			"config.ru":    20,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".rb"},
		FrameworkMap: map[string]string{
			"rails":   "rails",
			"sinatra": "sinatra",
		},
		VersionFile:  "Gemfile",
		VersionField: "ruby",
	},

	"deno": {
		Name:     "deno",
		Language: "deno",
		Priority: 85,
		KeyIndicators: map[string]int{
			"deno.json":  40,
			"deno.jsonc": 40,
			"*.ts":       25,
			"*.tsx":      25,
			"deno.lock":  30,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".ts", ".tsx"},
		FrameworkMap: map[string]string{
			"fresh": "fresh",
			"oak":   "oak",
			"hono":  "hono",
		},
		VersionFile:  "deno.json",
		VersionField: "version",
	},

	"rust": {
		Name:     "rust",
		Language: "rust",
		Priority: 45,
		KeyIndicators: map[string]int{
			"Cargo.toml": 40,
			"Cargo.lock": 30,
			"*.rs":       30,
			"src/":       20,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".rs"},
		FrameworkMap: map[string]string{
			"actix-web": "actix",
			"tokio":     "tokio",
			"rocket":    "rocket",
			"axum":      "axum",
		},
		VersionFile:  "Cargo.toml",
		VersionField: "package.version",
	},

	"shell": {
		Name:     "shell",
		Language: "shell",
		Priority: 40,
		KeyIndicators: map[string]int{
			"*.sh":   30,
			"*.bash": 30,
			"*.zsh":  20,
		},
		MinConfidence:      0.3,
		FallbackExtensions: []string{".sh", ".bash", ".zsh"},
		FrameworkMap:       map[string]string{},
		VersionFile:        "",
		VersionField:       "",
	},

	"staticfile": {
		Name:     "staticfile",
		Language: "staticfile",
		Priority: 100, // Lowest priority
		KeyIndicators: map[string]int{
			"*.html":     20,
			"*.css":      20,
			"*.js":       20,
			"index.html": 30,
		},
		MinConfidence: 0.5,
		FrameworkMap:  map[string]string{},
		VersionFile:   "",
		VersionField:  "",
	},
}

// GetLanguageConfig returns the configuration for a language
func GetLanguageConfig(language string) (LanguageConfig, bool) {
	config, ok := DetectionConfigs[language]
	return config, ok
}

// GetAllLanguageConfigs returns all language configurations
func GetAllLanguageConfigs() map[string]LanguageConfig {
	return DetectionConfigs
}
