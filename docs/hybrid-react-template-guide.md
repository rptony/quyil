# Hybrid React-API Template Development Guide for Quyil CMS

## Overview

This guide explains how to build modern templates using React for the frontend while leveraging Quyil's API for content management. This hybrid approach provides complete separation of view and data while maintaining SEO capabilities and content management features.

## Architecture Overview

```
┌──────────────────────────────────────────────────────┐
│                   User's Browser                      │
│                https://yourdomain.com                 │
└────────────────┬─────────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────────┐
│                  Nginx (Port 443)                     │
│              SSL/TLS with Let's Encrypt               │
└──────┬──────────────────────────────────┬─────────────┘
       │                                  │
       │ Static Files                     │ API/Feeds
       ▼                                  ▼
┌──────────────────┐            ┌───────────────────────┐
│   React App      │            │   Quyil CMS           │
│  /var/www/react  │            │   localhost:8080      │
│                  │◄───────────│                       │
│  • Components    │    API     │  • Content API        │
│  • Routing       │    Calls   │  • Media Storage      │
│  • Animations    │            │  • RSS/Sitemap        │
│  • UI Logic      │            │  • MCP Endpoints      │
└──────────────────┘            └───────────────────────┘
```

## Project Structure

```
project/
├── quyil/                          # Quyil CMS Backend
│   ├── quyil                       # Binary executable
│   ├── config.yaml                 # Configuration
│   ├── media/                      # Uploaded media files
│   └── templates/                  # Optional SSR templates
│
├── react-frontend/                 # React Application
│   ├── public/
│   │   ├── index.html             # React entry point
│   │   ├── robots.txt             # SEO robots file
│   │   └── manifest.json          # PWA manifest
│   ├── src/
│   │   ├── components/            # React components
│   │   ├── pages/                 # Page components
│   │   ├── hooks/                 # Custom hooks
│   │   ├── services/              # API services
│   │   └── App.jsx                # Main app component
│   ├── package.json
│   └── .env.production            # Production environment
│
└── deployment/
    ├── nginx.conf                  # Nginx configuration
    └── deploy.sh                   # Deployment script
```

## Step 1: Setting Up the React Frontend

### Initialize React Project

```bash
# Create React app with TypeScript (optional)
npx create-react-app react-frontend --template typescript

# Install required dependencies
cd react-frontend
npm install framer-motion           # Animations
npm install axios                   # HTTP client
npm install react-router-dom        # Routing
npm install @tanstack/react-query   # Data fetching
npm install react-helmet-async      # SEO meta tags

# Install Tailwind CSS
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```

### Configure Tailwind CSS

```javascript
// tailwind.config.js
module.exports = {
  content: [
    "./src/**/*.{js,jsx,ts,tsx}",
  ],
  theme: {
    extend: {
      animation: {
        'fade-in': 'fadeIn 0.5s ease-in-out',
        'slide-up': 'slideUp 0.5s ease-out',
      },
      keyframes: {
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        slideUp: {
          '0%': { transform: 'translateY(20px)', opacity: '0' },
          '100%': { transform: 'translateY(0)', opacity: '1' },
        }
      }
    },
  },
  plugins: [],
}
```

### Environment Configuration

```bash
# .env.development
REACT_APP_API_URL=http://localhost:8080/api
REACT_APP_MEDIA_URL=http://localhost:8080/media

# .env.production
REACT_APP_API_URL=https://yourdomain.com/api
REACT_APP_MEDIA_URL=https://yourdomain.com/media
```

## Step 2: Create Quyil API Service Layer

### API Client Setup

