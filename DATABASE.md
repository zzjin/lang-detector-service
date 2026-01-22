# Database Storage Layer

This document describes the database-backed storage for detection results.

## Overview

The service uses PostgreSQL with `sqlx` to store detection results. For the same repository and ref, the stored result is returned instead of cloning and analyzing again. Records do not expire.

## Database Schema

```sql
CREATE TABLE detection_cache (
  id SERIAL PRIMARY KEY,
  repo_url VARCHAR(500) NOT NULL,
  ref VARCHAR(255) NOT NULL DEFAULT 'HEAD',
  language VARCHAR(50) NOT NULL,
  confidence DECIMAL(5,4) NOT NULL,
  evidence TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (repo_url, ref)
);

CREATE INDEX idx_detection_cache_repo_ref ON detection_cache(repo_url, ref);
CREATE INDEX idx_detection_cache_created_at ON detection_cache(created_at DESC);
```

## Configuration

### Command-line Flags

- `--db-dsn`: Database DSN string (default: empty; when empty the service runs without persistence)

### Environment Variables

- `DB_DSN`

## Setup

### Using Docker Compose (Recommended for Development)

1. Start PostgreSQL and the service:
```bash
docker-compose up -d
```

2. View logs:
```bash
docker-compose logs -f app
```

3. Stop services:
```bash
docker-compose down
```

### Manual Setup

1. Install PostgreSQL:
```bash
# macOS
brew install postgresql@16
brew services start postgresql@16

# Linux (Ubuntu/Debian)
sudo apt-get install postgresql-16
sudo systemctl start postgresql
```

2. Create database:
```bash
psql -U postgres -c "CREATE DATABASE langdetector;"
```

3. Run the service:
```bash
# With default (no persistence)
go run cmd/main.go

# With custom DSN (enables persistence)
go run cmd/main.go --db-dsn="postgres://postgres:postgres@localhost:5432/langdetector?sslmode=disable"
```

## How It Works

### Lookup Flow

1. **Lookup**: The service checks for an existing record using `repo_url` and `ref` as the key.
2. **Hit**: If a record exists, it is returned immediately without cloning the repository.
3. **Miss**: If no record exists:
  - The repository is cloned
  - Language detection is performed
  - The result is stored in the database
  - The result is returned to the client

### Cache Key Normalization

- Empty `ref` values are normalized to "HEAD"
- This ensures consistent cache keys for default branch requests

Records do not expire automatically.

## Monitoring

### Statistics

You can query counts manually if needed:

```sql
SELECT COUNT(*) AS total_entries FROM detection_cache;
```

### Logs

The service logs database lookups and stores:

```
DB hit for repo=https://github.com/user/repo ref=main
DB miss for repo=https://github.com/user/repo ref=develop, performing detection
Stored result for repo=https://github.com/user/repo ref=develop
```

## Performance Benefits

- **Reduced Git Operations**: Eliminates repeated cloning of the same repository
- **Faster Response Time**: Cached responses are returned in milliseconds instead of seconds
- **Lower Resource Usage**: Reduces CPU, memory, and disk I/O usage
- **Better Scalability**: Handles more concurrent requests with the same resources

## Maintenance

### Clear All Stored Entries

```sql
TRUNCATE TABLE detection_cache;
```

### Clear Specific Repository Records

```sql
DELETE FROM detection_cache WHERE repo_url = 'https://github.com/user/repo';
```

### View Stored Records

```sql
SELECT repo_url, ref, language, confidence, created_at 
FROM detection_cache 
ORDER BY created_at DESC 
LIMIT 10;
```

### Check Counts

```sql
SELECT COUNT(*) as total_entries FROM detection_cache;
```

## Troubleshooting

### Connection Issues

If the service fails to connect to the database, it will continue running without persistence and log a warning:

```
Warning: failed to connect to database (running without persistence): connection refused
```

### Schema Initialization Errors

If schema initialization fails, check:
1. Database user has CREATE TABLE permissions
2. Database name is correct
3. No conflicting table definitions exist

### Cache Not Working

1. Check if database is disabled: `--disable-db` flag or `DISABLE_DB` env var
2. Verify database connection in logs
3. Check for cache errors in logs
4. Verify cache entries exist: `SELECT COUNT(*) FROM detection_cache;`

## Security Considerations

1. **Database Credentials**: Use strong passwords and store them securely
2. **SSL Mode**: Use `require` or `verify-full` in production
3. **Connection Pooling**: Limits are set to prevent resource exhaustion
4. **SQL Injection**: All queries use parameterized statements via `sqlx`

## Production Recommendations

1. Use a managed PostgreSQL service (AWS RDS, Google Cloud SQL, etc.)
2. Enable SSL/TLS for database connections
3. Set up database backups
4. Monitor storage usage and set up database monitoring and alerts
