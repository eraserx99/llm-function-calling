# LLM Function Calling Demo

A Go-based demonstration of LLM function calling capabilities using Claude 3.5 Sonnet via OpenRouter, featuring both direct function tools and MCP (Model Context Protocol) server integration.

## 🌟 Features

- **LLM Function Calling**: Demonstrates how Claude can intelligently call functions based on natural language queries
- **Weather Tool**: Real-time weather data from National Weather Service (completely free, no API key)
- **MCP Datetime Server**: Standalone MCP server providing timezone-aware datetime information
- **SSE Transport**: Server-Sent Events for efficient client-server communication
- **Smart Tool Selection**: LLM automatically chooses appropriate tools based on user queries
- **Fallback Support**: Automatic fallback from SSE to stdio transport

## 📋 Prerequisites

- Go 1.21+ (tested with 1.25.1)
- OpenRouter API key for Claude access
- No additional API keys required (weather and datetime are free)

## 🚀 Quick Start

### 1. Clone and Build

```bash
# Clone the repository
git clone https://github.com/steve/llm-function-calling.git
cd llm-function-calling

# Build the main application
go build -o llm-demo .

# Build the MCP datetime server
cd mcp-datetime-server
go build -o datetime-server .
cd ..
```

### 2. Set up OpenRouter API Key

```bash
export OPENROUTER_API_KEY="your-api-key-here"
```