```typescript
// src/services/quyilApi.ts
import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

class QuyilAPI {
  private client = axios.create({
    baseURL: API_BASE_URL,
    headers: {
      'Content-Type': 'application/json',
    },
  });

  // Generic request method
  private async request(endpoint: string, args: any) {
    try {
      const response = await this.client.post(`/public/${endpoint}`, {
        arguments: args
      });
      return response.data;
    } catch (error) {
      console.error(`API Error (${endpoint}):`, error);
      throw error;
    }
  }

  // Content Methods
  async getPage(slug: string) {
    return this.request('content', {
      action: 'get_page',
      slug
    });
  }

  async getHomepage() {
    // Get the page marked as homepage in Quyil
    return this.request('content', {
      action: 'get_page',
      slug: 'home'
    });
  }

  async listBlogs(limit = 10, offset = 0) {
    return this.request('content', {
      action: 'list_blogs',
      limit,
      offset,
      published_only: true
    });
  }

  async getBlog(slug: string) {
    return this.request('content', {
      action: 'get_blog',
      slug
    });
  }

  async getByCategory(slug: string, limit = 10) {
    return this.request('content', {
      action: 'browse_category',
      slug,
      limit
    });
  }

  async getByTag(slug: string, limit = 10) {
    return this.request('content', {
      action: 'browse_tag',
      slug,
      limit
    });
  }

  // Search
  async search(query: string, type = 'all', limit = 10) {
    return this.client.post('/search', {
      query,
      type,
      published_only: true,
      limit
    });
  }
}

export default new QuyilAPI();
```

### Custom React Hooks

```typescript
// src/hooks/useQuyil.ts
import { useQuery, useInfiniteQuery } from '@tanstack/react-query';
import quyilApi from '../services/quyilApi';

// Fetch page content
export function useQuyilPage(slug: string) {
  return useQuery({
    queryKey: ['page', slug],
    queryFn: () => quyilApi.getPage(slug),
    staleTime: 5 * 60 * 1000, // 5 minutes
    cacheTime: 10 * 60 * 1000, // 10 minutes
  });
}

// Fetch blog posts with pagination
export function useQuyilBlogs(limit = 10) {
  return useInfiniteQuery({
    queryKey: ['blogs', limit],
    queryFn: ({ pageParam = 0 }) => quyilApi.listBlogs(limit, pageParam),
    getNextPageParam: (lastPage, pages) => {
      const totalFetched = pages.length * limit;
      return lastPage.posts?.length === limit ? totalFetched : undefined;
    },
    staleTime: 2 * 60 * 1000, // 2 minutes
  });
}

// Search content
export function useQuyilSearch(query: string, type = 'all') {
  return useQuery({
    queryKey: ['search', query, type],
    queryFn: () => quyilApi.search(query, type),
    enabled: query.length > 2, // Only search with 3+ characters
    staleTime: 60 * 1000, // 1 minute
  });
}
```

## Step 3: Build React Components

### App Component with Routing

```tsx
// src/App.tsx
import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { HelmetProvider } from 'react-helmet-async';
import { AnimatePresence } from 'framer-motion';

import HomePage from './pages/HomePage';
import BlogPage from './pages/BlogPage';
import BlogPost from './pages/BlogPost';
import PageContent from './pages/PageContent';
import SearchPage from './pages/SearchPage';
import NotFound from './pages/NotFound';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

function App() {
  return (
    <HelmetProvider>
      <QueryClientProvider client={queryClient}>
        <Router>
          <AnimatePresence mode="wait">
            <Routes>
              <Route path="/" element={<HomePage />} />
              <Route path="/blog" element={<BlogPage />} />
              <Route path="/blog/:slug" element={<BlogPost />} />
              <Route path="/search" element={<SearchPage />} />
              <Route path="/:slug" element={<PageContent />} />
              <Route path="*" element={<NotFound />} />
            </Routes>
          </AnimatePresence>
        </Router>
      </QueryClientProvider>
    </HelmetProvider>
  );
}

export default App;
```

### Homepage Component

