#!/bin/bash

# Start the MCP datetime server with SSE transport
# This script runs the server as a separate process

PORT="${MCP_DATETIME_PORT:-8080}"

echo "Building MCP datetime server..."
cd mcp-datetime-server
go build -o datetime-server .

if [ $? -ne 0 ]; then
    echo "Failed to build datetime server"
    exit 1
fi

echo "Starting MCP datetime server on port $PORT with SSE transport..."
echo "Server will be available at http://localhost:$PORT"
echo ""
echo "Endpoints:"
echo "  - SSE: http://localhost:$PORT/sse"
echo "  - Messages: http://localhost:$PORT/messages"
echo ""

# Run the server
./datetime-server -port "$PORT" -transport sse