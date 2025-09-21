package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FunctionCallHandler struct {
	weatherFunc   *WeatherFunction
	mcpClient     *mcp.Client
	mcpSession    *mcp.ClientSession
}

func NewFunctionCallHandler() *FunctionCallHandler {
	handler := &FunctionCallHandler{
		weatherFunc: NewWeatherFunction(),
	}

	// Initialize MCP client for datetime server
	if err := handler.initMCPClient(); err != nil {
		log.Printf("Warning: Failed to initialize MCP datetime client: %v", err)
		log.Println("Datetime functionality will not be available")
	}

	return handler
}

func (h *FunctionCallHandler) initMCPClient() error {
	// Create MCP client
	h.mcpClient = mcp.NewClient(&mcp.Implementation{
		Name:    "llm-demo-client",
		Version: "v1.0.0",
	}, nil)

	// Try to connect via SSE transport first
	serverURL := "http://localhost:8080"

	// Create SSE client transport
	transport := &mcp.SSEClientTransport{
		Endpoint: serverURL + "/sse",
	}

	// Connect to the MCP server
	session, err := h.mcpClient.Connect(context.Background(), transport, nil)
	if err != nil {
		// Fallback to command transport if SSE fails
		log.Printf("Failed to connect via SSE, trying stdio transport: %v", err)

		cmdTransport := &mcp.CommandTransport{
			Command: exec.Command("./mcp-datetime-server/datetime-server", "-transport", "stdio"),
		}

		session, err = h.mcpClient.Connect(context.Background(), cmdTransport, nil)
		if err != nil {
			return fmt.Errorf("failed to connect to MCP datetime server: %w", err)
		}
		log.Println("✅ Connected to MCP datetime server via stdio transport")
	} else {
		log.Printf("✅ Successfully connected to MCP datetime server via SSE at %s", serverURL)
	}

	h.mcpSession = session
	return nil
}

func (h *FunctionCallHandler) HandleFunctionCall(name string, arguments string) (string, error) {
	switch name {
	case "get_weather":
		var args struct {
			Location string `json:"location"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "", fmt.Errorf("failed to parse arguments: %w", err)
		}
		return h.weatherFunc.GetWeather(args.Location)
	case "get_datetime":
		if h.mcpSession == nil {
			return "", fmt.Errorf("MCP datetime server is not available")
		}
		return h.callMCPDatetime(arguments)
	default:
		return "", fmt.Errorf("unknown function: %s", name)
	}
}

func (h *FunctionCallHandler) callMCPDatetime(arguments string) (string, error) {
	// Parse arguments
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", fmt.Errorf("failed to parse datetime arguments: %w", err)
	}

	// Call the MCP datetime tool
	params := &mcp.CallToolParams{
		Name:      "get_datetime",
		Arguments: args,
	}

	result, err := h.mcpSession.CallTool(context.Background(), params)
	if err != nil {
		return "", fmt.Errorf("failed to call MCP datetime tool: %w", err)
	}

	// Parse the MCP result
	if result.Content != nil && len(result.Content) > 0 {
		if textContent, ok := result.Content[0].(*mcp.TextContent); ok {
			return textContent.Text, nil
		}
	}

	return "", fmt.Errorf("no valid content returned from MCP datetime server")
}

// OpenRouter API structures
type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type ChatRequest struct {
	Model     string        `json:"model"`
	Messages  []ChatMessage `json:"messages"`
	Tools     []Tool        `json:"tools,omitempty"`
	MaxTokens int           `json:"max_tokens"`
}

type Tool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string      `json:"name"`
		Description string      `json:"description"`
		Parameters  interface{} `json:"parameters"`
	} `json:"function"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Role      string     `json:"role"`
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls,omitempty"`
		} `json:"message"`
	} `json:"choices"`
}

