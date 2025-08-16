<div align="center">

<h1>
  <br>
  <a href="https://github.com/rptony/quyil"><img src="https://raw.githubusercontent.com/rptony/quyil/main/assets/logo.png" alt="Quyil CMS" width="200"></a>
  <br>
  Quyil CMS
  <br>
</h1>

<h4>A powerful headless CMS written in Go with AI integration and vector search capabilities</h4>

<p>
  <a href="#key-features">Key Features</a> •
  <a href="#tech-stack">Tech Stack</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#installation">Installation</a> •
  <a href="#usage">Usage</a> •
  <a href="#api">API</a> •
  <a href="#contributing">Contributing</a> •
  <a href="#license">License</a>
</p>

<p>
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/PostgreSQL-14+-316192?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/License-AGPL%20v3-blue.svg?style=for-the-badge" alt="License">
</p>

<p>
  <img src="https://img.shields.io/github/last-commit/rptony/quyil?style=flat-square" alt="Last Commit">
  <img src="https://img.shields.io/github/commit-activity/m/rptony/quyil?style=flat-square" alt="Commit Activity">
  <img src="https://img.shields.io/github/code-size/rptony/quyil?style=flat-square" alt="Code Size">
  <img src="https://img.shields.io/github/stars/rptony/quyil?style=flat-square" alt="Stars">
</p>

</div>

---

## ✨ Key Features

<table>
<tr>
<td>

### 🏗️ **Core Architecture**
- 🚀 **Headless CMS** - API-first architecture
- 🔄 **Dual Output** - Serves both HTML and JSON/Markdown
- 🗄️ **PostgreSQL** - Robust data storage with pgvector
- ⚡ **Prepared Statements** - Optimized SQL with goyesql
- 🎯 **Go-powered** - Fast, concurrent, and efficient

### 🤖 **AI Integration**
- 🧠 **MCP Support** - Model Context Protocol for AI agents
- 🔍 **RAG Capabilities** - Vector search for semantic queries
- 📊 **OpenAI Embeddings** - Content vectorization
- 🤝 **AI-Friendly API** - Built for ChatGPT/Claude integration

</td>
<td>

### 👥 **User Management**
- 🔐 **RBAC** - Administrator, Editor, Subscriber roles
- 🎫 **API Tokens** - Secure token-based authentication
- 👤 **User Profiles** - Rich author information
- 🔑 **CLI Management** - Create users and tokens via CLI

### 📝 **Content Features**
- 📄 **Flexible Content Types** - Pages and Blog posts
- 🏷️ **Taxonomies** - Categories and Tags
- 🖼️ **Media Management** - Image uploads with thumbnails
- 🔗 **SEO Ready** - Sitemaps, RSS feeds, meta tags
- 📱 **Responsive Templates** - Mobile-first design

</td>
</tr>
</table>

## 🛠️ Tech Stack

<div align="center">

