# React Integration Guide for Quyil CMS

## Overview

This guide explains how to integrate modern React applications (with Tailwind CSS and Framer Motion) with Quyil CMS, allowing you to build dynamic, animated landing pages while leveraging Quyil's content management capabilities.

## Integration Approaches

### 🎯 **Approach 1: Static Template Integration (Recommended)**

Build your React app as static assets and integrate into Quyil templates.

#### Step 1: Build React Landing Page

```bash
# Create your React app with required dependencies
npx create-react-app landing-page
cd landing-page

# Install Tailwind CSS and Framer Motion
npm install -D tailwindcss postcss autoprefixer
npm install framer-motion
npx tailwindcss init -p

# Build your React app
npm run build
# This creates build/static/ directory with JS/CSS
```

#### Step 2: Template Integration

Create a Quyil template that includes your built React assets:

```html
<!-- templates/landing-page.html -->
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Content.Title}} - {{.Site.Title}}</title>
    
    <!-- SEO Meta Tags -->
    <meta name="description" content="{{.Meta.Description}}">
    <link rel="canonical" href="{{.Meta.CanonicalURL}}">
    
    <!-- Your built CSS from React/Tailwind -->
    <link rel="stylesheet" href="/static/css/landing.css">
    
    <!-- Analytics from Quyil -->
    {{if .Site.Analytics}}
        {{if .Site.Analytics.Enabled}}
            {{if .Site.Analytics.GoogleAnalyticsID}}
            <script async src="https://www.googletagmanager.com/gtag/js?id={{.Site.Analytics.GoogleAnalyticsID}}"></script>
            <script>
              window.dataLayer = window.dataLayer || [];
              function gtag(){dataLayer.push(arguments);}
              gtag('js', new Date());
              gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
            </script>
            {{end}}
        {{end}}
    {{end}}
</head>
<body class="bg-gray-50">
    <!-- React mount point with fallback content -->
    <div id="landing-root">
        <!-- Fallback content for SEO/non-JS users -->
        <div class="min-h-screen flex items-center justify-center">
            <div class="text-center">
                <h1 class="text-4xl font-bold mb-4">{{.Content.Title}}</h1>
                <div class="prose">{{.Content.HTMLContent}}</div>
            </div>
        </div>
    </div>
    
    <!-- Pass Quyil data to React -->
    <script>
        window.__QUYIL_DATA__ = {
            content: {{.Content | toJSON}},
            site: {{.Site | toJSON}},
            meta: {{.Meta | toJSON}},
            navigation: {{.Navigation | toJSON}}
        };
    </script>
    
    <!-- Your React bundle -->
    <script src="/static/js/landing.bundle.js"></script>
</body>
</html>
```

#### Step 3: React Component Implementation

Create a React component that uses Quyil data:

