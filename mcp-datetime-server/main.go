package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DatetimeInput represents the input for datetime queries
type DatetimeInput struct {
	Location string `json:"location"`
}

// DatetimeOutput represents the output for datetime queries
type DatetimeOutput struct {
	Location    string `json:"location"`
	DateTime    string `json:"datetime"`
	Timezone    string `json:"timezone"`
	UTCOffset   string `json:"utc_offset"`
	DSTActive   bool   `json:"dst_active"`
	Timestamp   int64  `json:"timestamp"`
	Error       string `json:"error,omitempty"`
}

// US timezone mapping for major cities
var usTimezones = map[string]string{
	// Florida
	"jupiter, fl":     "America/New_York",
	"jupiter fl":      "America/New_York",
	"miami, fl":       "America/New_York",
	"miami fl":        "America/New_York",
	"orlando, fl":     "America/New_York",
	"orlando fl":      "America/New_York",
	"tampa, fl":       "America/New_York",
	"tampa fl":        "America/New_York",

	// New York
	"new york, ny":    "America/New_York",
	"new york ny":     "America/New_York",
	"buffalo, ny":     "America/New_York",
	"buffalo ny":      "America/New_York",

	// California
	"los angeles, ca": "America/Los_Angeles",
	"los angeles ca":  "America/Los_Angeles",
	"san francisco, ca": "America/Los_Angeles",
	"san francisco ca": "America/Los_Angeles",
	"san diego, ca":   "America/Los_Angeles",
	"san diego ca":    "America/Los_Angeles",

	// Illinois
	"chicago, il":     "America/Chicago",
	"chicago il":      "America/Chicago",

	// Texas
	"houston, tx":     "America/Chicago",
	"houston tx":      "America/Chicago",
	"dallas, tx":      "America/Chicago",
	"dallas tx":       "America/Chicago",
	"austin, tx":      "America/Chicago",
	"austin tx":       "America/Chicago",

	// Arizona (no DST)
	"phoenix, az":     "America/Phoenix",
	"phoenix az":      "America/Phoenix",

	// Colorado
	"denver, co":      "America/Denver",
	"denver co":       "America/Denver",

	// Washington
	"seattle, wa":     "America/Los_Angeles",
	"seattle wa":      "America/Los_Angeles",
}

// GetDatetime implements the datetime retrieval function
func GetDatetime(ctx context.Context, req *mcp.CallToolRequest, input DatetimeInput) (*mcp.CallToolResult, DatetimeOutput, error) {
	location := strings.ToLower(strings.TrimSpace(input.Location))

	// Look up timezone for the location
	timezoneName, exists := usTimezones[location]
	if !exists {
		return nil, DatetimeOutput{
			Location: input.Location,
			Error:    fmt.Sprintf("Location '%s' not found. Supported locations include major US cities like Jupiter FL, Miami FL, New York NY, Los Angeles CA, Chicago IL, etc.", input.Location),
		}, nil
	}

	// Load the timezone
	tz, err := time.LoadLocation(timezoneName)
	if err != nil {
		return nil, DatetimeOutput{
			Location: input.Location,
			Error:    fmt.Sprintf("Failed to load timezone for %s: %v", input.Location, err),
		}, nil
	}

	// Get current time in the specified timezone
	now := time.Now().In(tz)

	// Check if DST is active
	_, offset := now.Zone()
	utcOffset := fmt.Sprintf("UTC%+d", offset/3600)

	// Format datetime
	dateTimeStr := now.Format("Monday, January 2, 2006 at 3:04:05 PM MST")

	return nil, DatetimeOutput{
		Location:    input.Location,
		DateTime:    dateTimeStr,
		Timezone:    timezoneName,
		UTCOffset:   utcOffset,
		DSTActive:   isDSTActive(now),
		Timestamp:   now.Unix(),
	}, nil
}

// isDSTActive checks if daylight saving time is currently active
func isDSTActive(t time.Time) bool {
	// Get timezone info
	_, offset := t.Zone()
	// Compare with standard time for the same timezone
	jan := time.Date(t.Year(), 1, 1, 12, 0, 0, 0, t.Location())
	_, janOffset := jan.Zone()

	// If current offset is different from January offset, DST is likely active
	return offset != janOffset
}

func main() {
	// Parse command-line flags
	port := flag.String("port", "8080", "Port to run the SSE server on")
	transportType := flag.String("transport", "sse", "Transport type: sse or stdio")
	flag.Parse()

	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "datetime-server",
		Version: "v1.0.0",
	}, nil)

	// Create tool definition
	tool := &mcp.Tool{
		Name:        "get_datetime",
		Description: "Get the current date and time for a specific US location with timezone information",
	}

	// Add the datetime tool
	mcp.AddTool(server, tool, GetDatetime)

	log.Printf("Starting MCP datetime server with %s transport...\n", *transportType)
	log.Println("Supported locations:", getSupportedLocations())

	// Choose transport based on flag
	if *transportType == "sse" {
		// Create SSE handler with the server
		sseHandler := mcp.NewSSEHandler(
			func(request *http.Request) *mcp.Server {
				return server
			},
			nil, // Use default options
		)

		// Set up HTTP handler
		http.Handle("/sse", sseHandler)

		log.Printf("MCP datetime server running on http://localhost:%s\n", *port)
		log.Printf("SSE endpoint: http://localhost:%s/sse\n", *port)

		// Start HTTP server
		if err := http.ListenAndServe(":"+*port, nil); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	} else {
		// Use stdio transport for backward compatibility
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}
}

// getSupportedLocations returns a formatted list of supported locations
func getSupportedLocations() string {
	var locations []string
	seen := make(map[string]bool)

	for loc := range usTimezones {
		if !seen[loc] {
			locations = append(locations, loc)
			seen[loc] = true
		}
	}

	return strings.Join(locations, ", ")
}