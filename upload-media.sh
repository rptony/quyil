#!/bin/bash

# Quyil Media Upload Script
# Usage: ./upload-media.sh <file> [options]
#
# Options:
#   -k, --api-key KEY      API key (or set QUYIL_API_KEY env var)
#   -u, --url URL         Quyil server URL (or set QUYIL_URL env var)
#   -a, --alt TEXT        Alt text for the image
#   -c, --caption TEXT    Caption for the media
#   -t, --no-thumbnails   Disable thumbnail generation
#   -o, --no-optimize     Disable image optimization
#   -h, --help           Show this help message

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default values
API_KEY="${QUYIL_API_KEY:-}"
UPLOAD_URL="${QUYIL_URL:-http://localhost:8080}/api/media/upload"
ALT_TEXT=""
CAPTION=""
GENERATE_THUMBNAILS="true"
OPTIMIZE_IMAGE="true"

# Function to show usage
show_usage() {
    echo "Quyil Media Upload Script"
    echo ""
    echo "Usage: $0 <file> [options]"
    echo ""
    echo "Options:"
    echo "  -k, --api-key KEY      API key (or set QUYIL_API_KEY env var)"
    echo "  -u, --url URL         Quyil server URL (or set QUYIL_URL env var)"
    echo "  -a, --alt TEXT        Alt text for the image"
    echo "  -c, --caption TEXT    Caption for the media"
    echo "  -t, --no-thumbnails   Disable thumbnail generation"
    echo "  -o, --no-optimize     Disable image optimization"
    echo "  -h, --help           Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 photo.jpg -k your-api-key"
    echo "  $0 video.mp4 -a \"Product demo\" -c \"Shows the new feature\""
    echo "  $0 document.pdf --no-thumbnails --no-optimize"
    echo ""
    echo "Environment variables:"
    echo "  QUYIL_API_KEY - Default API key"
    echo "  QUYIL_URL     - Default server URL (without /api/media/upload)"
}

# Parse command line arguments
if [ $# -eq 0 ]; then
    show_usage
    exit 1
fi

MEDIA_FILE=""

while [[ $# -gt 0 ]]; do
    case $1 in
        -k|--api-key)
            API_KEY="$2"
            shift 2
            ;;
        -u|--url)
            UPLOAD_URL="$2/api/media/upload"
            shift 2
            ;;
        -a|--alt)
            ALT_TEXT="$2"
            shift 2
            ;;
        -c|--caption)
            CAPTION="$2"
            shift 2
            ;;
        -t|--no-thumbnails)
            GENERATE_THUMBNAILS="false"
            shift
            ;;
        -o|--no-optimize)
            OPTIMIZE_IMAGE="false"
            shift
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            if [ -z "$MEDIA_FILE" ]; then
                MEDIA_FILE="$1"
            else
                echo -e "${RED}Error: Unknown option: $1${NC}"
                show_usage
                exit 1
            fi
            shift
            ;;
    esac
done

# Validate inputs
if [ -z "$MEDIA_FILE" ]; then
    echo -e "${RED}Error: No media file specified${NC}"
    show_usage
    exit 1
fi

if [ ! -f "$MEDIA_FILE" ]; then
    echo -e "${RED}Error: File not found: $MEDIA_FILE${NC}"
    exit 1
fi

if [ -z "$API_KEY" ]; then
    echo -e "${RED}Error: API key not provided${NC}"
    echo "Use -k option or set QUYIL_API_KEY environment variable"
    exit 1
fi

# Get file size in bytes
FILE_SIZE=$(stat -f%z "$MEDIA_FILE" 2>/dev/null || stat -c%s "$MEDIA_FILE" 2>/dev/null)
MAX_SIZE=$((10 * 1024 * 1024)) # 10MB

if [ "$FILE_SIZE" -gt "$MAX_SIZE" ]; then
    echo -e "${RED}Error: File size ($FILE_SIZE bytes) exceeds maximum allowed size (10MB)${NC}"
    exit 1
fi

# Detect MIME type
MIME_TYPE=$(file -b --mime-type "$MEDIA_FILE" 2>/dev/null || file -I "$MEDIA_FILE" | cut -d: -f2 | cut -d\; -f1 | tr -d ' ')

# Show upload info
echo -e "${BLUE}Uploading media file...${NC}"
echo "File: $MEDIA_FILE"
echo "Size: $(numfmt --to=iec-i --suffix=B $FILE_SIZE 2>/dev/null || echo "$FILE_SIZE bytes")"
echo "Type: $MIME_TYPE"
echo "URL: $UPLOAD_URL"
echo ""

# Build curl command
CURL_CMD="curl -X POST"
CURL_CMD="$CURL_CMD -H \"X-API-Key: $API_KEY\""
CURL_CMD="$CURL_CMD -F \"media=@$MEDIA_FILE\""

# Add optional fields
if [ -n "$ALT_TEXT" ]; then
    CURL_CMD="$CURL_CMD -F \"alt_text=$ALT_TEXT\""
fi

if [ -n "$CAPTION" ]; then
    CURL_CMD="$CURL_CMD -F \"caption=$CAPTION\""
fi

CURL_CMD="$CURL_CMD -F \"generate_thumbnails=$GENERATE_THUMBNAILS\""
CURL_CMD="$CURL_CMD -F \"optimize_image=$OPTIMIZE_IMAGE\""
CURL_CMD="$CURL_CMD \"$UPLOAD_URL\""

# Execute upload
echo -e "${YELLOW}Uploading...${NC}"
RESPONSE=$(eval $CURL_CMD 2>/dev/null)
CURL_EXIT_CODE=$?

if [ $CURL_EXIT_CODE -ne 0 ]; then
    echo -e "${RED}Error: Upload failed (curl exit code: $CURL_EXIT_CODE)${NC}"
    exit 1
fi

# Check if response is JSON
if echo "$RESPONSE" | jq . >/dev/null 2>&1; then
    SUCCESS=$(echo "$RESPONSE" | jq -r '.success // false')
    
    if [ "$SUCCESS" = "true" ]; then
        echo -e "${GREEN}✓ Upload successful!${NC}"
        echo ""
        echo -e "${BLUE}Full URL:${NC} $(echo "$RESPONSE" | jq -r '.media.full_url')"
        echo ""
        echo "Media details:"
        echo "$RESPONSE" | jq -r '
            "ID: \(.media.id)",
            "URL: \(.media.url)",
            "Type: \(.media.media_type)",
            "Size: \(.media.file_size) bytes",
            if .media.width then "Dimensions: \(.media.width)x\(.media.height)" else empty end,
            if .media.thumbnails then "Thumbnails: \(.media.thumbnails | keys | join(", "))" else empty end
        '
        echo ""
        echo -e "${YELLOW}To use with ChatGPT:${NC}"
        echo "Tell ChatGPT to set this as featured image using media ID: $(echo "$RESPONSE" | jq -r '.media.id')"
        echo "Or provide the full URL: $(echo "$RESPONSE" | jq -r '.media.full_url')"
    else
        echo -e "${RED}Error: Upload failed${NC}"
        echo "$RESPONSE" | jq -r '.error // .message // "Unknown error"'
        exit 1
    fi
else
    echo -e "${RED}Error: Invalid response from server${NC}"
    echo "$RESPONSE"
    exit 1
fi