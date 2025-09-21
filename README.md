# LLM Function Calling Demo

A Go demonstration of how Large Language Models (LLMs) can act as intelligent agents that call external functions to retrieve real-world data.

## Features

- 🤖 Uses Claude 3.5 Sonnet as the AI agent
- 🔧 Demonstrates function calling capabilities
- 🌦️ Retrieves real-time weather data
- 📊 Shows transparent function execution
- 🎯 Educational CLI tool for understanding LLM agents

## Prerequisites

- Go 1.20 or higher
- OpenRouter API key to access Claude models

## Setup

1. Clone the repository:
```bash
git clone https://github.com/steve/llm-function-calling.git
cd llm-function-calling
```

2. Install dependencies:
```bash
go mod tidy
```

3. Set up your API key:
```bash
export OPENROUTER_API_KEY="your-openrouter-api-key"
```

To get an API key:
- **OpenRouter API Key**: Sign up at https://openrouter.ai/ for access to Claude models

## Usage

### Basic usage with default query:
```bash
go run .
```

This will ask: "How is the weather in Jupiter, FL today?"

### Custom query:
```bash
go run . -query "What's the weather like in London, UK?"
```

### Build and run:
```bash
go build -o llm-demo
./llm-demo -query "Tell me about the weather in Paris, France"
```

## How It Works

1. **User Query**: You ask a natural language question about weather
2. **AI Processing**: Claude analyzes your query and determines it needs weather data
3. **Function Call**: Claude calls the `get_weather` function with the location
4. **Data Retrieval**: The function fetches real weather data from the National Weather Service (weather.gov)
5. **Response Generation**: Claude incorporates the data into a natural language response

## Example Output

```
🤖 LLM Function Calling Demo
=============================
User Query: How is the weather in Jupiter, FL today?

📤 Sending query to Claude Sonnet...

🔧 Claude wants to call a function:
   Function: get_weather
   Arguments: {"location":"Jupiter, FL"}

⚡ Executing function...
✅ Function executed successfully!

📊 Function Result:
Weather for Jupiter, FL:
Period: This Afternoon
Temperature: 76°F
Conditions: Partly Cloudy
Wind: 10 mph E
Details: Partly cloudy skies with comfortable temperatures and light easterly winds.

📤 Sending function results back to Claude...

🎯 Claude's Final Response:
============================
The weather in Jupiter, Florida this afternoon is looking quite nice! It's currently 76°F with partly cloudy conditions. There's a light 10 mph breeze coming from the east, making it feel comfortable. The partly cloudy skies and pleasant temperature make it great weather for outdoor activities!
```

## Project Structure

```
.
├── main.go         # Main CLI application with Claude integration
├── weather.go      # Weather function implementation
├── go.mod          # Go module file
├── go.sum          # Go module checksums
└── README.md       # This file
```

## Architecture

The demo showcases the interaction between:
- **LLM Agent** (Claude 3.5 Sonnet via OpenRouter): Understands queries and orchestrates function calls
- **Function Registry**: Defines available functions the agent can use
- **Function Handlers**: Execute actual operations (National Weather Service API calls)
- **Response Pipeline**: Combines function results with AI reasoning

## Development

### Run tests:
```bash
go test ./...
```

### Format code:
```bash
go fmt ./...
```

### Lint:
```bash
go vet ./...
```

## Limitations

- Currently supports only weather queries for US locations (by design for demonstration)
- Uses OpenRouter as a proxy to access Claude models
- Requires internet connection for API calls
- Supports limited predefined locations (Jupiter FL, Miami FL, New York NY, Los Angeles CA, Chicago IL)

## License

MIT