```tsx
// src/pages/HomePage.tsx
import React from 'react';
import { motion } from 'framer-motion';
import { Helmet } from 'react-helmet-async';
import { useQuyilPage, useQuyilBlogs } from '../hooks/useQuyil';
import LoadingSpinner from '../components/LoadingSpinner';
import ErrorMessage from '../components/ErrorMessage';

export default function HomePage() {
  const { data: pageData, isLoading: pageLoading, error: pageError } = useQuyilPage('home');
  const { data: blogsData, isLoading: blogsLoading } = useQuyilBlogs(3);

  if (pageLoading) return <LoadingSpinner />;
  if (pageError) return <ErrorMessage error={pageError} />;

  const content = pageData?.content;
  const recentPosts = blogsData?.pages[0]?.posts || [];

  return (
    <>
      <Helmet>
        <title>{content?.title || 'Home'} - Your Site</title>
        <meta name="description" content={content?.excerpt || 'Welcome to our site'} />
        <link rel="canonical" href="https://yourdomain.com/" />
        
        {/* Open Graph */}
        <meta property="og:title" content={content?.title} />
        <meta property="og:description" content={content?.excerpt} />
        <meta property="og:type" content="website" />
        <meta property="og:url" content="https://yourdomain.com/" />
        {content?.featured_image && (
          <meta property="og:image" content={`${process.env.REACT_APP_MEDIA_URL}/${content.featured_image.url}`} />
        )}
      </Helmet>

      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        transition={{ duration: 0.5 }}
      >
        {/* Hero Section */}
        <section className="min-h-screen bg-gradient-to-br from-blue-600 to-purple-700 text-white">
          <div className="container mx-auto px-4 py-20">
            <motion.h1
              initial={{ y: -50, opacity: 0 }}
              animate={{ y: 0, opacity: 1 }}
              transition={{ duration: 0.8 }}
              className="text-6xl font-bold mb-6"
            >
              {content?.title}
            </motion.h1>
            
            <motion.div
              initial={{ y: 50, opacity: 0 }}
              animate={{ y: 0, opacity: 1 }}
              transition={{ duration: 0.8, delay: 0.2 }}
              className="text-xl mb-8 prose prose-invert max-w-3xl"
              dangerouslySetInnerHTML={{ __html: content?.html_content || '' }}
            />

            <motion.div
              initial={{ scale: 0 }}
              animate={{ scale: 1 }}
              transition={{ duration: 0.5, delay: 0.4 }}
              className="flex gap-4"
            >
              <button className="bg-white text-blue-600 px-8 py-3 rounded-full font-semibold hover:shadow-lg transition-shadow">
                Get Started
              </button>
              <button className="border-2 border-white px-8 py-3 rounded-full font-semibold hover:bg-white hover:text-blue-600 transition-colors">
                Learn More
              </button>
            </motion.div>
          </div>
        </section>

        {/* Recent Posts Section */}
        {!blogsLoading && recentPosts.length > 0 && (
          <section className="py-20 bg-gray-50">
            <div className="container mx-auto px-4">
              <motion.h2
                initial={{ opacity: 0 }}
                whileInView={{ opacity: 1 }}
                transition={{ duration: 0.6 }}
                className="text-4xl font-bold text-center mb-12"
              >
                Latest Posts
              </motion.h2>

              <div className="grid md:grid-cols-3 gap-8">
                {recentPosts.map((post: any, index: number) => (
                  <motion.article
                    key={post.id}
                    initial={{ opacity: 0, y: 50 }}
                    whileInView={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.5, delay: index * 0.1 }}
                    className="bg-white rounded-lg shadow-lg overflow-hidden hover:shadow-xl transition-shadow"
                  >
                    {post.featured_image && (
                      <img
                        src={`${process.env.REACT_APP_MEDIA_URL}/${post.featured_image.thumbnails?.medium || post.featured_image.url}`}
                        alt={post.title}
                        className="w-full h-48 object-cover"
                      />
                    )}
                    <div className="p-6">
                      <h3 className="text-xl font-semibold mb-2">{post.title}</h3>
                      <p className="text-gray-600 mb-4">{post.excerpt}</p>
                      <a
                        href={`/blog/${post.slug}`}
                        className="text-blue-600 font-semibold hover:underline"
                      >
                        Read More →
                      </a>
                    </div>
                  </motion.article>
                ))}
              </div>
            </div>
          </section>
        )}
      </motion.div>
    </>
  );
}
```

### SEO Component

