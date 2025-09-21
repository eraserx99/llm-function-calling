# MCP Datetime Server Integration

This project now includes a standalone MCP (Model Context Protocol) server that provides datetime functionality alongside the existing weather tool.

## Architecture

The system now consists of:
1. **Main Application** (`llm-demo`) - LLM function calling demo with OpenRouter/Claude integration
2. **Weather Tool** - Built-in function using National Weather Service API (unchanged)
3. **MCP Datetime Server** - Standalone MCP server providing timezone-aware datetime information

## MCP Datetime Server

### Location: `./mcp-datetime-server/`

The MCP datetime server provides real-time datetime information for US locations with full timezone support.

### Features:
- ✅ **Real-time datetime** using system time and Go's timezone library
- ✅ **US timezone support** for major cities across all time zones
- ✅ **DST awareness** automatic daylight saving time detection
- ✅ **MCP protocol** standard Model Context Protocol implementation
- ✅ **SSE transport** Server-Sent Events for running as a separate process
- ✅ **Stdio transport** fallback support for embedded operation
- ✅ **No API keys required** completely self-contained

### Supported Locations:
- **Florida**: Jupiter FL, Miami FL, Orlando FL, Tampa FL
- **New York**: New York NY, Buffalo NY
- **California**: Los Angeles CA, San Francisco CA, San Diego CA
- **Illinois**: Chicago IL
- **Texas**: Houston TX, Dallas TX, Austin TX
- **Arizona**: Phoenix AZ (no DST)
- **Colorado**: Denver CO
- **Washington**: Seattle WA

### Running the MCP Server:

The MCP datetime server now supports two transport modes:

#### Option 1: SSE Transport (Recommended - Separate Process)
```bash
# Start the server as a standalone process
./start-datetime-server.sh

# Or manually:
cd mcp-datetime-server
./datetime-server -transport sse -port 8080
```

The SSE server runs on http://localhost:8080 with endpoint at `/sse`. The main application will automatically connect to it.

#### Option 2: Stdio Transport (Embedded)
The main application can also start the MCP server automatically using stdio transport if the SSE server is not running. This happens as a fallback when SSE connection fails.

### Building the MCP Server:
```bash
cd mcp-datetime-server
go build -o datetime-server .
```

## Main Application Integration

The main application (`llm-demo`) now supports both tools:

### Available Functions:
1. **`get_weather`** - Weather information via National Weather Service
2. **`get_datetime`** - Current datetime via MCP server

### Usage Examples:

**Weather only:**
```bash
./llm-demo -query "What's the weather in Jupiter, FL?"
```

**Datetime only:**
```bash
./llm-demo -query "What time is it in Jupiter, FL?"
```

**Combined datetime and weather:**
```bash
./llm-demo -query "What's the current datetime and weather of Jupiter, FL?"
```

## How It Works

1. **User Query**: Natural language input requesting datetime and/or weather
2. **Claude Analysis**: LLM determines which tools to call based on the query
3. **Tool Execution**:
   - Weather queries → Direct function call to National Weather Service
   - Datetime queries → MCP protocol call to datetime server (via SSE or stdio)
   - Combined queries → Both tools called in sequence
4. **Connection Flow**:
   - Main app first attempts SSE connection to `http://localhost:8080/sse`
   - If SSE server is running, uses efficient HTTP-based communication
   - If SSE fails, falls back to stdio transport (spawns subprocess)
5. **Response Integration**: Claude combines results into natural language response

## Example Output

```
🤖 LLM Function Calling Demo
=============================
User Query: What's the current datetime and weather of Jupiter, FL?

📤 Sending query to Claude via OpenRouter...
✅ Successfully connected to MCP datetime server

🔧 Claude wants to call a function:
   Function: get_datetime
   Arguments: {"location": "Jupiter, FL"}

⚡ Executing function...
✅ Function executed successfully!

📊 Function Result:
Current datetime for Jupiter, FL:
Saturday, September 21, 2024 at 9:15:32 AM EDT
Timezone: America/New_York
UTC Offset: UTC-4
DST Active: true
Timestamp: 1727094932

🔧 Claude wants to call a function:
   Function: get_weather
   Arguments: {"location": "Jupiter, FL"}

⚡ Executing function...
✅ Function executed successfully!

📊 Function Result:
Weather for Jupiter, FL:
Period: Today
Temperature: 84°F
Conditions: Chance Showers And Thunderstorms
Wind: 10 to 14 mph NE
Details: A chance of showers and thunderstorms...

📤 Sending function results back to Claude...

🎯 Claude's Final Response:
============================
In Jupiter, Florida right now it's Saturday, September 21, 2024 at 9:15 AM EDT.
The weather today shows 84°F with a chance of showers and thunderstorms,
with northeast winds at 10-14 mph. It's currently daylight saving time,
so Jupiter is in the Eastern Daylight Time zone (UTC-4).
```

## Development Notes

### MCP Protocol Benefits:
- **Modularity**: Datetime functionality is completely separate from main app
- **Reusability**: MCP server can be used by other MCP-compatible applications
- **Scalability**: Easy to add more MCP servers for additional functionality
- **Standards Compliance**: Uses the official Model Context Protocol
- **Flexible Deployment**: SSE transport enables running as separate service
- **Resource Efficiency**: Server can be shared across multiple clients

### Technology Stack:
- **Main App**: Direct HTTP client for OpenRouter/Claude API
- **Weather**: National Weather Service REST API (free, no key)
- **MCP Server**: Go SDK for Model Context Protocol v0.6.0
- **Datetime**: Go standard library time package with IANA timezone data

## Requirements

- Go 1.25.1+
- OpenRouter API key (for Claude access)
- No additional API keys required for weather or datetime

## Troubleshooting

### SSE Transport Issues:
1. **Port already in use**: Change port with `-port` flag or `MCP_DATETIME_PORT` env var
2. **Connection refused**: Ensure SSE server is running (`./start-datetime-server.sh`)
3. **Firewall blocking**: Allow connections to localhost:8080

### General MCP Issues:
1. Ensure `./mcp-datetime-server/datetime-server` binary exists
2. Check that the MCP server builds successfully
3. MCP functionality will gracefully degrade - weather will still work

### Connection Behavior:
- Application first tries SSE connection (faster, more efficient)
- Automatically falls back to stdio transport if SSE unavailable
- Clear log messages indicate which transport is being used

The application provides clear error messages and fallback behavior when components are unavailable.