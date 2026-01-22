# Lang Detector Service

A standalone Go HTTP API service for detecting programming languages. Accepts Git repository URLs and returns the detected programming language.

## Features

- 🔍 Supports 10+ programming language detection
- 📝 Simple and easy-to-use HTTP API
- 🚀 High performance with concurrent request support
- 🎯 Returns confidence scores and detection evidence

## Supported Languages

Node.js, Python, Java, Go, PHP, Ruby, Deno, Rust, Shell, Staticfile

## Quick Start

### Prerequisites

- Go 1.25+
- Git

### Build

```bash
make build
```

### Run

```bash
./bin/lang-detector-service

# or specify a port
PORT=3000 ./bin/lang-detector-service
```

The service will start at `http://localhost:8080` (or the specified port)

## API Documentation

### Detect Language (POST)

**Endpoint**: `POST /api/v1/detect`

**Request Example**:
```bash
curl -X POST http://localhost:8080/api/v1/detect \
  -H "Content-Type: application/json" \
  -d '{"path": "https://github.com/vercel/next.js", "ref": "main"}'
```

**Request Parameters**:
- `path` (required): Git repository URL
- `ref` (optional): Git branch, tag, or commit hash

**Success Response (200)**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "language": "node",
    "confidence": 0.95,
    "evidence": {
      "files": ["package.json", "pnpm-lock.yaml", "tsconfig.json"],
      "reason": "Detected node project based on: package.json, pnpm-lock.yaml, tsconfig.json"
    }
  }
}
```

**Response Fields**:
- `language`: Detected programming language
- `confidence`: Confidence score (0.0 - 1.0)
- `evidence.files`: Key files list (up to 10)
- `evidence.reason`: Detection reason

### Detect Language (GET)

**Endpoint**: `GET /api/v1/detect`

**Request Example**:
```bash
curl "http://localhost:8080/api/v1/detect?path=https://github.com/vercel/next.js"
curl "http://localhost:8080/api/v1/detect?path=https://github.com/vercel/next.js&ref=main"
```

**Query Parameters**: Same as POST endpoint

### Get Supported Languages List

**Endpoint**: `GET /api/v1/languages`

**Request**:
```bash
curl http://localhost:8080/api/v1/languages
```

**Response**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "languages": ["node", "python", "go", "java", "php", "ruby", "deno", "rust", "shell", "staticfile"]
  }
}
```

## Usage Examples

```bash
# Remote Git repository
curl -X POST http://localhost:8080/api/v1/detect \
  -H "Content-Type: application/json" \
  -d '{"path": "https://github.com/torvalds/linux"}'

# Specify a branch
curl -X POST http://localhost:8080/api/v1/detect \
  -H "Content-Type: application/json" \
  -d '{"path": "https://github.com/user/repo", "ref": "develop"}'
```

## Project Structure

```
lang-detector-service/
├── cmd/
│   └── main.go                 # Service entry point
├── pkg/
│   ├── api/                    # HTTP handlers
│   └── service/                # Detection service
├── internal/
│   ├── detector/               # Detection engine
│   ├── providers/              # Language detection providers
│   ├── git/                    # Git operations
│   └── types/                  # Data structures
├── Dockerfile                  # Docker image
├── Makefile                    # Build script
├── go.mod                      # Dependency definition
└── integration_test.go         # Integration test
```

## How It Works

1. **Project Preparation**: Clone Git repository
2. **File Scanning**: Collect file metadata (up to 1000 files, depth 5 levels)
3. **Language Detection**: Match configured language indicators and calculate confidence
4. **Evidence Collection**: Return key files and detection reason

### Confidence Calculation

```
confidence = sum of matched indicator weights / sum of all indicator weights
```

Each language has different indicators and weights. See [internal/providers/config.go](internal/providers/config.go) for details.

## Error Codes

| Code | Message | Description |
|------|---------|-------------|
| 0 | success | Success |
| 400 | validation_error | Parameter validation error |
| 500 | git_error | Git operation failed |
| 500 | detection_error | Detection engine error |

## Environment Variables

```bash
PORT=8080              # Service port (default 8080)
DB_DSN=                # Postgres DSN; empty disables persistence
```

### Persistence (optional Postgres cache)

- Enable cache by setting `DB_DSN` or passing `--db-dsn` (defaults to empty, so cache is off).
- DSN example: `postgres://user:pass@localhost:5432/langdetector?sslmode=disable`.
- On startup the service will create/upgrade table `detection_cache` automatically (id, repo_url, ref, language, confidence, evidence, timestamps, unique (repo_url, ref)).
- If the DB is unavailable or DSN is empty, the service runs without persistence and keeps operating.

## Build

```bash
# Standard build
make build

# View available commands
make help
```

## Docker

```bash
docker build -t lang-detector-service:1.0.0 .
docker run -p 8080:8080 lang-detector-service:1.0.0
```

## License

MIT
