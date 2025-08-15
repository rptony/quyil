# Analytics Integration Guide for Template Designers

## Overview

Quyil CMS provides built-in support for popular web analytics platforms. Template designers can access analytics configuration through the `.Site.Analytics` object in templates.

## Available Analytics Data

The `.Site.Analytics` object contains the following fields when analytics is configured:

```go
.Site.Analytics.Enabled            // bool - Whether analytics is enabled
.Site.Analytics.GoogleAnalyticsID  // string - Google Analytics 4 measurement ID (e.g., "G-XXXXXXXXXX")
.Site.Analytics.GoogleTagManagerID // string - Google Tag Manager container ID (e.g., "GTM-XXXXXX")
.Site.Analytics.PlausibleDomain    // string - Domain configured in Plausible
.Site.Analytics.PlausibleSrc       // string - Custom Plausible script URL (optional)
.Site.Analytics.FathomSiteID       // string - Fathom Analytics site ID
.Site.Analytics.FathomSrc          // string - Custom Fathom script URL (optional)
.Site.Analytics.CustomHeadScript   // string - Custom analytics script for <head>
.Site.Analytics.CustomBodyScript   // string - Custom analytics script for <body>
```

## Implementation Examples

### Basic Implementation

Add this to your base template's `<head>` section:

```html
<!-- Analytics Scripts -->
{{if .Site.Analytics}}
    {{if .Site.Analytics.Enabled}}
        
        <!-- Google Tag Manager (place in <head>) -->
        {{if .Site.Analytics.GoogleTagManagerID}}
        <script>(function(w,d,s,l,i){w[l]=w[l]||[];w[l].push({'gtm.start':
        new Date().getTime(),event:'gtm.js'});var f=d.getElementsByTagName(s)[0],
        j=d.createElement(s),dl=l!='dataLayer'?'&l='+l:'';j.async=true;j.src=
        'https://www.googletagmanager.com/gtm.js?id='+i+dl;f.parentNode.insertBefore(j,f);
        })(window,document,'script','dataLayer','{{.Site.Analytics.GoogleTagManagerID}}');</script>
        {{end}}
        
        <!-- Google Analytics 4 (only if GTM not configured) -->
        {{if and .Site.Analytics.GoogleAnalyticsID (not .Site.Analytics.GoogleTagManagerID)}}
        <script async src="https://www.googletagmanager.com/gtag/js?id={{.Site.Analytics.GoogleAnalyticsID}}"></script>
        <script>
          window.dataLayer = window.dataLayer || [];
          function gtag(){dataLayer.push(arguments);}
          gtag('js', new Date());
          gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
        </script>
        {{end}}
        
        <!-- Plausible Analytics -->
        {{if .Site.Analytics.PlausibleDomain}}
        <script defer data-domain="{{.Site.Analytics.PlausibleDomain}}" 
                src="{{if .Site.Analytics.PlausibleSrc}}{{.Site.Analytics.PlausibleSrc}}{{else}}https://plausible.io/js/script.js{{end}}">
        </script>
        {{end}}
        
        <!-- Fathom Analytics -->
        {{if .Site.Analytics.FathomSiteID}}
        <script src="{{if .Site.Analytics.FathomSrc}}{{.Site.Analytics.FathomSrc}}{{else}}https://cdn.usefathom.com/script.js{{end}}" 
                data-site="{{.Site.Analytics.FathomSiteID}}" defer></script>
        {{end}}
        
        <!-- Custom Head Script -->
        {{if .Site.Analytics.CustomHeadScript}}
        {{.Site.Analytics.CustomHeadScript | safeHTML}}
        {{end}}
    {{end}}
{{end}}
```

Add this right after `<body>` tag for GTM noscript fallback and custom body scripts:

```html
{{if .Site.Analytics}}
    {{if .Site.Analytics.Enabled}}
        
        <!-- Google Tag Manager (noscript) -->
        {{if .Site.Analytics.GoogleTagManagerID}}
        <noscript><iframe src="https://www.googletagmanager.com/ns.html?id={{.Site.Analytics.GoogleTagManagerID}}"
        height="0" width="0" style="display:none;visibility:hidden"></iframe></noscript>
        {{end}}
        
        <!-- Custom Body Script -->
        {{if .Site.Analytics.CustomBodyScript}}
        {{.Site.Analytics.CustomBodyScript | safeHTML}}
        {{end}}
    {{end}}
{{end}}
```

## Important Notes

### Script Priority

1. **Google Tag Manager takes precedence**: If GTM is configured, GA4 scripts won't be injected (to avoid double tracking)
2. **Multiple analytics providers**: You can use multiple providers simultaneously (e.g., GA4 + Plausible)
3. **Custom scripts**: Use for any analytics provider not directly supported

### Template Functions

- Use `safeHTML` for custom scripts to prevent HTML escaping
- Always check `.Site.Analytics.Enabled` before rendering any analytics code
- Use conditional checks for each provider to allow flexible configuration

### Privacy Considerations & Cookie Consent

Since analytics scripts set cookies, you may need to implement cookie consent for GDPR/CCPA compliance. Quyil doesn't provide cookie consent management, but you can integrate third-party solutions.

#### Using Cookiebot with Analytics

