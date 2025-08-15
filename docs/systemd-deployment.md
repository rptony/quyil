# Quyil Systemd Deployment Guide

## Overview

Quyil is designed to run as a systemd service with all configuration provided through environment variables, making it ideal for production deployments.

## Systemd Service File

Create `/etc/systemd/system/quyil.service`:

```ini
[Unit]
Description=Quyil CMS
Documentation=https://github.com/rptony/quyil
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=quyil
Group=quyil
WorkingDirectory=/opt/quyil

# Single binary execution
ExecStart=/opt/quyil/quyil

# All configuration via environment variables
Environment="QUYIL_ENV=production"

# Database Configuration
Environment="DB_HOST=localhost"
Environment="DB_PORT=5432"
Environment="DB_USER=quyil"
Environment="DB_PASSWORD=secure_password_here"
Environment="DB_NAME=quyildb"

# Or use DATABASE_URL instead
# Environment="DATABASE_URL=postgres://quyil:password@localhost:5432/quyildb?sslmode=disable"

# Server Configuration
Environment="SERVER_ADDRESS=:8080"
Environment="SESSION_SECRET=your-32-character-secret-key-here"

# Directory Configuration
Environment="TEMPLATE_DIR=/opt/quyil/templates"
Environment="MEDIA_DIR=/opt/quyil/media"
Environment="STATIC_DIR=/opt/quyil/static"

# MCP Configuration
Environment="MCP_BASE_URL=https://yourdomain.com"

# Optional: Embedding/AI Configuration
# Environment="EMBEDDING_ENABLED=true"
# Environment="EMBEDDING_PROVIDER=openai"
# Environment="EMBEDDING_API_KEY=sk-..."
# Environment="EMBEDDING_MODEL=text-embedding-3-small"

# Optional: TLS Configuration
# Environment="TLS_ENABLED=true"
# Environment="TLS_AUTO_CERT=true"
# Environment="TLS_DOMAINS=yourdomain.com,www.yourdomain.com"
# Environment="TLS_CACHE_DIR=/opt/quyil/certs"

# Restart policy
Restart=always
RestartSec=10

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/quyil/media /opt/quyil/templates /opt/quyil/static

# Resource limits
LimitNOFILE=65536
LimitNPROC=512

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=quyil

[Install]
WantedBy=multi-user.target
```

## Installation Steps

### 1. Create System User

```bash
# Create dedicated user for Quyil
sudo useradd -r -s /bin/false -d /opt/quyil quyil
```

### 2. Set Up Directory Structure

```bash
# Create application directory
sudo mkdir -p /opt/quyil/{templates,media,static,certs}

# Copy binary
sudo cp quyil /opt/quyil/

# Set permissions
sudo chown -R quyil:quyil /opt/quyil
sudo chmod 755 /opt/quyil/quyil
```

### 3. Initial Setup

```bash
# Run migrations (one-time setup)
sudo -u quyil DB_HOST=localhost DB_USER=quyil DB_PASSWORD=password DB_NAME=quyildb \
  /opt/quyil/quyil --migrate

# Create admin user
sudo -u quyil DB_HOST=localhost DB_USER=quyil DB_PASSWORD=password DB_NAME=quyildb \
  /opt/quyil/quyil --create-user admin@example.com \
  --user-password AdminPassword123 --user-role administrator
```

### 4. Enable and Start Service

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service to start on boot
sudo systemctl enable quyil

# Start the service
sudo systemctl start quyil

# Check status
sudo systemctl status quyil