Get your API key from [OpenRouter](https://openrouter.ai/)

### 3. Start the MCP Datetime Server (Optional but Recommended)

```bash
# Option 1: Use the startup script
./start-datetime-server.sh

# Option 2: Run manually
cd mcp-datetime-server
./datetime-server -transport sse -port 8080
```

The server will run on `http://localhost:8080/sse`

### 4. Run Example Queries

```bash
# Weather only
./llm-demo -query "What's the weather in Jupiter, FL?"

# Datetime only
./llm-demo -query "What time is it in New York?"

# Combined query
./llm-demo -query "What's the current time and weather in Jupiter, FL?"

# Default query (if no -query flag provided)
./llm-demo
```

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────┐
│                User Query                        │
│         "What's the time and weather             │
│              in Jupiter, FL?"                    │
└────────────────────┬────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────┐
│             Main Application                     │
│               (llm-demo)                         │
│                                                  │
│  ┌──────────────────────────────────────────┐  │
│  │         Claude 3.5 Sonnet                │  │
│  │         (via OpenRouter)                 │  │
│  └────────────┬──────────┬──────────────────┘  │
│               │          │                      │
│         Tool Calls    Tool Calls                │
│               │          │                      │
│               ▼          ▼                      │
│  ┌─────────────────┐  ┌──────────────────┐    │
│  │  Weather Tool   │  │   MCP Client     │    │
│  │  (Built-in)     │  │                  │    │
│  └────────┬────────┘  └────────┬─────────┘    │
└───────────┼────────────────────┼───────────────┘
            │                    │
            ▼                    │ SSE/stdio
┌─────────────────────┐          ▼
│  National Weather   │   ┌──────────────────┐
│   Service API       │   │  MCP Datetime    │
│  (weather.gov)      │   │     Server       │
└─────────────────────┘   │  (Port 8080)     │
                          └──────────────────┘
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

## 📊 Example Output

```
🤖 LLM Function Calling Demo
=============================
User Query: What's the current time and weather of Jupiter, FL?

📤 Sending query to Claude via OpenRouter...
✅ Successfully connected to MCP datetime server via SSE at http://localhost:8080

🔧 Claude wants to call functions:

   Function: get_datetime
   Arguments: {"location": "Jupiter, FL"}
   ⚡ Executing function...
   ✅ Function executed successfully!
   📊 Result: {"datetime":"Sunday, September 21, 2025 at 3:28:42 PM EDT"...}

   Function: get_weather
   Arguments: {"location": "Jupiter, FL"}
   ⚡ Executing function...
   ✅ Function executed successfully!
   📊 Result: Weather for Jupiter, FL: 84°F, Chance Showers...

📤 Sending function results back to Claude...

🎯 Claude's Final Response:
============================
In Jupiter, Florida right now:

**Time**: It's currently Sunday, September 21, 2025 at 3:28 PM EDT
- Timezone: Eastern Daylight Time (UTC-4)
- Daylight Saving Time is active

**Weather**: 84°F with a chance of showers and thunderstorms
- Conditions: Mostly cloudy
- Wind: Northeast at 15 mph, gusts up to 21 mph
- Chance of precipitation: 40%
```

## 📦 Project Structure

```
llm-function-calling/
├── main.go                     # Main application with LLM orchestration
├── weather.go                  # Weather tool implementation
├── mcp-datetime-server/
│   ├── main.go                # MCP datetime server
│   └── datetime-server        # Compiled binary (git-ignored)
├── start-datetime-server.sh    # Server startup script
├── specs/                      # Feature specifications
│   └── 003-i-would-like/      # MCP server specification
├── go.mod                      # Go module definition
├── go.sum                      # Go module checksums
├── .gitignore                  # Git ignore rules
├── README.md                   # This file
├── MCP-DATETIME-README.md      # MCP server documentation
└── llm-demo                    # Main binary (git-ignored)
```

## 🔧 Available Tools

### 1. Weather Tool (`get_weather`)
- **Source**: National Weather Service API
- **Coverage**: All US locations
- **Features**: Temperature, conditions, wind, detailed forecasts
- **No API key required**

### 2. Datetime Tool (`get_datetime`)
- **Protocol**: MCP (Model Context Protocol)
- **Transport**: SSE or stdio
- **Features**: Current time, timezone info, DST awareness
- **Coverage**: Major US cities

### Supported Locations

#### Weather (All US locations via NWS)
- Nationwide coverage using coordinates lookup

#### Datetime (Major US cities)
- **East Coast**: New York NY, Miami FL, Jupiter FL, Orlando FL, Tampa FL, Buffalo NY
- **West Coast**: Los Angeles CA, San Francisco CA, San Diego CA, Seattle WA
- **Central**: Chicago IL, Houston TX, Dallas TX, Austin TX
- **Mountain**: Denver CO, Phoenix AZ

## 🛠️ Configuration

### MCP Server Options

```bash
# Run with SSE transport (recommended for production)
./mcp-datetime-server/datetime-server -transport sse -port 8080

# Run with stdio transport (for embedded use)
./mcp-datetime-server/datetime-server -transport stdio
```

### Environment Variables

- `OPENROUTER_API_KEY`: Required for Claude API access
- `MCP_DATETIME_PORT`: Optional, defaults to 8080

## 🔌 MCP Transport Modes

### SSE (Server-Sent Events)
- **Pros**: Separate process, resource sharing, persistent server
- **Use Case**: Production deployments, multiple clients
- **Port**: 8080 (configurable)

### Stdio
- **Pros**: Simple, no network setup, embedded operation
- **Use Case**: Development, single client, testing
- **Fallback**: Automatic when SSE unavailable

## 🐛 Troubleshooting

### MCP Connection Issues
1. **SSE Connection Failed**: Ensure the MCP server is running on port 8080
2. **Port Already in Use**: Change port with `-port` flag
3. **Fallback to Stdio**: Check logs for automatic fallback messages

### API Issues
1. **OpenRouter API Key**: Ensure `OPENROUTER_API_KEY` is set
2. **Rate Limits**: Check OpenRouter dashboard for usage
3. **Tool Errors**: Review function result messages for details

## 🧪 Development

### Running Tests
```bash
go test ./...
```

### Building for Different Platforms
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o llm-demo .

# Windows
GOOS=windows GOARCH=amd64 go build -o llm-demo.exe .

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o llm-demo .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o llm-demo .
```

### Adding New Tools

1. **Direct Tool**: Add to `FunctionCallHandler` in `main.go`
2. **MCP Tool**: Extend the MCP server with new tool definitions
3. **Register**: Add tool definition to the `tools` array

## 📚 Technical Details

### Technologies Used
- **Language**: Go 1.25.1
- **LLM**: Claude 3.5 Sonnet (via OpenRouter)
- **MCP SDK**: v0.6.0
- **Weather API**: National Weather Service (weather.gov)
- **Transport**: SSE (Server-Sent Events) / stdio

### Message Flow
1. User query → Main application
2. Main app → OpenRouter → Claude 3.5 Sonnet
3. Claude analyzes and returns tool calls
4. Main app executes tools (direct or via MCP)
5. Tool results → Claude for final response
6. Natural language response → User

## 📄 License

[Add your license here]

## 🤝 Contributing

Contributions are welcome! Please feel free to submit pull requests.

## 📞 Support

For issues, questions, or suggestions, please open an issue on GitHub.

---

Built with ❤️ using Go and Claude