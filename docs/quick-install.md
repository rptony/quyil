# Quyil CMS - Quick Install Guide

## Prerequisites

- **Go** 1.21 or higher
- **PostgreSQL** 14+ with pgvector extension
- **Git** (for cloning the repository)

## Installation Steps

### 1. Clone the Repository

```bash
git clone https://github.com/rptony/quyil.git
cd quyil
```

### 2. Set Up PostgreSQL Database

```sql
-- Create database and user
CREATE USER quyil WITH PASSWORD 'quyil123';
CREATE DATABASE quyildb OWNER quyil;

-- Connect to the database
\c quyildb

-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;
```

### 3. Configure Quyil

Create a `config.yaml` file:

```yaml
environment: development

site:
  title: "My Website"
  description: "Content management and publishing platform"

server:
  address: ":8080"

database:
  host: localhost
  port: 5432
  user: quyil
  password: quyil123
  database: quyildb
  ssl_mode: disable

auth:
  session_secret: "your-random-32-char-secret-key-here"
  session_max_age: 86400

template_dir: "templates"
media_dir: "media"
static_dir: "static"

mcp:
  enabled: true
  base_url: "http://localhost:8080"

embedding:
  enabled: false  # Set to true and add API key for AI features
  provider: "openai"
  model: "text-embedding-3-small"
  # api_key: "your-openai-api-key"
```

### 4. Build Quyil

```bash
go build -o quyil .
```

### 5. Run Database Migrations

```bash
./quyil --migrate
```

### 6. Create Admin User

```bash
./quyil --create-user admin@example.com \
        --user-password YourSecurePassword \
        --user-role administrator
```

### 7. Create API Token (for MCP/API Access)

```bash
./quyil --create-token admin@example.com --token-name "API Access"
```

Save the generated token - you'll need it for API access or MCP configuration.

### 8. Start the Server

```bash
./quyil
```

Your Quyil CMS is now running at `http://localhost:8080`

## Quick Configuration

### Add a Template

1. Download a template (e.g., geeky-quyil):
```bash
# Place templates in the templates directory
cp -r path/to/template templates/
```

2. Set the active template:
```bash
./quyil --set-template template-name
```

### Configure Analytics (via MCP)

Once you have an API token, you can configure analytics through ChatGPT/Claude or via API:

```bash
curl -X POST http://localhost:8080/api/mcp/tools/settings \
  -H "X-API-Key: YOUR_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "arguments": {
      "action": "set_analytics",
      "analytics_config": {
        "google_analytics_id": "G-XXXXXXXXXX",
        "enabled": true
      }
    }
  }'
```

### Create Your First Content

Via API:
```bash
curl -X POST http://localhost:8080/api/mcp/tools/content \
  -H "X-API-Key: YOUR_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "arguments": {
      "action": "create",
      "title": "Welcome to Quyil",
      "content": "# Hello World\n\nThis is your first post.",
      "type": "page",
      "published": true
    }
  }'
```

## Docker Installation (Alternative)

### Using Docker Compose

Create `docker-compose.yml`:

```yaml
version: '3.8'

services:
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_USER: quyil
      POSTGRES_PASSWORD: quyil123
      POSTGRES_DB: quyildb
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  quyil:
    build: .
    depends_on:
      - postgres
    environment:
      DATABASE_HOST: postgres
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml
      - ./templates:/app/templates
      - ./media:/app/media
      - ./static:/app/static

volumes:
  postgres_data:
```

Create `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o quyil .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/quyil .
COPY --from=builder /build/migrations ./migrations
CMD ["./quyil"]
```

Run with Docker:
```bash
docker-compose up -d
docker-compose exec quyil ./quyil --migrate
docker-compose exec quyil ./quyil --create-user admin@example.com \
  --user-password YourPassword --user-role administrator
```

## Verify Installation

1. **Check server status**: Visit `http://localhost:8080`
2. **View MCP manifest**: Visit `http://localhost:8080/.well-known/mcp.json`
3. **Test API**: 
```bash
curl http://localhost:8080/api/public/content \
  -H "Content-Type: application/json" \
  -d '{"arguments": {"action": "list_blogs"}}'
```

## Next Steps

- **Configure MCP**: Add Quyil to ChatGPT/Claude using your API token
- **Install templates**: Download templates from the Quyil marketplace
- **Set up analytics**: Configure Google Analytics or other providers
- **Create content**: Start publishing pages and blog posts
- **Enable embeddings**: Add OpenAI API key for AI-powered search

## Troubleshooting

### Database Connection Issues
- Verify PostgreSQL is running: `pg_isready`
- Check credentials in `config.yaml`
- Ensure pgvector extension is installed

### Template Not Loading
- Check template directory path in `config.yaml`
- Verify template files exist: `ls templates/`
- Set active template: `./quyil --set-template template-name`

### Port Already in Use
- Change port in `config.yaml`: `server.address: ":8081"`
- Or stop the conflicting service

### Migration Errors
- Ensure database exists and user has permissions
- Check pgvector extension: `\dx` in psql

## Getting Help

- **Documentation**: `/docs` directory
- **Issues**: GitHub Issues
- **Template Guide**: `/docs/template-analytics-guide.md`

## Production Deployment

For production:
1. Use environment variables for sensitive data
2. Enable TLS in `config.yaml`
3. Set `environment: production`
4. Use a reverse proxy (nginx/caddy)
5. Set up proper backups
6. Configure monitoring

## License

See LICENSE file for details.