# View logs
sudo journalctl -u quyil -f
```

## Environment Variables Reference

All configuration can be provided via environment variables:

| Variable | Description | Example |
|----------|-------------|---------|
| `QUYIL_ENV` | Environment mode | `production` |
| `DATABASE_URL` | Full database connection string | `postgres://user:pass@host/db` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `quyil` |
| `DB_PASSWORD` | Database password | `secure_password` |
| `DB_NAME` | Database name | `quyildb` |
| `SESSION_SECRET` | Session encryption key | 32-char random string |
| `SERVER_ADDRESS` | Listen address | `:8080` |
| `TEMPLATE_DIR` | Template directory | `/opt/quyil/templates` |
| `MEDIA_DIR` | Media upload directory | `/opt/quyil/media` |
| `STATIC_DIR` | Static files directory | `/opt/quyil/static` |
| `MCP_BASE_URL` | Public URL for MCP | `https://yourdomain.com` |
| `EMBEDDING_ENABLED` | Enable AI embeddings | `true` |
| `EMBEDDING_API_KEY` | OpenAI API key | `sk-...` |
| `TLS_ENABLED` | Enable HTTPS | `true` |
| `TLS_AUTO_CERT` | Use Let's Encrypt | `true` |
| `TLS_DOMAINS` | Domains for cert | `example.com` |

## Alternative: Using EnvironmentFile

For better secret management, use an environment file:

```ini
# /etc/systemd/system/quyil.service
[Service]
EnvironmentFile=/etc/quyil/quyil.env
ExecStart=/opt/quyil/quyil
```

Create `/etc/quyil/quyil.env`:
```bash
# Secrets file - protect with proper permissions
DB_PASSWORD=very_secure_password
SESSION_SECRET=random_32_character_secret_key
EMBEDDING_API_KEY=sk-your-openai-key
```

Secure the file:
```bash
sudo chmod 600 /etc/quyil/quyil.env
sudo chown quyil:quyil /etc/quyil/quyil.env
```

## Production Best Practices

### 1. Use a Reverse Proxy

Configure nginx as reverse proxy:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name yourdomain.com;

    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /media/ {
        alias /opt/quyil/media/;
        expires 30d;
        add_header Cache-Control "public, immutable";
    }

    location /static/ {
        alias /opt/quyil/static/;
        expires 30d;
        add_header Cache-Control "public, immutable";
    }
}
```

### 2. Database Connection Pooling

Set connection pool limits in environment:
```ini
Environment="DB_MAX_OPEN_CONNS=25"
Environment="DB_MAX_IDLE_CONNS=5"
```

### 3. Monitoring

Add health check endpoint monitoring:
```bash
# Simple health check
curl -f http://localhost:8080/health || systemctl restart quyil
```

### 4. Backup Strategy

Create backup script `/opt/quyil/backup.sh`:
```bash
#!/bin/bash
# Database backup
pg_dump -h localhost -U quyil quyildb > /backup/quyil-$(date +%Y%m%d).sql

# Media files backup
rsync -av /opt/quyil/media/ /backup/media/

# Template backup
rsync -av /opt/quyil/templates/ /backup/templates/
```

Add to crontab:
```bash
0 2 * * * /opt/quyil/backup.sh
```

## Troubleshooting

### Service Won't Start

Check logs:
```bash
sudo journalctl -u quyil -n 50 --no-pager
```

Common issues:
- Database not reachable
- Incorrect permissions on directories
- Port already in use
- Missing environment variables

### Permission Errors

Ensure ownership:
```bash
sudo chown -R quyil:quyil /opt/quyil
```

### Database Connection Issues

Test connection:
```bash
sudo -u quyil psql -h localhost -U quyil -d quyildb -c "SELECT 1"
```

## Zero-Downtime Updates

For zero-downtime deployments:

```bash
# Build new binary
go build -o quyil.new

# Copy to server
sudo cp quyil.new /opt/quyil/

# Atomic replace
sudo mv /opt/quyil/quyil.new /opt/quyil/quyil

# Reload service
sudo systemctl reload quyil
```

## Conclusion

Quyil's design as a single binary with environment-based configuration makes it perfect for systemd deployment. This approach provides:

- **Simple deployment** - Just one binary file
- **Easy configuration** - All settings via environment
- **Security** - Systemd sandboxing and restrictions
- **Reliability** - Automatic restarts and monitoring
- **Maintainability** - Standard Linux service management

The entire CMS runs from a single `quyil` binary with no external dependencies beyond PostgreSQL, exactly as originally designed.