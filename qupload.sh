#!/bin/bash

# Quyil Quick Upload - Simple media upload tool
# Usage: ./qupload.sh <file>
#
# Set your API key and server URL here:
API_KEY="your-api-key-here"
SERVER_URL="http://localhost:8080"

# --- Configuration ends here ---

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if file argument provided
if [ $# -eq 0 ]; then
    echo "Usage: $0 <file>"
    echo "Example: $0 photo.jpg"
    exit 1
fi

FILE="$1"

# Check if file exists
if [ ! -f "$FILE" ]; then
    echo -e "${RED}Error: File not found: $FILE${NC}"
    exit 1
fi

# Check if API key is configured
if [ "$API_KEY" = "your-api-key-here" ]; then
    echo -e "${RED}Error: Please edit this script and set your API_KEY${NC}"
    echo "Edit line 7 of this script to set your API key"
    exit 1
fi

# Get file size
FILE_SIZE=$(stat -f%z "$FILE" 2>/dev/null || stat -c%s "$FILE" 2>/dev/null)
MAX_SIZE=$((10 * 1024 * 1024)) # 10MB

if [ "$FILE_SIZE" -gt "$MAX_SIZE" ]; then
    SIZE_MB=$((FILE_SIZE / 1024 / 1024))
    echo -e "${RED}Error: File too large (${SIZE_MB}MB). Maximum is 10MB${NC}"
    exit 1
fi

# Upload the file
echo -e "${YELLOW}Uploading $(basename "$FILE")...${NC}"

RESPONSE=$(curl -s -X POST \
    -H "X-API-Key: $API_KEY" \
    -F "media=@$FILE" \
    -F "generate_thumbnails=true" \
    -F "optimize_image=true" \
    "$SERVER_URL/api/media/upload")

# Check if curl succeeded
if [ $? -ne 0 ]; then
    echo -e "${RED}Upload failed!${NC}"
    exit 1
fi

# Check if response is valid JSON
if ! echo "$RESPONSE" | jq . >/dev/null 2>&1; then
    echo -e "${RED}Error: Invalid response from server${NC}"
    echo "$RESPONSE"
    exit 1
fi

# Check if upload was successful
SUCCESS=$(echo "$RESPONSE" | jq -r '.success // false')

if [ "$SUCCESS" = "true" ]; then
    # Extract key information
    FULL_URL=$(echo "$RESPONSE" | jq -r '.media.full_url')
    MEDIA_ID=$(echo "$RESPONSE" | jq -r '.media.id')
    
    echo -e "${GREEN}✓ Upload successful!${NC}"
    echo ""
    echo -e "${BLUE}Full URL:${NC} $FULL_URL"
    echo -e "${BLUE}Media ID:${NC} $MEDIA_ID"
    echo ""
    echo -e "${YELLOW}Quick copy:${NC}"
    echo "$FULL_URL"
else
    echo -e "${RED}Upload failed!${NC}"
    ERROR=$(echo "$RESPONSE" | jq -r '.error // .message // "Unknown error"')
    echo -e "${RED}Error: $ERROR${NC}"
    exit 1
fi