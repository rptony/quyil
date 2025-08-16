# Quyil CMS Deployment Guide

This comprehensive guide covers all deployment options for Quyil CMS, from development to enterprise production environments.

## Table of Contents

- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [Deployment Options](#deployment-options)
- [Production Deployment](#production-deployment)
- [Docker Deployment](#docker-deployment)
- [Cloud Deployment](#cloud-deployment)
- [Security Configuration](#security-configuration)
- [Monitoring and Maintenance](#monitoring-and-maintenance)
- [Scaling and Performance](#scaling-and-performance)
- [Backup and Recovery](#backup-and-recovery)
- [Troubleshooting](#troubleshooting)
- [Update Procedures](#update-procedures)

## Overview

Quyil CMS is designed as a single, self-contained binary with minimal dependencies, making deployment straightforward across various environments. The application supports multiple deployment patterns:

### Deployment Characteristics

- **Single Binary**: No complex dependencies or runtime requirements
- **Environment-Based Configuration**: All settings via environment variables
- **Database-Only Dependency**: Requires only PostgreSQL with pgvector extension
- **Built-in TLS**: Supports Let's Encrypt automatic certificates
- **Horizontal Scaling**: Stateless design supports load balancing
- **Container-Ready**: Optimized for containerized deployments

### Supported Platforms

- **Linux**: Primary target (systemd service)
- **Docker**: Official container images
- **Cloud Platforms**: AWS, GCP, Azure, DigitalOcean
- **Kubernetes**: Helm charts and manifests
- **Traditional VPS**: Ubuntu, CentOS, Debian

## Prerequisites

### System Requirements

**Minimum Requirements:**
- CPU: 1 vCPU (2.0 GHz)
- RAM: 512 MB
- Storage: 1 GB (plus content storage)
- OS: Linux x86_64

**Recommended Requirements:**
- CPU: 2 vCPUs (2.4 GHz)
- RAM: 2 GB
- Storage: 10 GB SSD (plus content storage)
- OS: Ubuntu 22.04 LTS or newer

### Dependencies

**Required:**
- PostgreSQL 12+ with pgvector extension
- SSL/TLS certificates (for production)

**Optional:**
- Reverse proxy (nginx/Apache)
- Redis (for session storage in multi-instance deployments)
- OpenAI API key (for AI features)
- CDN service (for media delivery)

## Deployment Options

### 1. Systemd Service (Recommended for VPS)

**Best for:** Traditional VPS, dedicated servers, production environments

**Advantages:**
- Native OS integration
- Automatic startup and restart
- Resource limiting and security
- Standard Linux service management

**See:** [Systemd Deployment Guide](systemd-deployment.md) for complete details

### 2. Docker Container

**Best for:** Development, container-based infrastructure, microservices

**Advantages:**
- Consistent environments
- Easy scaling
- Version management
- Integrated with CI/CD

### 3. Cloud Platform Services

**Best for:** Cloud-native deployments, managed infrastructure

**Advantages:**
- Managed databases
- Auto-scaling
- Global distribution
- Integrated monitoring

### 4. Kubernetes

**Best for:** Enterprise deployments, high availability, complex orchestration

**Advantages:**
- High availability
- Auto-scaling
- Rolling updates
- Service mesh integration

## Production Deployment

### Environment Configuration

Quyil uses a hierarchical configuration system: **Environment Variables > Config File > Defaults**

Create a production environment file:

```bash
# /etc/quyil/production.env
QUYIL_ENV=production

# Database Configuration
DATABASE_URL=postgres://quyil:secure_password@localhost:5432/quyildb?sslmode=require

# Security Configuration
SESSION_SECRET=your-32-character-secure-random-secret-key-here
API_TOKEN_TTL=30  # Days until API tokens expire

# Server Configuration
SERVER_ADDRESS=:8080
TLS_ENABLED=true
TLS_AUTO_CERT=true
TLS_DOMAINS=yourdomain.com,www.yourdomain.com
TLS_CACHE_DIR=/opt/quyil/certs

# Application Directories
TEMPLATE_DIR=/opt/quyil/templates
MEDIA_DIR=/opt/quyil/media
STATIC_DIR=/opt/quyil/static

# Public Configuration
MCP_BASE_URL=https://yourdomain.com

# AI/Embedding Configuration (Optional)
EMBEDDING_ENABLED=true
EMBEDDING_PROVIDER=openai
EMBEDDING_API_KEY=sk-your-openai-api-key-here
EMBEDDING_MODEL=text-embedding-3-small

# Performance Tuning
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
```

### Installation Script

Create automated production installation:

```bash
#!/bin/bash
# quyil-production-install.sh

set -e

# Configuration
QUYIL_VERSION="latest"
QUYIL_USER="quyil"
INSTALL_DIR="/opt/quyil"
SERVICE_NAME="quyil"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    exit 1
}

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   error "This script must be run as root"
fi

log "Installing Quyil CMS Production Environment"

# Install system dependencies
log "Installing system dependencies..."
apt-get update
apt-get install -y postgresql postgresql-contrib nginx certbot python3-certbot-nginx

# Install pgvector extension
log "Installing pgvector extension..."
apt-get install -y postgresql-14-pgvector || apt-get install -y postgresql-pgvector

# Create system user
log "Creating system user: $QUYIL_USER"
if ! id "$QUYIL_USER" &>/dev/null; then
    useradd -r -s /bin/false -d $INSTALL_DIR $QUYIL_USER
fi

# Create directory structure
log "Setting up directory structure..."
mkdir -p $INSTALL_DIR/{templates,media,static,certs,backups}
mkdir -p /etc/quyil
mkdir -p /var/log/quyil

# Download and install Quyil binary
log "Downloading Quyil binary..."
LATEST_RELEASE=$(curl -s https://api.github.com/repos/rptony/quyil/releases/latest | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
curl -L "https://github.com/rptony/quyil/releases/download/${LATEST_RELEASE}/quyil-linux-amd64" -o $INSTALL_DIR/quyil
chmod +x $INSTALL_DIR/quyil

# Set ownership
chown -R $QUYIL_USER:$QUYIL_USER $INSTALL_DIR
chown -R $QUYIL_USER:$QUYIL_USER /var/log/quyil

# Generate secure secrets
log "Generating secure configuration..."
SESSION_SECRET=$(openssl rand -base64 32)
DB_PASSWORD=$(openssl rand -base64 16)

# Setup PostgreSQL
log "Configuring PostgreSQL..."
sudo -u postgres psql << EOF
CREATE USER quyil WITH ENCRYPTED PASSWORD '$DB_PASSWORD';
CREATE DATABASE quyildb OWNER quyil;
GRANT ALL PRIVILEGES ON DATABASE quyildb TO quyil;
\c quyildb
CREATE EXTENSION IF NOT EXISTS pgvector;
EOF

# Create environment file
log "Creating environment configuration..."
cat > /etc/quyil/production.env << EOF
QUYIL_ENV=production
DATABASE_URL=postgres://quyil:$DB_PASSWORD@localhost:5432/quyildb?sslmode=require
SESSION_SECRET=$SESSION_SECRET
SERVER_ADDRESS=:8080
TEMPLATE_DIR=$INSTALL_DIR/templates
MEDIA_DIR=$INSTALL_DIR/media
STATIC_DIR=$INSTALL_DIR/static
TLS_CACHE_DIR=$INSTALL_DIR/certs
MCP_BASE_URL=https://$(hostname -f)
EOF

chmod 600 /etc/quyil/production.env
chown $QUYIL_USER:$QUYIL_USER /etc/quyil/production.env

# Create systemd service
log "Creating systemd service..."
cat > /etc/systemd/system/$SERVICE_NAME.service << EOF
[Unit]
Description=Quyil CMS
Documentation=https://github.com/rptony/quyil
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=$QUYIL_USER
Group=$QUYIL_USER
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/quyil
EnvironmentFile=/etc/quyil/production.env

# Restart policy
Restart=always
RestartSec=10

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=$INSTALL_DIR/media $INSTALL_DIR/templates $INSTALL_DIR/static $INSTALL_DIR/certs

# Resource limits
LimitNOFILE=65536
LimitNPROC=512

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=quyil

[Install]
WantedBy=multi-user.target
EOF

# Run database migrations
log "Running database migrations..."
sudo -u $QUYIL_USER env \$(cat /etc/quyil/production.env | xargs) $INSTALL_DIR/quyil --migrate

# Enable and start service
log "Enabling and starting Quyil service..."
systemctl daemon-reload
systemctl enable $SERVICE_NAME
systemctl start $SERVICE_NAME

# Create nginx configuration
read -p "Enter your domain name (e.g., example.com): " DOMAIN_NAME

log "Creating nginx configuration for $DOMAIN_NAME..."
cat > /etc/nginx/sites-available/quyil << EOF
server {
    listen 80;
    server_name $DOMAIN_NAME www.$DOMAIN_NAME;
    return 301 https://\$server_name\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name $DOMAIN_NAME www.$DOMAIN_NAME;

    # SSL configuration will be handled by certbot
    
    # Security headers
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains";

    # Main application
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_buffering off;
    }

    # Static media files with caching
    location /media/ {
        alias $INSTALL_DIR/media/;
        expires 30d;
        add_header Cache-Control "public, immutable";
        add_header Vary Accept-Encoding;
    }

    location /static/ {
        alias $INSTALL_DIR/static/;
        expires 30d;
        add_header Cache-Control "public, immutable";
        add_header Vary Accept-Encoding;
    }

    # Security configurations
    location ~ /\\.well-known/acme-challenge/ {
        allow all;
    }
}
EOF

ln -sf /etc/nginx/sites-available/quyil /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx

# Setup SSL certificate
log "Setting up SSL certificate with Let's Encrypt..."
certbot --nginx -d $DOMAIN_NAME -d www.$DOMAIN_NAME --non-interactive --agree-tos --email admin@$DOMAIN_NAME

# Create admin user
log "Creating initial admin user..."
read -p "Enter admin email: " ADMIN_EMAIL
read -s -p "Enter admin password: " ADMIN_PASSWORD
echo
sudo -u $QUYIL_USER env \$(cat /etc/quyil/production.env | xargs) $INSTALL_DIR/quyil --create-user "$ADMIN_EMAIL" --user-password "$ADMIN_PASSWORD" --user-role administrator

# Setup log rotation
log "Setting up log rotation..."
cat > /etc/logrotate.d/quyil << EOF
/var/log/quyil/*.log {
    daily
    missingok
    rotate 52
    compress
    delaycompress
    notifempty
    create 644 quyil quyil
    postrotate
        systemctl reload quyil
    endscript
}
EOF

# Create backup script
log "Creating backup script..."
cat > $INSTALL_DIR/backup.sh << 'EOF'
#!/bin/bash
# Quyil backup script

BACKUP_DIR="/opt/quyil/backups"
DATE=$(date +%Y%m%d_%H%M%S)
LOG_FILE="/var/log/quyil/backup.log"

# Database backup
echo "$(date): Starting database backup" >> $LOG_FILE
pg_dump -h localhost -U quyil quyildb | gzip > $BACKUP_DIR/database_$DATE.sql.gz

# Media files backup
echo "$(date): Starting media backup" >> $LOG_FILE
tar -czf $BACKUP_DIR/media_$DATE.tar.gz -C /opt/quyil media/

# Template backup
echo "$(date): Starting template backup" >> $LOG_FILE
tar -czf $BACKUP_DIR/templates_$DATE.tar.gz -C /opt/quyil templates/

# Cleanup old backups (keep 30 days)
find $BACKUP_DIR -name "*.gz" -mtime +30 -delete

echo "$(date): Backup completed" >> $LOG_FILE
EOF

chmod +x $INSTALL_DIR/backup.sh
chown $QUYIL_USER:$QUYIL_USER $INSTALL_DIR/backup.sh

# Add backup to crontab
log "Setting up automated backups..."
(crontab -u $QUYIL_USER -l 2>/dev/null; echo "0 2 * * * $INSTALL_DIR/backup.sh") | crontab -u $QUYIL_USER -

# Setup monitoring
log "Setting up basic monitoring..."
cat > /etc/systemd/system/quyil-monitor.service << EOF
[Unit]
Description=Quyil Health Monitor
After=quyil.service

[Service]
Type=oneshot
ExecStart=/bin/bash -c 'curl -f http://localhost:8080/test || systemctl restart quyil'
EOF

cat > /etc/systemd/system/quyil-monitor.timer << EOF
[Unit]
Description=Run Quyil Health Monitor every 5 minutes
Requires=quyil-monitor.service

[Timer]
OnCalendar=*:0/5

[Install]
WantedBy=timers.target
EOF

systemctl enable quyil-monitor.timer
systemctl start quyil-monitor.timer

log "✅ Quyil CMS production installation completed!"
log ""
log "🌐 Your site should be available at: https://$DOMAIN_NAME"
log "👤 Admin login: $ADMIN_EMAIL"
log "📊 Service status: systemctl status quyil"
log "📝 Logs: journalctl -u quyil -f"
log "🔧 Config: /etc/quyil/production.env"
log ""
log "Next steps:"
log "1. Configure your DNS to point $DOMAIN_NAME to this server"
log "2. Upload your templates to $INSTALL_DIR/templates"
log "3. Create your first content via the API or MCP integration"
log "4. Set up external backups for $INSTALL_DIR/backups"
```

Make the script executable:
```bash
chmod +x quyil-production-install.sh
sudo ./quyil-production-install.sh
```

## Docker Deployment

### Dockerfile

Create a production-ready Dockerfile:

```dockerfile
# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o quyil .

# Production stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata curl

# Create non-root user
RUN addgroup -g 1001 -S quyil && \
    adduser -u 1001 -S quyil -G quyil

# Set working directory
WORKDIR /app

# Create necessary directories
RUN mkdir -p templates media static certs && \
    chown -R quyil:quyil /app

# Copy binary from builder stage
COPY --from=builder /build/quyil .
COPY --chown=quyil:quyil migrations/ migrations/

# Switch to non-root user
USER quyil

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/test || exit 1

# Default command
CMD ["./quyil"]
```

### Docker Compose Configuration

Create a complete stack with `docker-compose.yml`:

```yaml
version: '3.8'

services:
  # Quyil CMS Application
  quyil:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: quyil-app
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      - QUYIL_ENV=production
      - DATABASE_URL=postgres://quyil:${DB_PASSWORD}@postgres:5432/quyildb?sslmode=disable
      - SESSION_SECRET=${SESSION_SECRET}
      - SERVER_ADDRESS=:8080
      - TEMPLATE_DIR=/app/templates
      - MEDIA_DIR=/app/media
      - STATIC_DIR=/app/static
      - MCP_BASE_URL=${PUBLIC_URL}
      - EMBEDDING_ENABLED=${EMBEDDING_ENABLED:-false}
      - EMBEDDING_API_KEY=${EMBEDDING_API_KEY}
    volumes:
      - ./templates:/app/templates:ro
      - quyil_media:/app/media
      - quyil_static:/app/static
    networks:
      - quyil-network
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.quyil.rule=Host(`${DOMAIN}`)"
      - "traefik.http.routers.quyil.entrypoints=websecure"
      - "traefik.http.routers.quyil.tls.certresolver=letsencrypt"
      - "traefik.http.services.quyil.loadbalancer.server.port=8080"

  # PostgreSQL Database
  postgres:
    image: pgvector/pgvector:pg15
    container_name: quyil-postgres
    restart: unless-stopped
    environment:
      - POSTGRES_DB=quyildb
      - POSTGRES_USER=quyil
      - POSTGRES_PASSWORD=${DB_PASSWORD}
      - POSTGRES_INITDB_ARGS=--encoding=UTF-8
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init-scripts:/docker-entrypoint-initdb.d:ro
    networks:
      - quyil-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U quyil -d quyildb"]
      interval: 10s
      timeout: 5s
      retries: 5

  # Reverse Proxy (Traefik)
  traefik:
    image: traefik:v3.0
    container_name: quyil-traefik
    restart: unless-stopped
    command:
      - "--api.dashboard=true"
      - "--providers.docker=true"
      - "--providers.docker.exposedbydefault=false"
      - "--entrypoints.web.address=:80"
      - "--entrypoints.websecure.address=:443"
      - "--certificatesresolvers.letsencrypt.acme.httpchallenge=true"
      - "--certificatesresolvers.letsencrypt.acme.httpchallenge.entrypoint=web"
      - "--certificatesresolvers.letsencrypt.acme.email=${ACME_EMAIL}"
      - "--certificatesresolvers.letsencrypt.acme.storage=/letsencrypt/acme.json"
      - "--global.checknewversion=false"
      - "--global.sendanonymoususage=false"
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - traefik_letsencrypt:/letsencrypt
    networks:
      - quyil-network
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.traefik.rule=Host(`traefik.${DOMAIN}`)"
      - "traefik.http.routers.traefik.entrypoints=websecure"
      - "traefik.http.routers.traefik.tls.certresolver=letsencrypt"
      - "traefik.http.routers.traefik.service=api@internal"

  # Redis (Optional - for session storage in multi-instance setups)
  redis:
    image: redis:7-alpine
    container_name: quyil-redis
    restart: unless-stopped
    command: redis-server --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
    networks:
      - quyil-network
    profiles:
      - redis

volumes:
  postgres_data:
    driver: local
  quyil_media:
    driver: local
  quyil_static:
    driver: local
  traefik_letsencrypt:
    driver: local
  redis_data:
    driver: local

networks:
  quyil-network:
    driver: bridge
```

### Environment Configuration

Create `.env` file for Docker Compose:

```bash
# Domain Configuration
DOMAIN=yourdomain.com
PUBLIC_URL=https://yourdomain.com
ACME_EMAIL=admin@yourdomain.com

# Database Configuration
DB_PASSWORD=your-secure-database-password

# Security Configuration
SESSION_SECRET=your-32-character-secret-key-here

# Redis Configuration (if using)
REDIS_PASSWORD=your-redis-password

# AI Configuration (Optional)
EMBEDDING_ENABLED=true
EMBEDDING_API_KEY=sk-your-openai-api-key
```

### Docker Deployment Commands

```bash
# Clone repository
git clone https://github.com/rptony/quyil.git
cd quyil

# Configure environment
cp .env.example .env
nano .env  # Edit with your values

# Build and start services
docker-compose up -d

# Run database migrations
docker-compose exec quyil ./quyil --migrate

# Create admin user
docker-compose exec quyil ./quyil --create-user admin@yourdomain.com \
    --user-password AdminPassword123 --user-role administrator

# View logs
docker-compose logs -f quyil

# Update application
docker-compose pull
docker-compose up -d --force-recreate quyil
```

## Cloud Deployment

### AWS Deployment (ECS Fargate)

**Infrastructure as Code (Terraform):**

```hcl
# terraform/main.tf
provider "aws" {
  region = var.aws_region
}

# VPC and Networking
module "vpc" {
  source = "terraform-aws-modules/vpc/aws"
  
  name = "quyil-vpc"
  cidr = "10.0.0.0/16"
  
  azs             = ["${var.aws_region}a", "${var.aws_region}b"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24"]
  
  enable_nat_gateway = true
  enable_vpn_gateway = false
  
  tags = {
    Environment = var.environment
  }
}

# RDS PostgreSQL
resource "aws_db_subnet_group" "quyil" {
  name       = "quyil"
  subnet_ids = module.vpc.private_subnets
  
  tags = {
    Name = "Quyil DB subnet group"
  }
}

resource "aws_db_instance" "quyil" {
  identifier = "quyil-${var.environment}"
  
  engine         = "postgres"
  engine_version = "15.4"
  instance_class = var.db_instance_class
  
  allocated_storage     = 20
  max_allocated_storage = 100
  
  db_name  = "quyildb"
  username = "quyil"
  password = var.db_password
  
  vpc_security_group_ids = [aws_security_group.rds.id]
  db_subnet_group_name   = aws_db_subnet_group.quyil.name
  
  backup_retention_period = 7
  backup_window          = "03:00-04:00"
  maintenance_window     = "Mon:04:00-Mon:05:00"
  
  skip_final_snapshot = var.environment == "development"
  
  tags = {
    Environment = var.environment
  }
}

# ECS Cluster
resource "aws_ecs_cluster" "quyil" {
  name = "quyil-${var.environment}"
  
  capacity_providers = ["FARGATE"]
  
  default_capacity_provider_strategy {
    capacity_provider = "FARGATE"
    weight           = 1
  }
  
  setting {
    name  = "containerInsights"
    value = "enabled"
  }
}

# Application Load Balancer
resource "aws_lb" "quyil" {
  name               = "quyil-${var.environment}"
  internal           = false
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb.id]
  subnets           = module.vpc.public_subnets
  
  enable_deletion_protection = var.environment == "production"
  
  tags = {
    Environment = var.environment
  }
}

# ECS Service
resource "aws_ecs_service" "quyil" {
  name            = "quyil"
  cluster         = aws_ecs_cluster.quyil.id
  task_definition = aws_ecs_task_definition.quyil.arn
  desired_count   = var.app_count
  
  launch_type = "FARGATE"
  
  network_configuration {
    security_groups  = [aws_security_group.ecs_tasks.id]
    subnets         = module.vpc.private_subnets
    assign_public_ip = false
  }
  
  load_balancer {
    target_group_arn = aws_lb_target_group.quyil.arn
    container_name   = "quyil"
    container_port   = 8080
  }
  
  depends_on = [aws_lb_listener.quyil]
}

# Task Definition
resource "aws_ecs_task_definition" "quyil" {
  family                   = "quyil-${var.environment}"
  network_mode            = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                     = var.fargate_cpu
  memory                  = var.fargate_memory
  execution_role_arn      = aws_iam_role.ecs_task_execution_role.arn
  task_role_arn          = aws_iam_role.ecs_task_role.arn
  
  container_definitions = jsonencode([
    {
      name  = "quyil"
      image = "${var.container_image}:${var.app_version}"
      
      portMappings = [
        {
          containerPort = 8080
          hostPort      = 8080
        }
      ]
      
      environment = [
        {
          name  = "QUYIL_ENV"
          value = "production"
        },
        {
          name  = "DATABASE_URL"
          value = "postgres://${aws_db_instance.quyil.username}:${var.db_password}@${aws_db_instance.quyil.endpoint}/${aws_db_instance.quyil.db_name}?sslmode=require"
        },
        {
          name  = "SESSION_SECRET"
          value = var.session_secret
        },
        {
          name  = "MCP_BASE_URL"
          value = "https://${var.domain_name}"
        }
      ]
      
      secrets = [
        {
          name      = "EMBEDDING_API_KEY"
          valueFrom = aws_secretsmanager_secret.openai_key.arn
        }
      ]
      
      logConfiguration = {
        logDriver = "awslogs"
        options = {
          awslogs-group         = aws_cloudwatch_log_group.quyil.name
          awslogs-region        = var.aws_region
          awslogs-stream-prefix = "ecs"
        }
      }
      
      healthCheck = {
        command     = ["CMD-SHELL", "curl -f http://localhost:8080/test || exit 1"]
        interval    = 30
        timeout     = 5
        retries     = 3
        startPeriod = 60
      }
    }
  ])
}
```

### Google Cloud Platform (Cloud Run)

**Deploy to Cloud Run:**

```bash
# Build and deploy to Cloud Run
gcloud builds submit --tag gcr.io/PROJECT_ID/quyil
gcloud run deploy quyil \
    --image gcr.io/PROJECT_ID/quyil \
    --platform managed \
    --region us-central1 \
    --allow-unauthenticated \
    --set-env-vars QUYIL_ENV=production \
    --set-env-vars DATABASE_URL="postgres://quyil:password@/quyildb?host=/cloudsql/PROJECT_ID:us-central1:quyil-db" \
    --set-env-vars SESSION_SECRET="your-secret-key" \
    --add-cloudsql-instances PROJECT_ID:us-central1:quyil-db
```

### Digital Ocean App Platform

**App Spec (app.yaml):**

```yaml
name: quyil-cms
services:
- name: quyil
  source_dir: /
  github:
    repo: your-username/quyil
    branch: main
  run_command: ./quyil
  environment_slug: go
  instance_count: 1
  instance_size_slug: basic-xxs
  
  envs:
  - key: QUYIL_ENV
    value: production
  - key: DATABASE_URL
    value: ${quyil-db.DATABASE_URL}
  - key: SESSION_SECRET
    value: your-session-secret
    type: SECRET
  - key: EMBEDDING_API_KEY
    value: your-openai-key
    type: SECRET
  
  health_check:
    http_path: /test
    
databases:
- engine: PG
  name: quyil-db
  num_nodes: 1
  size: db-s-1vcpu-1gb
  version: "15"
```

## Security Configuration

### HTTPS/TLS Setup

**Let's Encrypt with Built-in Support:**

```bash
# Environment configuration for automatic HTTPS
TLS_ENABLED=true
TLS_AUTO_CERT=true
TLS_DOMAINS=yourdomain.com,www.yourdomain.com
TLS_CACHE_DIR=/opt/quyil/certs
```

**Manual Certificates:**

```bash
# Manual certificate configuration
TLS_ENABLED=true
TLS_AUTO_CERT=false
TLS_CERT_FILE=/etc/ssl/certs/yourdomain.com.pem
TLS_KEY_FILE=/etc/ssl/private/yourdomain.com.key
```

### Security Headers

Configure nginx with security headers:

```nginx
# /etc/nginx/sites-available/quyil-secure
server {
    listen 443 ssl http2;
    server_name yourdomain.com;
    
    # SSL Configuration
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;
    ssl_session_timeout 1d;
    ssl_session_cache shared:SSL:50m;
    ssl_session_tickets off;
    
    # Modern configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    
    # HSTS
    add_header Strict-Transport-Security "max-age=63072000" always;
    
    # Security headers
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline';" always;
    
    # Rate limiting
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req_zone $binary_remote_addr zone=login:10m rate=1r/s;
    
    location /api/ {
        limit_req zone=api burst=20 nodelay;
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    location /api/auth/login {
        limit_req zone=login burst=5 nodelay;
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### Firewall Configuration

**UFW (Ubuntu Firewall):**

```bash
# Basic firewall setup
ufw default deny incoming
ufw default allow outgoing
ufw allow ssh
ufw allow 'Nginx Full'
ufw enable

# Application-specific rules
ufw allow from 10.0.0.0/8 to any port 5432  # Database access from private network
ufw allow 8080  # Application port (if not using reverse proxy)
```

### Database Security

**PostgreSQL Security Configuration:**

```sql
-- Create dedicated database user
CREATE USER quyil WITH ENCRYPTED PASSWORD 'very_secure_password';
CREATE DATABASE quyildb OWNER quyil;

-- Grant minimal required permissions
GRANT CONNECT ON DATABASE quyildb TO quyil;
\c quyildb
GRANT USAGE ON SCHEMA public TO quyil;
GRANT CREATE ON SCHEMA public TO quyil;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO quyil;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO quyil;

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS pgvector;
```

**Connection Security (`postgresql.conf`):**

```
# Connection settings
listen_addresses = 'localhost'
port = 5432
max_connections = 100

# SSL settings
ssl = on
ssl_cert_file = 'server.crt'
ssl_key_file = 'server.key'
ssl_ciphers = 'HIGH:MEDIUM:+3DES:!aNULL'
ssl_prefer_server_ciphers = on

# Authentication
password_encryption = scram-sha-256
```

## Monitoring and Maintenance

### Health Checks

**Built-in Health Check Endpoint:**

```bash
# Basic health check
curl -f http://localhost:8080/test

# Extended health check with monitoring script
cat > /opt/quyil/health-check.sh << 'EOF'
#!/bin/bash

# Health check endpoint
if ! curl -f -s http://localhost:8080/test > /dev/null; then
    echo "$(date): Health check failed - application not responding" >> /var/log/quyil/health.log
    exit 1
fi

# Database connectivity check
if ! sudo -u quyil psql -h localhost -U quyil -d quyildb -c "SELECT 1" > /dev/null 2>&1; then
    echo "$(date): Health check failed - database not accessible" >> /var/log/quyil/health.log
    exit 1
fi

# Disk space check (warn if > 80%)
DISK_USAGE=$(df /opt/quyil | awk 'NR==2 {print $5}' | sed 's/%//')
if [ $DISK_USAGE -gt 80 ]; then
    echo "$(date): Warning - disk usage at ${DISK_USAGE}%" >> /var/log/quyil/health.log
fi

echo "$(date): Health check passed" >> /var/log/quyil/health.log
EOF

chmod +x /opt/quyil/health-check.sh
```

### Prometheus Monitoring

**Prometheus Configuration:**

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'quyil'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 30s
```

**Grafana Dashboard:**

Create dashboard with these key metrics:
- HTTP request rate and response times
- Database connection pool status
- Memory and CPU usage
- Error rates by endpoint
- Active user sessions

### Log Management

**Structured Logging Setup:**

```bash
# Log rotation configuration
cat > /etc/logrotate.d/quyil << EOF
/var/log/quyil/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 quyil quyil
    postrotate
        systemctl reload quyil
    endscript
}
EOF

# Centralized logging with rsyslog
cat > /etc/rsyslog.d/99-quyil.conf << EOF
# Quyil application logs
:programname, isequal, "quyil" /var/log/quyil/application.log
& stop
EOF

systemctl restart rsyslog
```

### Alerting Setup

**Basic Alerting Script:**

```bash
#!/bin/bash
# /opt/quyil/alerting.sh

WEBHOOK_URL="https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK"
SERVICE_NAME="quyil"

# Check if service is running
if ! systemctl is-active --quiet $SERVICE_NAME; then
    curl -X POST -H 'Content-type: application/json' \
        --data "{\"text\":\"🚨 Alert: $SERVICE_NAME service is down on $(hostname)\"}" \
        $WEBHOOK_URL
fi

# Check disk space
DISK_USAGE=$(df /opt/quyil | awk 'NR==2 {print $5}' | sed 's/%//')
if [ $DISK_USAGE -gt 90 ]; then
    curl -X POST -H 'Content-type: application/json' \
        --data "{\"text\":\"⚠️ Warning: Disk usage at ${DISK_USAGE}% on $(hostname)\"}" \
        $WEBHOOK_URL
fi

# Check memory usage
MEMORY_USAGE=$(free | awk 'NR==2{printf "%.0f", $3*100/$2}')
if [ $MEMORY_USAGE -gt 90 ]; then
    curl -X POST -H 'Content-type: application/json' \
        --data "{\"text\":\"⚠️ Warning: Memory usage at ${MEMORY_USAGE}% on $(hostname)\"}" \
        $WEBHOOK_URL
fi
```

Add to crontab:
```bash
# Check every 5 minutes
*/5 * * * * /opt/quyil/alerting.sh
```

## Scaling and Performance

### Horizontal Scaling

**Load Balancer Configuration (nginx):**

```nginx
# /etc/nginx/sites-available/quyil-scaled
upstream quyil_backend {
    least_conn;
    server 10.0.1.10:8080 max_fails=3 fail_timeout=30s;
    server 10.0.1.11:8080 max_fails=3 fail_timeout=30s;
    server 10.0.1.12:8080 max_fails=3 fail_timeout=30s;
    
    # Health check
    keepalive 32;
}

server {
    listen 443 ssl http2;
    server_name yourdomain.com;
    
    location / {
        proxy_pass http://quyil_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Connection pooling
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        
        # Timeouts
        proxy_connect_timeout 5s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
    
    # Sticky sessions for admin interface (if needed)
    location /admin/ {
        ip_hash;
        proxy_pass http://quyil_backend;
        # ... same proxy settings
    }
}
```

**Kubernetes Horizontal Pod Autoscaler:**

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: quyil-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: quyil
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
      - type: Percent
        value: 50
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 60
      policies:
      - type: Percent
        value: 100
        periodSeconds: 15
```

### Database Scaling

**Read Replicas Setup:**

```bash
# Environment configuration for read replicas
DATABASE_URL=postgres://quyil:password@primary.db.example.com:5432/quyildb?sslmode=require
DATABASE_READ_URL=postgres://quyil:password@read.db.example.com:5432/quyildb?sslmode=require

# Connection pool settings for high load
DB_MAX_OPEN_CONNS=50
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=300  # 5 minutes
```

**Connection Pooling with PgBouncer:**

```ini
# /etc/pgbouncer/pgbouncer.ini
[databases]
quyildb = host=localhost port=5432 dbname=quyildb

[pgbouncer]
listen_port = 6432
listen_addr = 127.0.0.1
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt
pool_mode = transaction
server_reset_query = DISCARD ALL
max_client_conn = 200
default_pool_size = 25
reserve_pool_size = 5
```

### CDN Integration

**CloudFlare Configuration:**

```javascript
// CloudFlare Workers script for dynamic content caching
addEventListener('fetch', event => {
  event.respondWith(handleRequest(event.request))
})

async function handleRequest(request) {
  const url = new URL(request.url)
  
  // Cache static content for longer
  if (url.pathname.startsWith('/media/') || url.pathname.startsWith('/static/')) {
    const response = await fetch(request)
    const newResponse = new Response(response.body, response)
    newResponse.headers.set('Cache-Control', 'public, max-age=86400')
    return newResponse
  }
  
  // Cache API responses briefly
  if (url.pathname.startsWith('/api/public/')) {
    const cacheKey = new Request(url.toString(), request)
    const cache = caches.default
    let response = await cache.match(cacheKey)
    
    if (!response) {
      response = await fetch(request)
      const responseClone = response.clone()
      responseClone.headers.set('Cache-Control', 'public, max-age=300')
      event.waitUntil(cache.put(cacheKey, responseClone))
    }
    
    return response
  }
  
  // No caching for other requests
  return fetch(request)
}
```

## Backup and Recovery

### Automated Backup System

**Comprehensive Backup Script:**

```bash
#!/bin/bash
# /opt/quyil/backup-system.sh

set -e

# Configuration
BACKUP_DIR="/opt/quyil/backups"
S3_BUCKET="your-backup-bucket"
RETENTION_DAYS=30
DATE=$(date +%Y%m%d_%H%M%S)
LOG_FILE="/var/log/quyil/backup.log"

log() {
    echo "$(date '+%Y-%m-%d %H:%M:%S'): $1" >> $LOG_FILE
    echo "$1"
}

# Create backup directory
mkdir -p $BACKUP_DIR/{database,media,templates,config}

log "Starting backup process"

# Database backup
log "Backing up database..."
export PGPASSWORD="$DB_PASSWORD"
pg_dump -h localhost -U quyil quyildb | gzip > $BACKUP_DIR/database/quyildb_$DATE.sql.gz

# Media files backup (incremental)
log "Backing up media files..."
rsync -av --link-dest=$BACKUP_DIR/media/latest /opt/quyil/media/ $BACKUP_DIR/media/$DATE/
rm -f $BACKUP_DIR/media/latest
ln -s $DATE $BACKUP_DIR/media/latest

# Templates backup
log "Backing up templates..."
tar -czf $BACKUP_DIR/templates/templates_$DATE.tar.gz -C /opt/quyil templates/

# Configuration backup
log "Backing up configuration..."
cp /etc/quyil/production.env $BACKUP_DIR/config/production_$DATE.env
cp /etc/systemd/system/quyil.service $BACKUP_DIR/config/quyil_$DATE.service

# Upload to S3 (if configured)
if command -v aws &> /dev/null && [ ! -z "$S3_BUCKET" ]; then
    log "Uploading backups to S3..."
    aws s3 sync $BACKUP_DIR s3://$S3_BUCKET/quyil-backups/$(hostname)/ --storage-class STANDARD_IA
fi

# Cleanup old local backups
log "Cleaning up old backups..."
find $BACKUP_DIR -name "*.gz" -mtime +$RETENTION_DAYS -delete
find $BACKUP_DIR -name "*.tar.gz" -mtime +$RETENTION_DAYS -delete
find $BACKUP_DIR/media -maxdepth 1 -type d -mtime +$RETENTION_DAYS -exec rm -rf {} +

# Verify backup integrity
log "Verifying backup integrity..."
if gzip -t $BACKUP_DIR/database/quyildb_$DATE.sql.gz; then
    log "Database backup verification: PASSED"
else
    log "Database backup verification: FAILED"
    exit 1
fi

log "Backup process completed successfully"

# Send notification
if [ ! -z "$WEBHOOK_URL" ]; then
    curl -X POST -H 'Content-type: application/json' \
        --data "{\"text\":\"✅ Backup completed successfully for $(hostname) at $(date)\"}" \
        $WEBHOOK_URL
fi
```

### Disaster Recovery Plan

**Recovery Procedure:**

1. **Prepare New Server:**
```bash
# Install base system
./quyil-production-install.sh

# Stop services
systemctl stop quyil nginx
```

2. **Restore Database:**
```bash
# Restore database
gunzip -c quyildb_backup.sql.gz | sudo -u postgres psql quyildb
```

3. **Restore Files:**
```bash
# Restore media files
rsync -av backup/media/latest/ /opt/quyil/media/

# Restore templates
tar -xzf templates_backup.tar.gz -C /opt/quyil/

# Restore configuration
cp production_backup.env /etc/quyil/production.env
chown quyil:quyil /etc/quyil/production.env
chmod 600 /etc/quyil/production.env
```

4. **Start Services:**
```bash
systemctl start quyil nginx
systemctl status quyil
```

**Recovery Testing:**

```bash
#!/bin/bash
# /opt/quyil/test-recovery.sh

# Test database connectivity
if sudo -u quyil psql -h localhost -U quyil -d quyildb -c "SELECT COUNT(*) FROM content"; then
    echo "✅ Database recovery test: PASSED"
else
    echo "❌ Database recovery test: FAILED"
    exit 1
fi

# Test application startup
if curl -f http://localhost:8080/test; then
    echo "✅ Application recovery test: PASSED"
else
    echo "❌ Application recovery test: FAILED"
    exit 1
fi

echo "🎉 Recovery test completed successfully"
```

## Troubleshooting

### Common Issues and Solutions

**Service Won't Start:**

```bash
# Check service status
systemctl status quyil

# Check logs
journalctl -u quyil -n 50 --no-pager

# Common causes:
# 1. Database connection issues
sudo -u quyil psql -h localhost -U quyil -d quyildb -c "SELECT 1"

# 2. Port already in use
ss -tlnp | grep :8080

# 3. Permission issues
ls -la /opt/quyil/
chown -R quyil:quyil /opt/quyil

# 4. Missing environment variables
sudo -u quyil env | grep -E "(DATABASE_URL|SESSION_SECRET)"
```

**Database Connection Problems:**

```bash
# Test database connectivity
pg_isready -h localhost -p 5432 -U quyil

# Check PostgreSQL status
systemctl status postgresql

# Verify user permissions
sudo -u postgres psql -c "\du quyil"

# Check database existence
sudo -u postgres psql -c "\l" | grep quyildb

# Test SSL connection
psql "postgres://quyil:password@localhost:5432/quyildb?sslmode=require"
```

**Performance Issues:**

```bash
# Monitor resource usage
htop
iotop
netstat -i

# Check database performance
sudo -u postgres psql quyildb -c "
SELECT query, mean_time, calls 
FROM pg_stat_statements 
ORDER BY mean_time DESC 
LIMIT 10;"

# Monitor slow queries
tail -f /var/log/postgresql/postgresql-*.log | grep "slow query"

# Check connection pool status
sudo -u quyil psql -d quyildb -c "
SELECT count(*) as connections, state 
FROM pg_stat_activity 
WHERE usename = 'quyil' 
GROUP BY state;"
```

**Memory Issues:**

```bash
# Check memory usage
free -h
cat /proc/meminfo

# Monitor application memory
ps aux | grep quyil
pmap $(pgrep quyil)

# Check for memory leaks
valgrind --tool=memcheck --leak-check=full ./quyil
```

**SSL/TLS Issues:**

```bash
# Test SSL certificate
openssl s_client -connect yourdomain.com:443 -servername yourdomain.com

# Check certificate expiration
echo | openssl s_client -connect yourdomain.com:443 2>/dev/null | openssl x509 -noout -dates

# Verify Let's Encrypt renewal
certbot certificates
certbot renew --dry-run

# Check TLS configuration
nmap --script ssl-enum-ciphers -p 443 yourdomain.com
```

### Debug Mode

**Enable Debug Logging:**

```bash
# Add to environment file
DEBUG=true
LOG_LEVEL=debug

# Restart service
systemctl restart quyil

# Monitor debug logs
journalctl -u quyil -f | grep DEBUG
```

### Performance Tuning

**Database Optimization:**

```sql
-- PostgreSQL performance tuning
ALTER SYSTEM SET shared_buffers = '256MB';
ALTER SYSTEM SET effective_cache_size = '1GB';
ALTER SYSTEM SET maintenance_work_mem = '64MB';
ALTER SYSTEM SET checkpoint_completion_target = 0.9;
ALTER SYSTEM SET wal_buffers = '16MB';
ALTER SYSTEM SET default_statistics_target = 100;
ALTER SYSTEM SET random_page_cost = 1.1;
ALTER SYSTEM SET effective_io_concurrency = 200;

-- Reload configuration
SELECT pg_reload_conf();

-- Analyze tables
ANALYZE;

-- Update query planner statistics
VACUUM ANALYZE;
```

**Application Tuning:**

```bash
# Environment variables for performance
DB_MAX_OPEN_CONNS=50
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=300

# Systemd service limits
LimitNOFILE=65536
LimitNPROC=512

# Memory allocation
GOGC=100  # Go garbage collector target percentage
GOMEMLIMIT=1GiB  # Go memory limit
```

## Update Procedures

### Zero-Downtime Updates

**Rolling Update Process:**

```bash
#!/bin/bash
# /opt/quyil/update.sh

set -e

CURRENT_VERSION=$(./quyil --version 2>/dev/null | grep -o 'v[0-9.]*' || echo "unknown")
NEW_VERSION=${1:-"latest"}

log() {
    echo "$(date): $1" | tee -a /var/log/quyil/update.log
}

log "Starting update from $CURRENT_VERSION to $NEW_VERSION"

# Download new version
log "Downloading new version..."
curl -L "https://github.com/rptony/quyil/releases/download/$NEW_VERSION/quyil-linux-amd64" -o /tmp/quyil-new

# Verify download
if ! /tmp/quyil-new --version; then
    log "ERROR: Downloaded binary is not valid"
    exit 1
fi

# Run any database migrations
log "Running database migrations..."
sudo -u quyil env $(cat /etc/quyil/production.env | xargs) /tmp/quyil-new --migrate

# Backup current binary
log "Backing up current binary..."
cp /opt/quyil/quyil /opt/quyil/quyil.backup

# Atomic replacement
log "Updating binary..."
mv /tmp/quyil-new /opt/quyil/quyil
chown quyil:quyil /opt/quyil/quyil
chmod +x /opt/quyil/quyil

# Restart service
log "Restarting service..."
systemctl restart quyil

# Health check
sleep 5
if curl -f http://localhost:8080/test; then
    log "Update completed successfully"
    rm -f /opt/quyil/quyil.backup
else
    log "Health check failed, rolling back..."
    mv /opt/quyil/quyil.backup /opt/quyil/quyil
    systemctl restart quyil
    exit 1
fi

# Cleanup
log "Cleaning up..."
systemctl daemon-reload

log "Update process completed"
```

### Automated Updates

**GitHub Actions Deployment:**

```yaml
# .github/workflows/deploy.yml
name: Deploy to Production

on:
  release:
    types: [published]

jobs:
  deploy:
    runs-on: ubuntu-latest
    
    steps:
    - name: Deploy to server
      uses: appleboy/ssh-action@v0.1.5
      with:
        host: ${{ secrets.HOST }}
        username: ${{ secrets.USERNAME }}
        key: ${{ secrets.SSH_KEY }}
        script: |
          cd /opt/quyil
          ./update.sh ${{ github.event.release.tag_name }}
```

---


For specific deployment questions or advanced configurations, refer to the [API documentation](api.md) or join our [community Discord](https://discord.gg/VPf23YBc36) for support.