# Quyil CMS Installation Guide

This guide covers multiple installation methods for Quyil CMS, from development setup to production deployment.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Method 1: Standalone Server Installation](#method-1-standalone-server-installation)
- [Method 2: Docker Container Installation](#method-2-docker-container-installation)
- [Method 3: Docker Compose (Recommended for Production)](#method-3-docker-compose-recommended-for-production)
- [Method 4: Development Setup](#method-4-development-setup)
- [Configuration](#configuration)
- [SSL/TLS Setup](#ssltls-setup)
- [Troubleshooting](#troubleshooting)

## Prerequisites

### System Requirements

- **Operating System**: Linux, macOS, or Windows
- **RAM**: Minimum 512MB, Recommended 2GB+
- **Storage**: Minimum 1GB free space
- **Network**: Port 8080 (or configured port) available

### Required Software

#### For Standalone Installation:
- **Go 1.21+** - [Download](https://golang.org/dl/)
- **PostgreSQL 14+** with pgvector extension
- **Git** - [Download](https://git-scm.com/)

#### For Docker Installation:
- **Docker** 20.10+ - [Install Docker](https://docs.docker.com/get-docker/)
- **Docker Compose** v2.0+ (usually included with Docker Desktop)

## Method 1: Standalone Server Installation

### Step 1: Install PostgreSQL with pgvector

#### Ubuntu/Debian:
```bash
# Install PostgreSQL
sudo apt update
sudo apt install postgresql postgresql-contrib

# Install build dependencies for pgvector
sudo apt install build-essential postgresql-server-dev-14

# Install pgvector extension
git clone --branch v0.5.1 https://github.com/pgvector/pgvector.git
cd pgvector
make
sudo make install

# Enable extension in PostgreSQL
sudo -u postgres psql -c "CREATE EXTENSION IF NOT EXISTS vector;"
```

#### macOS (with Homebrew):
```bash
# Install PostgreSQL
brew install postgresql@14
brew services start postgresql@14

# Install pgvector
brew install pgvector

# Connect and enable extension
psql postgres -c "CREATE EXTENSION IF NOT EXISTS vector;"
```

#### CentOS/RHEL/Rocky Linux:
```bash
# Install PostgreSQL
sudo dnf install postgresql postgresql-server postgresql-contrib postgresql-devel

# Initialize and start PostgreSQL
sudo postgresql-setup --initdb
sudo systemctl enable postgresql
sudo systemctl start postgresql

# Install pgvector (compile from source)
sudo dnf install gcc git
git clone --branch v0.5.1 https://github.com/pgvector/pgvector.git
cd pgvector
make
sudo make install

# Enable extension
sudo -u postgres psql -c "CREATE EXTENSION IF NOT EXISTS vector;"
```

### Step 2: Create Database and User

```bash
# Connect to PostgreSQL as superuser
sudo -u postgres psql

# Create database and user
CREATE DATABASE quyil;
CREATE USER quyil_user WITH ENCRYPTED PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE quyil TO quyil_user;

# Enable pgvector extension in the quyil database
\c quyil
CREATE EXTENSION IF NOT EXISTS vector;

# Exit PostgreSQL
\q
```

### Step 3: Install Go and Build Quyil

```bash
# Clone the repository
git clone https://github.com/rptony/quyil.git
cd quyil

# Install Go dependencies
go mod download

# Build the application
go build -o quyil .

# Make it executable
chmod +x quyil
```

### Step 4: Configure Environment

Create a configuration file:

```bash
# Create config.yaml
cat > config.yaml << 'EOF'
database:
  url: "postgres://quyil_user:your_secure_password@localhost:5432/quyil?sslmode=disable"
  max_open_conns: 25
  max_idle_conns: 25

server:
  address: ":8080"
  environment: "production"
  
mcp:
  base_url: "https://your-domain.com"

auth:
  jwt_secret: "your-super-secret-jwt-key-here"

embedding:
  enabled: true
  api_key: "your-openai-api-key"  # Optional, for AI features

site:
  title: "My Quyil CMS"
  description: "A powerful headless CMS"
EOF
```

### Step 5: Run Database Migrations

```bash
# Run migrations to set up the database schema
./quyil --migrate --config config.yaml
```

### Step 6: Create Admin User

```bash
# Create an administrator account
./quyil --config config.yaml \
  --create-user admin@yourdomain.com \
  --user-password "secure_admin_password" \
  --user-role administrator

# Generate API token for the admin
./quyil --config config.yaml \
  --create-token admin@yourdomain.com \
  --token-name "Admin API Token"
```

### Step 7: Start the Server

```bash
# Start Quyil CMS
./quyil --config config.yaml

# Or run in background
nohup ./quyil --config config.yaml > quyil.log 2>&1 &
```

### Step 8: Create Systemd Service (Optional)

For production, create a systemd service:

```bash
# Create service file
sudo tee /etc/systemd/system/quyil.service > /dev/null << 'EOF'
[Unit]
Description=Quyil CMS
After=network.target postgresql.service

[Service]
Type=simple
User=quyil
Group=quyil
WorkingDirectory=/opt/quyil
ExecStart=/opt/quyil/quyil --config /opt/quyil/config.yaml
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# Create quyil user
sudo useradd -r -s /bin/false quyil

# Move files to /opt/quyil
sudo mkdir -p /opt/quyil
sudo cp quyil config.yaml /opt/quyil/
sudo chown -R quyil:quyil /opt/quyil

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable quyil
sudo systemctl start quyil
sudo systemctl status quyil
```

## Method 2: Docker Container Installation

### Step 1: Create Docker Network and PostgreSQL

```bash
# Create a network for Quyil
docker network create quyil-network

# Run PostgreSQL with pgvector
docker run -d \
  --name quyil-postgres \
  --network quyil-network \
  -e POSTGRES_DB=quyil \
  -e POSTGRES_USER=quyil_user \
  -e POSTGRES_PASSWORD=secure_password \
  -v quyil_postgres_data:/var/lib/postgresql/data \
  -p 5432:5432 \
  pgvector/pgvector:pg16
```

### Step 2: Build Quyil Docker Image

Create a Dockerfile:

```bash
cat > Dockerfile << 'EOF'
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o quyil .

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/quyil .

# Copy templates and static files
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Create directories for media and data
RUN mkdir -p /data/media /data/templates

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Run the application
CMD ["./quyil"]
EOF

# Build the image
docker build -t quyil-cms .
```

### Step 3: Run Quyil Container

```bash
# Create config directory
mkdir -p $(pwd)/config

# Create configuration file
cat > config/config.yaml << 'EOF'
database:
  url: "postgres://quyil_user:secure_password@quyil-postgres:5432/quyil?sslmode=disable"

server:
  address: ":8080"
  environment: "production"

mcp:
  base_url: "https://your-domain.com"

auth:
  jwt_secret: "your-super-secret-jwt-key-here"
EOF

# Run Quyil container
docker run -d \
  --name quyil-cms \
  --network quyil-network \
  -p 8080:8080 \
  -v $(pwd)/config/config.yaml:/root/config.yaml \
  -v quyil_media_data:/data/media \
  -v quyil_template_data:/data/templates \
  -e CONFIG_FILE=/root/config.yaml \
  quyil-cms --config /root/config.yaml
```

### Step 4: Run Migrations and Setup

```bash
# Run database migrations
docker exec quyil-cms ./quyil --migrate --config /root/config.yaml

# Create admin user
docker exec quyil-cms ./quyil \
  --config /root/config.yaml \
  --create-user admin@yourdomain.com \
  --user-password "secure_admin_password" \
  --user-role administrator

# Generate API token
docker exec quyil-cms ./quyil \
  --config /root/config.yaml \
  --create-token admin@yourdomain.com \
  --token-name "Admin API Token"
```

## Method 3: Docker Compose (Recommended for Production)

### Step 1: Create Docker Compose Configuration

```bash
cat > docker-compose.yml << 'EOF'
version: '3.8'

services:
  postgres:
    image: pgvector/pgvector:pg16
    container_name: quyil-postgres
    environment:
      POSTGRES_DB: quyil
      POSTGRES_USER: quyil_user
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-secure_password}
      POSTGRES_INITDB_ARGS: "--encoding=UTF-8"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init-scripts:/docker-entrypoint-initdb.d
    ports:
      - "5432:5432"
    networks:
      - quyil-network
    restart: unless-stopped
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U quyil_user -d quyil"]
      interval: 10s
      timeout: 5s
      retries: 5

  quyil:
    build: .
    container_name: quyil-cms
    environment:
      - CONFIG_FILE=/app/config.yaml
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - media_data:/data/media
      - template_data:/data/templates
      - ./logs:/app/logs
    ports:
      - "${QUYIL_PORT:-8080}:8080"
    networks:
      - quyil-network
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  # Optional: Add a reverse proxy (Nginx)
  nginx:
    image: nginx:alpine
    container_name: quyil-nginx
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./ssl:/etc/nginx/ssl:ro
      - media_data:/var/www/media:ro
    depends_on:
      - quyil
    networks:
      - quyil-network
    restart: unless-stopped

volumes:
  postgres_data:
    driver: local
  media_data:
    driver: local
  template_data:
    driver: local

networks:
  quyil-network:
    driver: bridge
EOF
```

### Step 2: Create Environment File

```bash
cat > .env << 'EOF'
# Database
POSTGRES_PASSWORD=your_secure_database_password

# Application
QUYIL_PORT=8080
QUYIL_ENVIRONMENT=production

# Nginx
NGINX_HOST=your-domain.com
EOF
```

### Step 3: Create Production Configuration

```bash
mkdir -p config logs

cat > config.yaml << 'EOF'
database:
  url: "postgres://quyil_user:your_secure_database_password@postgres:5432/quyil?sslmode=disable"
  max_open_conns: 25
  max_idle_conns: 25

server:
  address: ":8080"
  environment: "production"
  tls:
    enabled: false  # Let nginx handle TLS

mcp:
  base_url: "https://your-domain.com"

auth:
  jwt_secret: "your-super-secret-jwt-key-minimum-32-characters"

embedding:
  enabled: true
  api_key: "sk-your-openai-api-key"

site:
  title: "My Quyil CMS"
  description: "A powerful headless CMS with AI integration"

media:
  directory: "/data/media"
  max_file_size: 10485760  # 10MB

logging:
  level: "info"
  file: "/app/logs/quyil.log"
EOF
```

### Step 4: Create Nginx Configuration (Optional)

```bash
cat > nginx.conf << 'EOF'
events {
    worker_connections 1024;
}

http {
    upstream quyil {
        server quyil:8080;
    }

    server {
        listen 80;
        server_name your-domain.com;
        
        # Redirect HTTP to HTTPS
        return 301 https://$server_name$request_uri;
    }

    server {
        listen 443 ssl http2;
        server_name your-domain.com;

        ssl_certificate /etc/nginx/ssl/cert.pem;
        ssl_certificate_key /etc/nginx/ssl/key.pem;
        
        # Security headers
        add_header X-Frame-Options DENY;
        add_header X-Content-Type-Options nosniff;
        add_header X-XSS-Protection "1; mode=block";

        # Media files
        location /media/ {
            alias /var/www/media/;
            expires 1y;
            add_header Cache-Control "public, immutable";
        }

        # Proxy to Quyil
        location / {
            proxy_pass http://quyil;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
            proxy_set_header X-Forwarded-Port $server_port;
        }
    }
}
EOF
```

### Step 5: Deploy with Docker Compose

```bash
# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f quyil

# Run migrations
docker-compose exec quyil ./quyil --migrate

# Create admin user
docker-compose exec quyil ./quyil \
  --create-user admin@yourdomain.com \
  --user-password "secure_admin_password" \
  --user-role administrator

# Generate API token
docker-compose exec quyil ./quyil \
  --create-token admin@yourdomain.com \
  --token-name "Production API Token"
```

## Method 4: Development Setup

For developers who want to contribute or customize Quyil:

```bash
# Clone the repository
git clone https://github.com/rptony/quyil.git
cd quyil

# Install Go dependencies
go mod download

# Install development tools
go install github.com/air-verse/air@latest  # Hot reload
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest  # Linting

# Start PostgreSQL with Docker (for development)
docker run -d \
  --name quyil-dev-postgres \
  -e POSTGRES_DB=quyil_dev \
  -e POSTGRES_USER=quyil \
  -e POSTGRES_PASSWORD=dev_password \
  -p 5432:5432 \
  pgvector/pgvector:pg16

# Create development config
cat > config.dev.yaml << 'EOF'
database:
  url: "postgres://quyil:dev_password@localhost:5432/quyil_dev?sslmode=disable"

server:
  address: ":8080"
  environment: "development"

mcp:
  base_url: "http://localhost:8080"

auth:
  jwt_secret: "dev-secret-key-for-development-only"

embedding:
  enabled: false  # Disable for development
EOF

# Run migrations
go run . --migrate --config config.dev.yaml

# Create dev user
go run . --config config.dev.yaml \
  --create-user dev@localhost \
  --user-password "dev123" \
  --user-role administrator

# Start development server with hot reload
air -c .air.toml
```

## Configuration

### Environment Variables

Quyil supports configuration via environment variables:

```bash
# Database
export DATABASE_URL="postgres://user:pass@localhost/quyil"

# Server
export SERVER_ADDRESS=":8080"
export SERVER_ENVIRONMENT="production"

# MCP
export MCP_BASE_URL="https://your-domain.com"

# Auth
export AUTH_JWT_SECRET="your-jwt-secret"

# Embedding
export EMBEDDING_ENABLED="true"
export EMBEDDING_API_KEY="your-openai-key"
```

### Configuration File Priority

1. Command line flags
2. Environment variables
3. Configuration file
4. Default values

## SSL/TLS Setup

### Option 1: Let's Encrypt with Nginx

```bash
# Install certbot
sudo apt install certbot python3-certbot-nginx

# Get SSL certificate
sudo certbot --nginx -d your-domain.com

# Auto-renewal
sudo crontab -e
# Add: 0 12 * * * /usr/bin/certbot renew --quiet
```

### Option 2: Manual TLS Configuration

Update your config.yaml:

```yaml
server:
  tls:
    enabled: true
    cert_file: "/path/to/cert.pem"
    key_file: "/path/to/key.pem"
    auto_cert: false
```

### Option 3: Auto TLS with Let's Encrypt

```yaml
server:
  tls:
    enabled: true
    auto_cert: true
    cache_dir: "certs"
    domains:
      - "your-domain.com"
```

## Troubleshooting

### Common Issues

#### 1. Database Connection Failed
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Check if pgvector is installed
psql -d quyil -c "SELECT * FROM pg_extension WHERE extname = 'vector';"

# Test connection
psql "postgres://quyil_user:password@localhost:5432/quyil"
```

#### 2. Port Already in Use
```bash
# Check what's using port 8080
sudo lsof -i :8080

# Kill the process
sudo kill -9 PID

# Or use a different port
./quyil --config config.yaml --server-address ":8081"
```

#### 3. Permission Denied
```bash
# Check file permissions
ls -la quyil
chmod +x quyil

# Check directory permissions
sudo chown -R quyil:quyil /opt/quyil
```

#### 4. Docker Issues
```bash
# Check Docker logs
docker-compose logs quyil

# Restart services
docker-compose restart

# Clean up and rebuild
docker-compose down -v
docker-compose build --no-cache
docker-compose up -d
```

### Log Analysis

```bash
# Check application logs
tail -f /var/log/quyil/quyil.log

# Check systemd logs
sudo journalctl -u quyil -f

# Docker logs
docker-compose logs -f --tail=100 quyil
```

### Performance Tuning

#### Database Optimization
```sql
-- Optimize PostgreSQL for Quyil
ALTER SYSTEM SET shared_buffers = '256MB';
ALTER SYSTEM SET effective_cache_size = '1GB';
ALTER SYSTEM SET maintenance_work_mem = '64MB';
ALTER SYSTEM SET checkpoint_completion_target = 0.9;
ALTER SYSTEM SET wal_buffers = '16MB';
ALTER SYSTEM SET default_statistics_target = 100;
SELECT pg_reload_conf();
```

#### Application Tuning
```yaml
database:
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime: "5m"

server:
  read_timeout: "30s"
  write_timeout: "30s"
  idle_timeout: "120s"
```

## Next Steps

After installation:

1. **Access your CMS**: Visit `http://your-domain.com`
2. **Read the API documentation**: [API Reference](api.md)
3. **Customize templates**: [Template Development](templates.md)
4. **Set up AI integration**: Configure OpenAI API for embeddings
5. **Configure backup**: Set up database backups and media file backups

## Support

If you encounter issues:

- Check the [Troubleshooting](#troubleshooting) section
- Search [GitHub Issues](https://github.com/rptony/quyil/issues)
- Join our [Discord community](https://discord.gg/VPf23YBc36)
- Email support: support@quyil.cms