```javascript
// src/LandingPage.jsx
import { motion } from 'framer-motion';
import { useEffect, useState } from 'react';

function LandingPage() {
    const [quyilData, setQuyilData] = useState(window.__QUYIL_DATA__ || {});
    const [dynamicContent, setDynamicContent] = useState([]);
    
    useEffect(() => {
        // Optionally fetch additional content from Quyil API
        fetch('/api/public/content', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                arguments: { 
                    action: 'list_blogs', 
                    limit: 3,
                    published_only: true 
                }
            })
        })
        .then(res => res.json())
        .then(data => setDynamicContent(data.posts || []));
    }, []);
    
    return (
        <div className="min-h-screen bg-gradient-to-br from-indigo-900 via-purple-900 to-pink-900">
            {/* Hero Section */}
            <motion.section
                initial={{ opacity: 0, y: 50 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 1 }}
                className="py-20 text-center text-white"
            >
                <motion.h1 
                    className="text-6xl font-bold mb-6 bg-gradient-to-r from-cyan-400 to-pink-400 bg-clip-text text-transparent"
                >
                    {quyilData.content?.title || 'Welcome'}
                </motion.h1>
                
                <motion.div
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    transition={{ delay: 0.5, duration: 0.8 }}
                    className="text-xl mb-8 max-w-2xl mx-auto prose prose-invert"
                    dangerouslySetInnerHTML={{ 
                        __html: quyilData.content?.html_content || '' 
                    }}
                />
                
                <motion.button
                    whileHover={{ scale: 1.05 }}
                    whileTap={{ scale: 0.95 }}
                    className="bg-gradient-to-r from-pink-500 to-yellow-500 text-white px-8 py-3 rounded-full font-semibold text-lg shadow-lg"
                >
                    Get Started
                </motion.button>
            </motion.section>
            
            {/* Features Grid */}
            <section className="py-16">
                <motion.h2
                    initial={{ opacity: 0 }}
                    whileInView={{ opacity: 1 }}
                    transition={{ duration: 0.6 }}
                    className="text-4xl font-bold text-center text-white mb-12"
                >
                    Latest Features
                </motion.h2>
                
                <div className="grid md:grid-cols-3 gap-8 max-w-6xl mx-auto px-4">
                    {dynamicContent.map((feature, index) => (
                        <motion.div
                            key={feature.id}
                            initial={{ opacity: 0, y: 50 }}
                            whileInView={{ opacity: 1, y: 0 }}
                            transition={{ delay: index * 0.2, duration: 0.6 }}
                            whileHover={{ y: -5 }}
                            className="bg-white/10 backdrop-blur-lg rounded-lg p-6 text-white cursor-pointer"
                        >
                            <h3 className="text-2xl font-bold mb-4">{feature.title}</h3>
                            <p className="mb-4">{feature.excerpt}</p>
                            <span className="text-cyan-400 font-semibold">Learn more →</span>
                        </motion.div>
                    ))}
                </div>
            </section>
        </div>
    );
}

export default LandingPage;
```

### 🔄 **Approach 2: Hybrid API-First Integration**

Use React as a standalone SPA that consumes Quyil's API for all content.

#### Directory Structure
```
quyil/
├── static/
│   ├── landing/           # Your built React app
│   │   ├── index.html
│   │   ├── static/
│   │   │   ├── css/
│   │   │   └── js/
│   └── other-static-files/
└── templates/
    └── redirect.html      # Optional redirect template
```

#### React App with Full API Integration