| Category | Technologies |
|----------|-------------|
| **Backend** | ![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?logo=postgresql&logoColor=white) ![pgvector](https://img.shields.io/badge/pgvector-336791?logo=postgresql&logoColor=white) |
| **AI/ML** | ![OpenAI](https://img.shields.io/badge/OpenAI-412991?logo=openai&logoColor=white) ![MCP](https://img.shields.io/badge/MCP-Protocol-blue) ![RAG](https://img.shields.io/badge/RAG-Enabled-green) |
| **Frontend** | ![HTML5](https://img.shields.io/badge/HTML5-E34F26?logo=html5&logoColor=white) ![Tailwind](https://img.shields.io/badge/Tailwind-38B2AC?logo=tailwind-css&logoColor=white) ![Go Templates](https://img.shields.io/badge/Go_Templates-00ADD8?logo=go&logoColor=white) |
| **DevOps** | ![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white) ![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-2088FF?logo=github-actions&logoColor=white) ![Let's Encrypt](https://img.shields.io/badge/Let's_Encrypt-003A70?logo=letsencrypt&logoColor=white) |

</div>

## 🚀 Quick Start

### Prerequisites

- **Go 1.21+** - [Download](https://golang.org/dl/)
- **PostgreSQL 14+** with pgvector extension - [Install Guide](https://github.com/pgvector/pgvector)
- **Git** - [Download](https://git-scm.com/)

### One-Line Install

```bash
git clone https://github.com/rptony/quyil.git && cd quyil && go build . && ./quyil --migrate
```

## 📦 Installation

### 1️⃣ Clone the Repository

```bash
git clone https://github.com/rptony/quyil.git
cd quyil
```

### 2️⃣ Set Up Environment

Create a `.env` file or set environment variables:

```bash
# Database
DATABASE_URL=postgres://user:password@localhost/quyil?sslmode=disable

# Server
SERVER_ADDRESS=:8080
SERVER_ENVIRONMENT=development

# AI Integration (Optional)
EMBEDDING_ENABLED=true
EMBEDDING_API_KEY=your-openai-api-key

# MCP Base URL
MCP_BASE_URL=https://your-domain.com
```

### 3️⃣ Install Dependencies

```bash
go mod download
```

### 4️⃣ Run Database Migrations

```bash
go run . --migrate
```

### 5️⃣ Create Admin User

```bash
# Create an administrator
go run . --create-user admin@example.com --user-password secret123 --user-role administrator

# Generate API token
go run . --create-token admin@example.com --token-name "Admin Token"
```

### 6️⃣ Start the Server

```bash
go run .
```

Visit `http://localhost:8080` 🎉

## 💻 Usage

### CLI Commands

```bash
# Server Operations
quyil                                    # Start server
quyil --migrate                          # Run database migrations
quyil --config custom.yaml               # Use custom config file

# User Management
quyil --create-user email@example.com --user-password pass --user-role editor
quyil --create-token email@example.com --token-name "API Access"
quyil --list-tokens email@example.com
quyil --revoke-token <token-id>

# Content Operations
quyil --reprocess-html                   # Regenerate HTML from Markdown
quyil --regenerate-embeddings            # Regenerate vector embeddings

# Template Management
quyil --set-template theme-name          # Set active template
quyil --get-template                     # Show current template
```

### Docker Deployment

```dockerfile
# Build the image
docker build -t quyil-cms .

# Run with PostgreSQL
docker-compose up -d
```

<details>
<summary><b>docker-compose.yml</b></summary>

```yaml
version: '3.8'

services:
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_DB: quyil
      POSTGRES_USER: quyil
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data

  quyil:
    build: .
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgres://quyil:secret@postgres/quyil?sslmode=disable
    depends_on:
      - postgres

volumes:
  postgres_data:
```

</details>

## 🔌 API

### RESTful Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| **Content** | | |
| `GET` | `/api/content` | List all content |
| `GET` | `/api/content/:id` | Get content by ID |
| `POST` | `/api/content` | Create new content |
| `PUT` | `/api/content/:id` | Update content |
| `DELETE` | `/api/content/:id` | Delete content |
| **Media** | | |
| `POST` | `/api/media/upload` | Upload media file |
| `GET` | `/api/media/:id` | Get media metadata |
| **Search** | | |
| `POST` | `/api/search` | Text search |
| `POST` | `/api/search/vector` | Semantic search |

### MCP Integration

The Model Context Protocol endpoint is available at:

```
GET /.well-known/mcp.json
```

Use this with ChatGPT or Claude for AI-powered content management.

### Authentication

Include your API token in the header:

```bash
curl -H "Authorization: Bearer YOUR_API_TOKEN" \
     https://your-domain.com/api/content
```

## 📁 Project Structure

```
quyil/
├── cmd/                    # Command-line interfaces
├── internal/              
│   ├── auth/              # Authentication & authorization
│   ├── content/           # Content management
│   ├── database/          # Database queries & migrations
│   ├── embedding/         # Vector embeddings
│   ├── feed/              # RSS/Atom feeds
│   ├── mcp/               # Model Context Protocol
│   ├── media/             # Media handling
│   ├── server/            # HTTP server & routes
│   └── template/          # Template rendering
├── templates/             # HTML templates
├── static/                # Static assets
├── migrations/            # Database migrations
└── main.go               # Application entry point
```

## 🤝 Contributing

We love contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📊 Performance

<div align="center">

| Metric | Value |
|--------|-------|
| **Startup Time** | < 100ms |
| **Memory Usage** | ~50MB idle |
| **Request Latency** | < 10ms p99 |
| **Concurrent Requests** | 10,000+ |
| **Database Queries** | Prepared statements with caching |

</div>

## 🔒 Security

- ✅ SQL injection protection via prepared statements
- ✅ XSS protection with template escaping
- ✅ CSRF token validation
- ✅ Rate limiting support
- ✅ TLS/HTTPS with Let's Encrypt
- ✅ Secure password hashing (bcrypt)
- ✅ API token authentication

## 📚 Documentation

- [Installation Guide](docs/installation.md)
- [API Reference](docs/api.md)
- [Template Development](docs/templates.md)
- [MCP Integration](docs/mcp.md)
- [Deployment Guide](docs/deployment.md)

## 🎯 Roadmap

- [ ] GraphQL API
- [ ] Real-time updates via WebSockets
- [ ] Plugin system
- [ ] Multi-tenancy support
- [ ] S3-compatible storage
- [ ] Full-text search with Elasticsearch
- [ ] Admin dashboard UI
- [ ] Webhook support

## 📝 License

This project is licensed under the GNU Affero General Public License v3.0 (AGPLv3) - see the [LICENSE](LICENSE) file for details.

The AGPLv3 license ensures that:
- The source code must be made available when the software is used to provide a service over a network
- Any modifications must also be released under AGPLv3
- The software remains free and open source for the community

## 🙏 Acknowledgments

- [pgvector](https://github.com/pgvector/pgvector) - Vector similarity search
- [goyesql](https://github.com/knadh/goyesql) - SQL query management
- [Gorilla Mux](https://github.com/gorilla/mux) - HTTP routing
- [Tailwind CSS](https://tailwindcss.com) - Styling framework

## 💬 Support

- 📧 Email: support@quyil.cms
- 💬 Discord: [Join our community](https://discord.gg/VPf23YBc36)
- 🐛 Issues: [GitHub Issues](https://github.com/rptony/quyil/issues)
- 📖 Wiki: [GitHub Wiki](https://github.com/rptony/quyil/wiki)

---

<div align="center">

Made with ❤️ by [Ranjith Antony](https://rptony.org)

[⬆ Back to top](#)

</div>