```tsx
// src/components/SEO.tsx
import React from 'react';
import { Helmet } from 'react-helmet-async';

interface SEOProps {
  title: string;
  description?: string;
  image?: string;
  url?: string;
  type?: 'website' | 'article';
  publishedTime?: string;
  modifiedTime?: string;
  author?: string;
}

export default function SEO({
  title,
  description,
  image,
  url,
  type = 'website',
  publishedTime,
  modifiedTime,
  author
}: SEOProps) {
  const siteUrl = 'https://yourdomain.com';
  const fullUrl = url ? `${siteUrl}${url}` : siteUrl;
  const imageUrl = image ? `${process.env.REACT_APP_MEDIA_URL}/${image}` : null;

  return (
    <Helmet>
      <title>{title}</title>
      <meta name="description" content={description} />
      
      {/* Open Graph */}
      <meta property="og:title" content={title} />
      <meta property="og:description" content={description} />
      <meta property="og:type" content={type} />
      <meta property="og:url" content={fullUrl} />
      {imageUrl && <meta property="og:image" content={imageUrl} />}
      
      {/* Twitter Card */}
      <meta name="twitter:card" content={imageUrl ? 'summary_large_image' : 'summary'} />
      <meta name="twitter:title" content={title} />
      <meta name="twitter:description" content={description} />
      {imageUrl && <meta name="twitter:image" content={imageUrl} />}
      
      {/* Article specific */}
      {type === 'article' && (
        <>
          {publishedTime && <meta property="article:published_time" content={publishedTime} />}
          {modifiedTime && <meta property="article:modified_time" content={modifiedTime} />}
          {author && <meta property="article:author" content={author} />}
        </>
      )}
      
      <link rel="canonical" href={fullUrl} />
    </Helmet>
  );
}
```

## Step 4: Nginx Configuration

```nginx
# /etc/nginx/sites-available/yourdomain.com
server {
    listen 80;
    server_name yourdomain.com www.yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name yourdomain.com www.yourdomain.com;

    # SSL Configuration (Let's Encrypt)
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # Security Headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    # React App (Default)
    root /var/www/react-frontend/build;
    index index.html;

    # Main app - let React Router handle routing
    location / {
        try_files $uri $uri/ /index.html;
        
        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 30d;
            add_header Cache-Control "public, immutable";
        }
    }

    # Quyil API Endpoints
    location /api/ {
        proxy_pass http://127.0.0.1:8080/api/;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # CORS headers for API
        add_header 'Access-Control-Allow-Origin' '$http_origin' always;
        add_header 'Access-Control-Allow-Methods' 'GET, POST, OPTIONS' always;
        add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,X-API-Key' always;
        
        # Handle preflight requests
        if ($request_method = 'OPTIONS') {
            add_header 'Access-Control-Max-Age' 1728000;
            add_header 'Content-Type' 'text/plain; charset=utf-8';
            add_header 'Content-Length' 0;
            return 204;
        }
    }

    # Media Files from Quyil
    location /media/ {
        proxy_pass http://127.0.0.1:8080/media/;
        proxy_set_header Host $host;
        expires 30d;
        add_header Cache-Control "public";
    }

    # Sitemap from Quyil
    location = /sitemap.xml {
        proxy_pass http://127.0.0.1:8080/sitemap.xml;
        proxy_set_header Host $host;
        add_header Content-Type "application/xml";
        expires 1h;
    }

    # RSS/Atom Feeds from Quyil
    location ~ ^/(feed|atom)\.xml$ {
        proxy_pass http://127.0.0.1:8080$request_uri;
        proxy_set_header Host $host;
        add_header Content-Type "application/rss+xml";
        expires 1h;
    }

    # Blog RSS feed
    location = /blog/feed.xml {
        proxy_pass http://127.0.0.1:8080/blog/feed.xml;
        proxy_set_header Host $host;
        add_header Content-Type "application/rss+xml";
        expires 1h;
    }

    # MCP Manifest for ChatGPT
    location /.well-known/mcp.json {
        proxy_pass http://127.0.0.1:8080/.well-known/mcp.json;
        proxy_set_header Host $host;
        add_header Access-Control-Allow-Origin "*";
        add_header Content-Type "application/json";
    }

    # Robots.txt
    location = /robots.txt {
        root /var/www/react-frontend/build;
        try_files $uri =404;
    }

    # Gzip Compression
    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_types text/plain text/css text/xml text/javascript application/json application/javascript application/xml+rss application/rss+xml application/atom+xml image/svg+xml text/javascript application/vnd.ms-fontobject application/x-font-ttf font/opentype;
}
```

## Step 5: Build and Deployment

### Build Script

```json
// package.json
{
  "scripts": {
    "dev": "react-scripts start",
    "build": "react-scripts build",
    "test": "react-scripts test",
    "eject": "react-scripts eject",
    "build:prod": "GENERATE_SOURCEMAP=false npm run build",
    "deploy": "npm run build:prod && npm run sync",
    "sync": "rsync -avz --delete build/ user@server:/var/www/react-frontend/build/"
  }
}
```