```javascript
// src/App.jsx
import { motion } from 'framer-motion';
import { useEffect, useState } from 'react';

function App() {
    const [content, setContent] = useState({});
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);
    
    const fetchContent = async (slug) => {
        try {
            const response = await fetch('/api/public/content', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    arguments: { 
                        action: 'get_page', 
                        slug: slug || 'landing-page' 
                    }
                })
            });
            
            const data = await response.json();
            setContent(data);
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    };
    
    useEffect(() => {
        fetchContent();
    }, []);
    
    if (loading) {
        return (
            <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-900 to-purple-900">
                <motion.div
                    animate={{ rotate: 360 }}
                    transition={{ duration: 2, repeat: Infinity, ease: "linear" }}
                    className="w-12 h-12 border-4 border-white border-t-transparent rounded-full"
                />
            </div>
        );
    }
    
    if (error) {
        return (
            <div className="min-h-screen flex items-center justify-center bg-red-900">
                <div className="text-white text-center">
                    <h1 className="text-2xl font-bold mb-4">Error Loading Content</h1>
                    <p>{error}</p>
                </div>
            </div>
        );
    }
    
    return (
        <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ duration: 0.8 }}
            className="min-h-screen bg-gradient-to-br from-indigo-900 via-purple-900 to-pink-900 text-white"
        >
            {/* Dynamic content from Quyil */}
            <HeroSection content={content} />
            <FeaturesList />
            <ContactSection />
        </motion.div>
    );
}

function HeroSection({ content }) {
    return (
        <motion.section
            initial={{ y: -100, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            transition={{ duration: 0.8 }}
            className="py-20 text-center"
        >
            <h1 className="text-6xl font-extrabold mb-6 bg-gradient-to-r from-pink-500 to-yellow-500 bg-clip-text text-transparent">
                {content.title || 'Welcome to Our Platform'}
            </h1>
            
            <motion.div
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={{ delay: 0.5 }}
                className="text-xl mb-8 max-w-3xl mx-auto px-4"
                dangerouslySetInnerHTML={{ __html: content.html_content }}
            />
            
            <motion.div
                initial={{ scale: 0 }}
                animate={{ scale: 1 }}
                transition={{ delay: 1, type: "spring", stiffness: 200 }}
                className="flex gap-4 justify-center"
            >
                <motion.button
                    whileHover={{ scale: 1.05, boxShadow: "0 10px 30px rgba(0,0,0,0.3)" }}
                    whileTap={{ scale: 0.95 }}
                    className="bg-gradient-to-r from-pink-500 to-violet-500 px-8 py-3 rounded-full font-semibold text-lg"
                >
                    Get Started
                </motion.button>
                
                <motion.button
                    whileHover={{ scale: 1.05 }}
                    whileTap={{ scale: 0.95 }}
                    className="border-2 border-white px-8 py-3 rounded-full font-semibold text-lg hover:bg-white hover:text-gray-900 transition-colors"
                >
                    Learn More
                </motion.button>
            </motion.div>
        </motion.section>
    );
}
```

### 📁 **Approach 3: Template-First with React Islands**

Use Quyil templates as the main structure with React components for interactive sections.

#### Template Structure
```html
<!-- templates/modern-landing.html -->
<!DOCTYPE html>
<html>
<head>
    <!-- Standard Quyil head content -->
    <title>{{.Content.Title}} - {{.Site.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
    
    <!-- Tailwind CSS -->
    <script src="https://cdn.tailwindcss.com"></script>
    
    <!-- React and Framer Motion from CDN -->
    <script crossorigin src="https://unpkg.com/react@18/umd/react.production.min.js"></script>
    <script crossorigin src="https://unpkg.com/react-dom@18/umd/react-dom.production.min.js"></script>
    <script src="https://unpkg.com/framer-motion@10/dist/framer-motion.js"></script>
</head>
<body>
    <!-- Static content from Quyil -->
    <header class="bg-gradient-to-r from-purple-600 to-blue-600 text-white py-16">
        <div class="container mx-auto text-center">
            <h1 class="text-5xl font-bold mb-4">{{.Content.Title}}</h1>
            <div class="text-xl">{{.Content.Excerpt}}</div>
        </div>
    </header>
    
    <!-- React Interactive Section -->
    <div id="interactive-features" data-content='{{.BlogPosts | toJSON}}'></div>
    
    <!-- Static footer -->
    <footer class="bg-gray-900 text-white py-8">
        <div class="container mx-auto text-center">
            <p>&copy; 2024 {{.Site.Title}}. All rights reserved.</p>
        </div>
    </footer>
    
    <script>
        // React component for interactive features
        const { motion } = window.FramerMotion;
        const { useState, useEffect } = React;
        
        function InteractiveFeatures() {
            const contentData = JSON.parse(
                document.getElementById('interactive-features').dataset.content || '[]'
            );
            
            return React.createElement(motion.div, {
                initial: { opacity: 0 },
                animate: { opacity: 1 },
                className: "py-16 bg-gray-50"
            }, 
                React.createElement("div", { className: "container mx-auto" },
                    React.createElement("h2", { 
                        className: "text-4xl font-bold text-center mb-12" 
                    }, "Latest Features"),
                    
                    React.createElement("div", { 
                        className: "grid md:grid-cols-3 gap-8" 
                    },
                        contentData.map((item, index) => 
                            React.createElement(motion.div, {
                                key: item.id,
                                initial: { y: 50, opacity: 0 },
                                animate: { y: 0, opacity: 1 },
                                transition: { delay: index * 0.2 },
                                whileHover: { scale: 1.05 },
                                className: "bg-white rounded-lg shadow-lg p-6"
                            },
                                React.createElement("h3", { 
                                    className: "text-xl font-semibold mb-3" 
                                }, item.title),
                                React.createElement("p", { 
                                    className: "text-gray-600" 
                                }, item.excerpt)
                            )
                        )
                    )
                )
            );
        }
        
        // Mount the React component
        ReactDOM.render(
            React.createElement(InteractiveFeatures),
            document.getElementById('interactive-features')
        );
    </script>
</body>
</html>
```

