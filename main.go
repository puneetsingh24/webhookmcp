package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	serverName    = "loginradius-webhook-mcp"
	serverVersion = "1.0.0"
)

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		// Only log if it's not a "file not found" error
		if !os.IsNotExist(err) {
			log.Printf("Warning: Error loading .env file: %v", err)
		}
	}

	// Create MCP server
	s := server.NewMCPServer(
		serverName,
		serverVersion,
		server.WithToolCapabilities(false),
	)

	// Get API credentials from environment
	apiKey := os.Getenv("LOGINRADIUS_API_KEY")
	apiSecret := os.Getenv("LOGINRADIUS_API_SECRET")

	if apiKey == "" || apiSecret == "" {
		log.Fatal("LOGINRADIUS_API_KEY and LOGINRADIUS_API_SECRET environment variables must be set")
	}

	// Initialize API client
	client := NewLoginRadiusClient(apiKey, apiSecret)

	// Optional: Override token URL and audience if provided
	if tokenURL := os.Getenv("LOGINRADIUS_TOKEN_URL"); tokenURL != "" {
		client.SetTokenURL(tokenURL)
	}
	if tokenAudience := os.Getenv("LOGINRADIUS_TOKEN_AUDIENCE"); tokenAudience != "" {
		client.SetTokenAudience(tokenAudience)
	}

	// Register tools
	registerTools(s, client)

	// Define a simple "hello_world" tool
	//tool := mcp.NewTool("hello_world",
	//	mcp.WithDescription("Say hello to someone"),
	//	mcp.WithString("name", mcp.Required(), mcp.Description("Name of the person")),
	//)

	// Create SSE server
	sseSrv := server.NewSSEServer(
		s,
		server.WithBaseURL("http://localhost:8080"),
		server.WithSSEEndpoint("/sse"),
		server.WithMessageEndpoint("/message"),
		server.WithStaticBasePath("/mcp"),
	)

	// Mount handlers
	mux := http.NewServeMux()
	mux.Handle("/mcp/sse", sseSrv.SSEHandler())
	mux.Handle("/mcp/message", sseSrv.MessageHandler())

	addr := ":8080"
	log.Printf("Starting SSE MCP server at %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Error starting HTTP server: %v", err)
	}

	// Start server
	if err := server.ServeStdio(s); err != nil {
		log.Fatal(err)
	}
}

func registerTools(s *server.MCPServer, client *LoginRadiusClient) {
	// List all webhooks
	s.AddTool(mcp.Tool{
		Name:        "list_webhooks",
		Description: "List all webhook configurations for the tenant",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, listWebhooksHandler(client))

	// Get webhook by ID
	s.AddTool(mcp.Tool{
		Name:        "get_webhook",
		Description: "Get details of a specific webhook configuration by ID",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The webhook ID",
				},
			},
			Required: []string{"hookId"},
		},
	}, getWebhookHandler(client))

	// Create webhook
	s.AddTool(mcp.Tool{
		Name:        "create_webhook",
		Description: "Create a new webhook configuration",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"event": map[string]interface{}{
					"type":        "string",
					"description": "The event type (e.g., Login, Register, UpdateProfile)",
					"enum": []string{
						"Login", "Register", "UpdateProfile", "ResetPassword", "ChangePassword",
						"EmailVerification", "AddEmail", "RemoveEmail", "BlockAccount", "DeleteAccount",
						"SetUsername", "AssignRoles", "UnassignRoles", "SetPassword", "LinkAccount",
						"UnlinkAccount", "UpdatePhoneId", "VerifyPhoneNumber", "InvalidateEmailVerification",
						"RemoveRoleContext", "CreateCustomObject", "UpdateCustomObject", "DeleteCustomObject",
						"InvalidatePhoneVerification", "RemovePhoneId", "ConsentProfileUpdate", "SetPIN",
						"ResetPIN", "ChangePIN", "UpdateUid",
					},
				},
				"targetUrl": map[string]interface{}{
					"type":        "string",
					"description": "The target URL for the webhook",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "The name of the webhook (optional)",
				},
				"secretName": map[string]interface{}{
					"type":        "string",
					"description": "The secret name for the webhook (optional)",
				},
			},
			Required: []string{"event", "targetUrl"},
		},
	}, createWebhookHandler(client))

	// Update webhook
	s.AddTool(mcp.Tool{
		Name:        "update_webhook",
		Description: "Update an existing webhook configuration",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The webhook ID",
				},
				"targetUrl": map[string]interface{}{
					"type":        "string",
					"description": "The new target URL for the webhook",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "The new name of the webhook (optional)",
				},
				"secretName": map[string]interface{}{
					"type":        "string",
					"description": "The new secret name (optional)",
				},
			},
			Required: []string{"hookId", "targetUrl"},
		},
	}, updateWebhookHandler(client))

	// Delete webhook
	s.AddTool(mcp.Tool{
		Name:        "delete_webhook",
		Description: "Delete a webhook configuration",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The webhook ID to delete",
				},
			},
			Required: []string{"hookId"},
		},
	}, deleteWebhookHandler(client))

	// List available events
	s.AddTool(mcp.Tool{
		Name:        "list_webhook_events",
		Description: "List all available webhook event types",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, listWebhookEventsHandler(client))
}