### Deployment Script

```bash
#!/bin/bash
# deploy.sh

# Configuration
REACT_DIR="/path/to/react-frontend"
BUILD_DIR="$REACT_DIR/build"
DEPLOY_DIR="/var/www/react-frontend/build"
QUYIL_SERVICE="quyil"

echo "🚀 Starting deployment..."

# Build React app
echo "📦 Building React app..."
cd $REACT_DIR
npm run build:prod

# Check if build was successful
if [ ! -d "$BUILD_DIR" ]; then
    echo "❌ Build failed!"
    exit 1
fi

# Backup current deployment
echo "💾 Backing up current deployment..."
if [ -d "$DEPLOY_DIR" ]; then
    sudo cp -r $DEPLOY_DIR ${DEPLOY_DIR}.backup.$(date +%Y%m%d_%H%M%S)
fi

# Deploy new build
echo "📤 Deploying new build..."
sudo rsync -avz --delete $BUILD_DIR/ $DEPLOY_DIR/
sudo chown -R www-data:www-data $DEPLOY_DIR

# Clear Nginx cache
echo "🔄 Clearing Nginx cache..."
sudo nginx -s reload

# Restart Quyil if needed
read -p "Restart Quyil service? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    sudo systemctl restart $QUYIL_SERVICE
    echo "✅ Quyil restarted"
fi

echo "✅ Deployment complete!"
```

## Step 6: Development Workflow

### Local Development Setup

```bash
# Terminal 1: Start Quyil
cd quyil
./quyil --config config.yaml

# Terminal 2: Start React Dev Server
cd react-frontend
npm start
```

### Development Proxy Configuration

```javascript
// src/setupProxy.js (for Create React App)
const { createProxyMiddleware } = require('http-proxy-middleware');

module.exports = function(app) {
  app.use(
    '/api',
    createProxyMiddleware({
      target: 'http://localhost:8080',
      changeOrigin: true,
    })
  );
  
  app.use(
    '/media',
    createProxyMiddleware({
      target: 'http://localhost:8080',
      changeOrigin: true,
    })
  );
};
```

## SEO Optimization

### Static Rendering for Critical Pages

For better SEO, you can pre-render critical pages:

```bash
# Install react-snap for pre-rendering
npm install --save-dev react-snap

# Update package.json
{
  "scripts": {
    "postbuild": "react-snap"
  },
  "reactSnap": {
    "inlineCss": true,
    "routes": [
      "/",
      "/blog",
      "/about",
      "/contact"
    ]
  }
}
```

### Dynamic Meta Tags

```tsx
// src/utils/generateMetaTags.ts
export function generateMetaTags(content: any) {
  return {
    title: content.seo_title || content.title,
    description: content.seo_description || content.excerpt,
    canonical: content.canonical_url || `https://yourdomain.com/${content.slug}`,
    openGraph: {
      title: content.og_title || content.title,
      description: content.og_description || content.excerpt,
      image: content.featured_image?.url,
      type: content.type === 'blog' ? 'article' : 'website',
    },
    twitter: {
      card: content.featured_image ? 'summary_large_image' : 'summary',
      title: content.twitter_title || content.title,
      description: content.twitter_description || content.excerpt,
      image: content.featured_image?.url,
    }
  };
}
```

## Performance Optimization

### Code Splitting

```tsx
// src/App.tsx - Lazy load pages
import { lazy, Suspense } from 'react';

const HomePage = lazy(() => import('./pages/HomePage'));
const BlogPage = lazy(() => import('./pages/BlogPage'));
const SearchPage = lazy(() => import('./pages/SearchPage'));

function App() {
  return (
    <Suspense fallback={<LoadingSpinner />}>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/blog" element={<BlogPage />} />
        <Route path="/search" element={<SearchPage />} />
      </Routes>
    </Suspense>
  );
}
```

### Image Optimization

```tsx
// src/components/OptimizedImage.tsx
interface OptimizedImageProps {
  src: string;
  alt: string;
  thumbnails?: {
    small?: string;
    medium?: string;
    large?: string;
  };
  className?: string;
}