func main() {
	var query string
	flag.StringVar(&query, "query", "", "Natural language query to ask the AI agent")
	flag.Parse()

	if query == "" {
		query = "What's the current datetime and weather of Jupiter, FL?"
		fmt.Printf("No query provided. Using default: %s\n\n", query)
	}

	// Get API key from environment
	openRouterAPIKey := os.Getenv("OPENROUTER_API_KEY")
	if openRouterAPIKey == "" {
		log.Fatal("Please set OPENROUTER_API_KEY environment variable")
	}

	handler := NewFunctionCallHandler()

	fmt.Println("🤖 LLM Function Calling Demo")
	fmt.Println("=============================")
	fmt.Printf("User Query: %s\n\n", query)

	// Define available tools
	tools := []Tool{
		{
			Type: "function",
			Function: struct {
				Name        string      `json:"name"`
				Description string      `json:"description"`
				Parameters  interface{} `json:"parameters"`
			}{
				Name:        "get_weather",
				Description: "Get the current weather for a specific US location using National Weather Service",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]interface{}{
							"type":        "string",
							"description": "The city and state, e.g. 'Jupiter, FL' or 'New York, NY' (US locations only)",
						},
					},
					"required": []string{"location"},
				},
			},
		},
		{
			Type: "function",
			Function: struct {
				Name        string      `json:"name"`
				Description string      `json:"description"`
				Parameters  interface{} `json:"parameters"`
			}{
				Name:        "get_datetime",
				Description: "Get the current date and time for a specific US location with timezone information",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]interface{}{
							"type":        "string",
							"description": "The city and state, e.g. 'Jupiter, FL' or 'New York, NY' (US locations only)",
						},
					},
					"required": []string{"location"},
				},
			},
		},
	}

	// Create initial messages
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: "You are a helpful assistant that can check the weather and get current date/time information. Use get_weather for weather information and get_datetime for current date/time in specific locations. You can use both functions if the user asks for both weather and time information.",
		},
		{
			Role:    "user",
			Content: query,
		},
	}

	fmt.Println("📤 Sending query to Claude via OpenRouter...")

	// First API call
	response, err := callOpenRouter(openRouterAPIKey, messages, tools)
	if err != nil {
		log.Fatalf("Error calling OpenRouter: %v", err)
	}

	message := response.Choices[0].Message

	// Check if the model wants to use a tool
	if len(message.ToolCalls) > 0 {
		fmt.Println("\n🔧 Claude wants to call functions:")

		// Add the assistant message with all tool calls first
		messages = append(messages, ChatMessage{
			Role:      "assistant",
			Content:   message.Content,
			ToolCalls: message.ToolCalls,
		})

		// Execute each tool call and add results
		for _, toolCall := range message.ToolCalls {
			fmt.Printf("\n   Function: %s\n", toolCall.Function.Name)
			fmt.Printf("   Arguments: %s\n", toolCall.Function.Arguments)

			// Execute the function
			fmt.Println("   ⚡ Executing function...")
			result, err := handler.HandleFunctionCall(toolCall.Function.Name, toolCall.Function.Arguments)
			if err != nil {
				log.Fatalf("Error executing function: %v", err)
			}

			fmt.Println("   ✅ Function executed successfully!")
			fmt.Printf("   📊 Result: %s\n", result)

			// Add tool result message
			messages = append(messages, ChatMessage{
				Role:       "tool",
				Content:    result,
				ToolCallID: toolCall.ID,
			})
		}

		// Second API call with function results
		fmt.Println("📤 Sending function results back to Claude...")
		response, err = callOpenRouter(openRouterAPIKey, messages, nil)
		if err != nil {
			log.Fatalf("Error calling OpenRouter: %v", err)
		}
	}

	// Display final response
	fmt.Println("🎯 Claude's Final Response:")
	fmt.Println("============================")
	fmt.Println(response.Choices[0].Message.Content)
}

func callOpenRouter(apiKey string, messages []ChatMessage, tools []Tool) (*ChatResponse, error) {
	request := ChatRequest{
		Model:     "anthropic/claude-3.5-sonnet",
		Messages:  messages,
		MaxTokens: 1000,
	}

	if tools != nil {
		request.Tools = tools
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response ChatResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}