// Handler functions
func listWebhooksHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		webhooks, err := client.ListWebhooks(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to list webhooks: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Found %d webhooks:\n%s",
			len(webhooks.Data), formatWebhooks(webhooks.Data))), nil
	}
}

func getWebhookHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Extract arguments from request
		arguments, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments format"), nil
		}

		hookID, ok := arguments["hookId"].(string)
		if !ok {
			return mcp.NewToolResultError("hookId must be a string"), nil
		}

		webhook, err := client.GetWebhook(ctx, hookID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get webhook: %v", err)), nil
		}

		return mcp.NewToolResultText(formatWebhook(webhook)), nil
	}
}

func createWebhookHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Extract arguments from request
		arguments, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments format"), nil
		}

		event, _ := arguments["event"].(string)
		targetUrl, _ := arguments["targetUrl"].(string)
		name, _ := arguments["name"].(string)
		secretName, _ := arguments["secretName"].(string)

		createReq := WebhookCreateRequest{
			Event:      event,
			TargetUrl:  targetUrl,
			Name:       name,
			SecretName: secretName,
		}

		webhook, err := client.CreateWebhook(ctx, createReq)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to create webhook: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Webhook created successfully:\n%s", formatWebhook(webhook))), nil
	}
}

func updateWebhookHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Extract arguments from request
		arguments, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments format"), nil
		}

		hookID, _ := arguments["hookId"].(string)
		targetUrl, _ := arguments["targetUrl"].(string)
		name, _ := arguments["name"].(string)
		secretName, _ := arguments["secretName"].(string)

		updateReq := WebhookUpdateRequest{
			TargetUrl:  targetUrl,
			Name:       &name,
			SecretName: secretName,
		}

		webhook, err := client.UpdateWebhook(ctx, hookID, updateReq)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to update webhook: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Webhook updated successfully:\n%s", formatWebhook(webhook))), nil
	}
}

func deleteWebhookHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Extract arguments from request
		arguments, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments format"), nil
		}

		hookID, _ := arguments["hookId"].(string)

		err := client.DeleteWebhook(ctx, hookID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to delete webhook: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Webhook %s deleted successfully", hookID)), nil
	}
}

func listWebhookEventsHandler(client *LoginRadiusClient) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		events, err := client.ListWebhookEvents(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to list webhook events: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Available webhook events:\n%s", formatEvents(events))), nil
	}
}

func formatWebhooks(webhooks []Webhook) string {
	if len(webhooks) == 0 {
		return "No webhooks configured"
	}

	result := ""
	for i, wh := range webhooks {
		result += fmt.Sprintf("%d. ID: %s\n   Event: %s\n   URL: %s\n   Name: %s\n   Created: %s\n\n",
			i+1, wh.ID, wh.Event, wh.TargetUrl, wh.Name, wh.CreatedDate)
	}
	return result
}

func formatWebhook(wh *Webhook) string {
	return fmt.Sprintf(`Webhook Details:
- ID: %s
- Event: %s
- Target URL: %s
- Name: %s
- Secret Name: %s
- Created: %s
- Last Modified: %s
- Is Integration: %v`,
		wh.ID, wh.Event, wh.TargetUrl, wh.Name, wh.SecretName,
		wh.CreatedDate, wh.LastModifiedDate, wh.IsIntegrationWebhook)
}

func formatEvents(events []string) string {
	result := ""
	for i, event := range events {
		result += fmt.Sprintf("%d. %s\n", i+1, event)
	}
	return result
}