## Setup and Configuration

### 1. Content Structure in Quyil

Create the necessary content in Quyil for your landing page:

```bash
# Create landing page content
curl -X POST http://localhost:8080/api/mcp/tools/content \
  -H "X-API-Key: YOUR_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "arguments": {
      "action": "create",
      "title": "Revolutionary CMS Platform",
      "content": "# Transform Your Content Management\n\nExperience the future of content management with AI-powered features, lightning-fast performance, and developer-friendly architecture.\n\n## Key Benefits\n- AI-native design\n- Single binary deployment\n- Headless architecture\n- Vector search capabilities",
      "type": "page",
      "published": true,
      "is_homepage": true,
      "template_name": "landing-page"
    }
  }'

# Create feature blog posts
curl -X POST http://localhost:8080/api/mcp/tools/content \
  -H "X-API-Key: YOUR_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "arguments": {
      "action": "create",
      "title": "AI-Powered Content Management",
      "content": "Let ChatGPT and Claude manage your content directly through MCP integration.",
      "type": "blog",
      "published": true
    }
  }'
```

### 2. Build Process Integration

Create a build script that integrates React with Quyil:

```json
{
  "name": "quyil-landing",
  "version": "1.0.0",
  "scripts": {
    "dev": "react-scripts start",
    "build": "react-scripts build",
    "deploy": "npm run build && npm run copy-assets",
    "copy-assets": "cp -r build/static/* ../quyil/static/ && cp build/index.html ../quyil/templates/landing-page.html"
  },
  "dependencies": {
    "react": "^18.0.0",
    "react-dom": "^18.0.0",
    "framer-motion": "^10.0.0"
  },
  "devDependencies": {
    "react-scripts": "5.0.1",
    "tailwindcss": "^3.0.0",
    "autoprefixer": "^10.0.0",
    "postcss": "^8.0.0"
  }
}
```

### 3. Tailwind Configuration

```javascript
// tailwind.config.js
module.exports = {
  content: [
    "./src/**/*.{js,jsx,ts,tsx}",
    "../quyil/templates/**/*.html"
  ],
  theme: {
    extend: {
      animation: {
        'fade-in': 'fadeIn 0.5s ease-in-out',
        'slide-up': 'slideUp 0.5s ease-out',
      }
    },
  },
  plugins: [],
}
```

### 4. Template Mapping Configuration

Configure Quyil to use your React template:

```bash
# Set template mappings via MCP
curl -X POST http://localhost:8080/api/mcp/tools/template \
  -H "X-API-Key: YOUR_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "arguments": {
      "action": "set_mappings",
      "mappings": {
        "home": "landing-page.html",
        "page": "page.html",
        "blog": "blog.html"
      }
    }
  }'
```

## Best Practices

### 1. SEO Optimization

Ensure your React components work with Quyil's SEO features:

```html
<!-- Always provide fallback content for SEO -->
<div id="react-root">
    <noscript>
        <div class="fallback-content">
            <h1>{{.Content.Title}}</h1>
            <div>{{.Content.HTMLContent}}</div>
        </div>
    </noscript>
</div>

<!-- Pass structured data from Quyil -->
<script>
    window.__SEO_DATA__ = {
        title: {{.Meta.Title | toJSON}},
        description: {{.Meta.Description | toJSON}},
        canonical: {{.Meta.CanonicalURL | toJSON}},
        structuredData: {{.StructuredData | toJSON}}
    };
</script>
```

### 2. Performance Optimization

```javascript
// Code splitting for better performance
import { lazy, Suspense } from 'react';

const HeroSection = lazy(() => import('./components/HeroSection'));
const FeatureGrid = lazy(() => import('./components/FeatureGrid'));

function App() {
    return (
        <Suspense fallback={<div>Loading...</div>}>
            <HeroSection />
            <FeatureGrid />
        </Suspense>
    );
}
```

### 3. Content Caching

```javascript
// Cache Quyil API responses
const contentCache = new Map();

async function fetchWithCache(endpoint, body) {
    const key = JSON.stringify({ endpoint, body });
    
    if (contentCache.has(key)) {
        return contentCache.get(key);
    }
    
    const response = await fetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
    });
    
    const data = await response.json();
    contentCache.set(key, data);
    
    return data;
}
```

### 4. Error Boundaries

```javascript
import React from 'react';

class ErrorBoundary extends React.Component {
    constructor(props) {
        super(props);
        this.state = { hasError: false };
    }
    
    static getDerivedStateFromError(error) {
        return { hasError: true };
    }
    
    componentDidCatch(error, errorInfo) {
        console.error('React component error:', error, errorInfo);
    }
    
    render() {
        if (this.state.hasError) {
            return (
                <div className="min-h-screen flex items-center justify-center bg-red-50">
                    <div className="text-center">
                        <h1 className="text-2xl font-bold text-red-600 mb-4">
                            Something went wrong
                        </h1>
                        <button 
                            onClick={() => window.location.reload()}
                            className="bg-red-600 text-white px-4 py-2 rounded"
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

## Deployment Checklist

### Pre-Deployment

- [ ] Build React app: `npm run build`
- [ ] Copy assets to Quyil static directory
- [ ] Update template mappings in Quyil
- [ ] Test template rendering
- [ ] Verify API endpoints work
- [ ] Check analytics integration
- [ ] Validate SEO meta tags

### Production Considerations

- [ ] Enable production optimizations in React
- [ ] Configure CDN for static assets
- [ ] Set up proper caching headers
- [ ] Monitor JavaScript errors
- [ ] Test fallback content for no-JS users
- [ ] Verify mobile responsiveness

## Troubleshooting

### Common Issues

1. **Assets not loading**: Check file paths in template and static directory structure
2. **API calls failing**: Verify CORS settings and API endpoints
3. **Template not rendering**: Check template mappings and file names
4. **Analytics not working**: Ensure analytics scripts are in template, not React components
5. **SEO issues**: Verify server-side rendered fallback content exists

### Debugging Tips

```javascript
// Debug Quyil data in React
useEffect(() => {
    console.log('Quyil Data:', window.__QUYIL_DATA__);
    console.log('Current route:', window.location.pathname);
}, []);

// Test API connectivity
fetch('/api/public/content', {
    method: 'POST',
    body: JSON.stringify({
        arguments: { action: 'list_blogs', limit: 1 }
    })
}).then(res => res.json()).then(console.log);
```

## Conclusion

Integrating React with Quyil CMS provides the best of both worlds:

- **Content Management**: Use Quyil's AI-powered CMS capabilities
- **Modern UI**: Build with React, Tailwind, and Framer Motion
- **SEO Benefits**: Server-side rendered content and meta tags
- **Performance**: Static asset optimization and caching
- **Analytics**: Built-in tracking and monitoring
- **Flexibility**: Choose the integration approach that fits your needs

This architecture allows content teams to manage landing page content through AI agents while developers focus on creating engaging, animated user experiences.