export default function OptimizedImage({ 
  src, 
  alt, 
  thumbnails, 
  className 
}: OptimizedImageProps) {
  const baseUrl = process.env.REACT_APP_MEDIA_URL;
  
  return (
    <picture>
      {thumbnails?.small && (
        <source 
          media="(max-width: 640px)" 
          srcSet={`${baseUrl}/${thumbnails.small}`} 
        />
      )}
      {thumbnails?.medium && (
        <source 
          media="(max-width: 1024px)" 
          srcSet={`${baseUrl}/${thumbnails.medium}`} 
        />
      )}
      <img 
        src={`${baseUrl}/${thumbnails?.large || src}`} 
        alt={alt}
        className={className}
        loading="lazy"
      />
    </picture>
  );
}
```

## Testing

### API Integration Tests

```typescript
// src/services/__tests__/quyilApi.test.ts
import quyilApi from '../quyilApi';

describe('Quyil API', () => {
  test('fetches homepage content', async () => {
    const data = await quyilApi.getHomepage();
    expect(data).toHaveProperty('content');
    expect(data.content).toHaveProperty('title');
  });

  test('fetches blog posts', async () => {
    const data = await quyilApi.listBlogs(5, 0);
    expect(data).toHaveProperty('posts');
    expect(Array.isArray(data.posts)).toBe(true);
  });

  test('searches content', async () => {
    const data = await quyilApi.search('test');
    expect(data).toHaveProperty('results');
  });
});
```

## Monitoring and Analytics

### Error Tracking

```tsx
// src/utils/errorBoundary.tsx
import React from 'react';
import * as Sentry from '@sentry/react';

class ErrorBoundary extends React.Component {
  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    console.error('Error caught by boundary:', error, errorInfo);
    
    // Send to error tracking service
    if (process.env.NODE_ENV === 'production') {
      Sentry.captureException(error);
    }
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-screen flex items-center justify-center">
          <div className="text-center">
            <h1 className="text-2xl font-bold text-red-600 mb-4">
              Something went wrong
            </h1>
            <button 
              onClick={() => window.location.reload()}
              className="bg-blue-600 text-white px-4 py-2 rounded"
            >
              Reload Page
            </button>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}
```

### Analytics Integration

```tsx
// src/components/Analytics.tsx
import { useEffect } from 'react';
import { useLocation } from 'react-router-dom';

declare global {
  interface Window {
    gtag?: (...args: any[]) => void;
  }
}

export default function Analytics() {
  const location = useLocation();

  useEffect(() => {
    // Send pageview to Google Analytics
    if (window.gtag) {
      window.gtag('config', process.env.REACT_APP_GA_ID, {
        page_path: location.pathname + location.search,
      });
    }
  }, [location]);

  return null;
}
```

## Best Practices

### 1. API Request Caching
- Use React Query for intelligent caching
- Set appropriate stale times for different content types
- Implement optimistic updates for better UX

### 2. Error Handling
- Implement error boundaries for graceful failures
- Provide fallback UI for loading states
- Log errors to monitoring service

### 3. SEO Optimization
- Pre-render critical pages
- Implement proper meta tags
- Ensure fallback content for crawlers

### 4. Performance
- Lazy load components and routes
- Optimize images with thumbnails
- Implement virtual scrolling for long lists

### 5. Security
- Never expose API keys in frontend code
- Implement CORS properly
- Validate and sanitize all user inputs

### 6. Development Workflow
- Use environment variables for configuration
- Implement CI/CD pipeline
- Maintain separate dev/staging/prod environments

## Troubleshooting

### Common Issues and Solutions

| Issue | Solution |
|-------|----------|
| CORS errors in development | Configure proxy in React dev server |
| API calls failing in production | Check Nginx proxy configuration |
| SEO not working | Implement pre-rendering with react-snap |
| Images not loading | Verify media URL environment variable |
| Slow initial load | Implement code splitting and lazy loading |
| Memory leaks | Clean up subscriptions in useEffect |

## Conclusion

This hybrid approach provides:

- **Complete separation** between frontend and backend
- **Modern UX** with React and animations
- **SEO optimization** through pre-rendering and meta tags
- **Content management** through Quyil CMS
- **Scalability** with independent deployment
- **Developer experience** with hot reloading and modern tools

The architecture allows frontend developers to work independently while content managers use Quyil's AI-powered features, creating a powerful and flexible content management system.