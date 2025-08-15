#!/bin/bash

# Quyil Template Upload Script
# Usage: ./upload-template.sh <zip-file> [options]

# Default values
SERVER_URL="${QUYIL_SERVER:-http://localhost:8080}"
API_KEY="${QUYIL_API_KEY:-}"
VERBOSE=0

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m' # No Color

# Function to display usage
usage() {
    cat << EOF
Quyil Template Upload Script

Usage: $0 <zip-file> [options]

Options:
    -s, --server URL     Quyil server URL (default: $SERVER_URL)
    -k, --key API_KEY    API key for authentication
    -v, --verbose        Enable verbose output
    -h, --help           Show this help message

Environment Variables:
    QUYIL_SERVER         Default server URL
    QUYIL_API_KEY        Default API key

Examples:
    $0 template.zip -k your-api-key
    $0 template.zip -s https://quyil.example.com -k your-api-key
    QUYIL_API_KEY=your-key $0 template.zip

EOF
    exit 1
}

# Function to print error messages
error() {
    echo -e "${RED}Error: $1${NC}" >&2
    exit 1
}

# Function to print success messages
success() {
    echo -e "${GREEN}✅ $1${NC}"
}

# Function to print info messages
info() {
    if [ $VERBOSE -eq 1 ]; then
        echo -e "${YELLOW}ℹ️  $1${NC}"
    fi
}

# Parse command line arguments
if [ $# -eq 0 ]; then
    usage
fi

ZIP_FILE=""

while [[ $# -gt 0 ]]; do
    case $1 in
        -s|--server)
            SERVER_URL="$2"
            shift 2
            ;;
        -k|--key)
            API_KEY="$2"
            shift 2
            ;;
        -v|--verbose)
            VERBOSE=1
            shift
            ;;
        -h|--help)
            usage
            ;;
        *)
            if [ -z "$ZIP_FILE" ]; then
                ZIP_FILE="$1"
            else
                error "Unknown option: $1"
            fi
            shift
            ;;
    esac
done

# Validate inputs
if [ -z "$ZIP_FILE" ]; then
    error "No ZIP file specified"
fi

if [ ! -f "$ZIP_FILE" ]; then
    error "File not found: $ZIP_FILE"
fi

if [[ ! "$ZIP_FILE" =~ \.zip$ ]]; then
    error "File must have .zip extension"
fi

if [ -z "$API_KEY" ]; then
    error "API key required. Use -k option or set QUYIL_API_KEY environment variable"
fi

# Get file size for display
FILE_SIZE=$(du -h "$ZIP_FILE" | cut -f1)

# Remove trailing slash from server URL
SERVER_URL="${SERVER_URL%/}"

# Build upload URL
UPLOAD_URL="${SERVER_URL}/api/upload-template"

info "Uploading: $ZIP_FILE ($FILE_SIZE)"
info "Server: $SERVER_URL"

# Perform the upload
if [ $VERBOSE -eq 1 ]; then
    # Verbose curl with progress
    RESPONSE=$(curl -X POST \
        -H "X-API-Key: $API_KEY" \
        -F "template=@$ZIP_FILE" \
        -w "\nHTTP_CODE:%{http_code}" \
        --progress-bar \
        "$UPLOAD_URL" 2>&1)
else
    # Silent curl
    RESPONSE=$(curl -s -X POST \
        -H "X-API-Key: $API_KEY" \
        -F "template=@$ZIP_FILE" \
        -w "\nHTTP_CODE:%{http_code}" \
        "$UPLOAD_URL" 2>&1)
fi

# Extract HTTP status code
HTTP_CODE=$(echo "$RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed '/HTTP_CODE:/d')

# Check HTTP status
if [ "$HTTP_CODE" != "200" ]; then
    case "$HTTP_CODE" in
        401)
            error "Authentication failed. Check your API key."
            ;;
        413)
            error "File too large. Maximum size is 10MB."
            ;;
        429)
            error "Rate limit exceeded. Please try again later."
            ;;
        *)
            error "Upload failed (HTTP $HTTP_CODE): $BODY"
            ;;
    esac
fi

# Parse JSON response (check if jq is available)
if command -v jq &> /dev/null; then
    SUCCESS=$(echo "$BODY" | jq -r '.success // false')
    MESSAGE=$(echo "$BODY" | jq -r '.message // ""')
    FILE_COUNT=$(echo "$BODY" | jq -r '.files | length // 0')
    
    if [ "$SUCCESS" = "true" ]; then
        success "Successfully uploaded $FILE_COUNT files"
        
        if [ $VERBOSE -eq 1 ]; then
            echo -e "\nUploaded files:"
            echo "$BODY" | jq -r '.files[]' | while read -r file; do
                echo "  - $file"
            done
        fi
    else
        error "Upload failed: $MESSAGE"
    fi
else
    # Fallback without jq - just check if response contains success
    if echo "$BODY" | grep -q '"success":true'; then
        success "Template uploaded successfully"
        info "Install 'jq' for detailed response parsing"
    else
        error "Upload failed. Response: $BODY"
    fi
fi