```html
{{if .Site.Analytics.Enabled}}
<!-- Cookiebot consent banner (add your Cookiebot ID) -->
<script id="Cookiebot" src="https://consent.cookiebot.com/uc.js" 
        data-cbid="YOUR-COOKIEBOT-ID" 
        data-blockingmode="auto" 
        type="text/javascript"></script>

<!-- Google Analytics with Cookiebot consent -->
{{if .Site.Analytics.GoogleAnalyticsID}}
<script type="text/plain" data-cookieconsent="statistics">
  // This script only runs after user consents to statistics cookies
  window.dataLayer = window.dataLayer || [];
  function gtag(){dataLayer.push(arguments);}
  gtag('js', new Date());
  gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
</script>
{{end}}
{{end}}
```

#### Using OneTrust with Analytics

```html
{{if .Site.Analytics.Enabled}}
<!-- OneTrust consent banner -->
<script src="https://cdn.cookielaw.org/scripttemplates/otSDKStub.js" 
        type="text/javascript" charset="UTF-8" 
        data-domain-script="YOUR-ONETRUST-ID"></script>
<script type="text/javascript">
function OptanonWrapper() { }
</script>

<!-- Google Analytics with OneTrust consent -->
{{if .Site.Analytics.GoogleAnalyticsID}}
<script type="text/plain" class="optanon-category-C0002">
  // This script only runs after user consents to performance cookies (C0002)
  window.dataLayer = window.dataLayer || [];
  function gtag(){dataLayer.push(arguments);}
  gtag('js', new Date());
  gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
</script>
{{end}}
{{end}}
```

#### Manual JavaScript Approach

```html
{{if .Site.Analytics.Enabled}}
<script>
// Check for consent (stored in localStorage by your consent banner)
function loadAnalyticsIfConsented() {
  const consent = localStorage.getItem('cookie-consent');
  if (consent === 'accepted') {
    {{if .Site.Analytics.GoogleAnalyticsID}}
    // Dynamically load Google Analytics
    const script = document.createElement('script');
    script.src = 'https://www.googletagmanager.com/gtag/js?id={{.Site.Analytics.GoogleAnalyticsID}}';
    script.async = true;
    document.head.appendChild(script);
    
    script.onload = function() {
      window.dataLayer = window.dataLayer || [];
      function gtag(){dataLayer.push(arguments);}
      gtag('js', new Date());
      gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
    };
    {{end}}
  }
}

// Check on page load
loadAnalyticsIfConsented();

// Listen for consent changes
window.addEventListener('consent-updated', loadAnalyticsIfConsented);
</script>
{{end}}
```

**Note**: Cookie consent implementation varies by provider. Common approaches:
- **Cookiebot/OneTrust**: Use `type="text/plain"` with data attributes
- **Custom solutions**: Check consent state before loading scripts
- **GTM-based**: Manage consent through Google Tag Manager

The key is that analytics scripts should only load **after** user consent is obtained.

## Configuration Management

Site administrators can configure analytics through:

1. **MCP Tools**: AI agents (ChatGPT/Claude) can configure analytics
2. **REST API**: Programmatic configuration via API endpoints
3. **Database**: Direct configuration in `site_settings` table

## Testing Analytics

1. **Check if data is available**: Add temporary debug output to verify analytics data:
   ```html
   <!-- Debug: Remove in production -->
   {{if .Site.Analytics}}
   <!-- Analytics Config: 
        Enabled: {{.Site.Analytics.Enabled}}
        GA4: {{.Site.Analytics.GoogleAnalyticsID}}
        GTM: {{.Site.Analytics.GoogleTagManagerID}}
   -->
   {{end}}
   ```

2. **Use browser developer tools**: Verify scripts are loading correctly
3. **Check analytics dashboards**: Confirm data is being received

## Common Patterns

### Minimal Implementation
For templates that just need basic Google Analytics:

```html
{{if and .Site.Analytics .Site.Analytics.GoogleAnalyticsID}}
<script async src="https://www.googletagmanager.com/gtag/js?id={{.Site.Analytics.GoogleAnalyticsID}}"></script>
<script>
  window.dataLayer = window.dataLayer || [];
  function gtag(){dataLayer.push(arguments);}
  gtag('js', new Date());
  gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
</script>
{{end}}
```

### Privacy-Focused Implementation
For privacy-conscious sites using Plausible or Fathom:

```html
{{if .Site.Analytics}}
    {{if .Site.Analytics.PlausibleDomain}}
    <script defer data-domain="{{.Site.Analytics.PlausibleDomain}}" src="https://plausible.io/js/script.js"></script>
    {{else if .Site.Analytics.FathomSiteID}}
    <script src="https://cdn.usefathom.com/script.js" data-site="{{.Site.Analytics.FathomSiteID}}" defer></script>
    {{end}}
{{end}}
```

## Troubleshooting

1. **Analytics not showing**: Check if `.Site.Analytics.Enabled` is true
2. **Scripts not loading**: Verify the IDs are correctly formatted
3. **Double tracking**: Ensure you're not loading both GTM and GA4 scripts
4. **Custom scripts not rendering**: Use `safeHTML` template function

## Best Practices

1. Always include analytics scripts in the base/layout template
2. Load analytics scripts asynchronously (`async` or `defer`)
3. Place GTM scripts as early as possible in `<head>`
4. Include noscript fallbacks for GTM
5. Consider page performance - don't load unused analytics providers
6. Document which analytics providers your template supports