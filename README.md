# LoginRadius Webhook MCP Server

A Model Context Protocol (MCP) server for managing LoginRadius webhook configurations through natural language commands.

## Features

This MCP server provides tools to:
- List all webhook configurations
- Get details of a specific webhook
- Create new webhook configurations
- Update existing webhook configurations
- Delete webhook configurations
- List all available webhook event types

## Prerequisites

- Go 1.21 or higher
- LoginRadius API credentials (API Key and API Secret)
- An MCP-compatible client (e.g., Claude Desktop, Cline)

## Installation

1. Clone or download this repository:
```bash
git clone <your-repo-url>
cd loginradius-webhook-mcp
```

2. Install dependencies:
```bash
go mod download
```

3. Build the server:
```bash
go build -o loginradius-webhook-mcp
```

## Configuration

### Environment Variables

Set the following environment variables with your LoginRadius credentials:

```bash
export LOGINRADIUS_API_KEY="your-api-key"
export LOGINRADIUS_API_SECRET="your-api-secret-or-token"
```

**Note:** The current implementation uses the API secret as a bearer token placeholder. You may need to implement proper M2M token generation based on your LoginRadius authentication setup. Check the `authenticate` method in `client.go` and update it according to your authentication flow.

## Usage

### Running the Server

Run the MCP server:
```bash
./loginradius-webhook-mcp
```

The server communicates via stdio and is designed to be used with MCP clients.

### Configuring with Claude Desktop

Add the following to your Claude Desktop configuration file:

**macOS:** `~/Library/Application Support/Claude/claude_desktop_config.json`
**Windows:** `%APPDATA%/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "loginradius-webhooks": {
      "command": "/path/to/loginradius-webhook-mcp",
      "env": {
        "LOGINRADIUS_API_KEY": "your-api-key",
        "LOGINRADIUS_API_SECRET": "your-api-secret"
      }
    }
  }
}
```

### Available Tools

Once configured, you can use natural language commands in Claude:

1. **List Webhooks**
   - "Show me all configured webhooks"
   - "List all webhooks"

2. **Get Webhook Details**
   - "Get details for webhook with ID xyz123"
   - "Show me webhook xyz123"

3. **Create Webhook**
   - "Create a webhook for Login events to https://example.com/webhook"
   - "Set up a new webhook for Register events"

4. **Update Webhook**
   - "Update webhook xyz123 to use URL https://new-url.com"
   - "Change the target URL for webhook xyz123"

5. **Delete Webhook**
   - "Delete webhook xyz123"
   - "Remove the webhook with ID xyz123"

6. **List Events**
   - "What webhook events are available?"
   - "Show me all webhook event types"

## Supported Webhook Events

The server supports all LoginRadius webhook events including:
- Authentication events (Login, Register, ResetPassword, etc.)
- Profile events (UpdateProfile, SetUsername, etc.)
- Email events (EmailVerification, AddEmail, RemoveEmail, etc.)
- Role events (AssignRoles, UnassignRoles, etc.)
- Organization events (OrgCreated, OrgUpdated, etc.)
- And many more...

## Development

### Project Structure

```
loginradius-webhook-mcp/
├── main.go          # MCP server setup and tool registration
├── client.go        # LoginRadius API client implementation
├── go.mod           # Go module dependencies
└── README.md        # This file
```

### Customization

#### Adding Authentication

The current implementation has a placeholder for M2M authentication. Update the `authenticate` method in `client.go`:

```go
func (c *LoginRadiusClient) authenticate(ctx context.Context) error {
    // Implement your M2M token generation logic here
    // Example: Call LoginRadius token endpoint
    // resp, err := c.getM2MToken()
    // c.bearerToken = resp.AccessToken
    return nil
}
```

#### Adding More Features

You can extend the server by:
1. Adding more tools in `registerTools` function in `main.go`
2. Implementing additional API methods in `client.go`
3. Adding support for advanced webhook features (headers, auth, query params)

### Testing

Test the API client independently:

```go
package main

import (
    "context"
    "testing"
)

func TestListWebhooks(t *testing.T) {
    client := NewLoginRadiusClient("test-key", "test-secret")
    ctx := context.Background()
    
    webhooks, err := client.ListWebhooks(ctx)
    if err != nil {
        t.Fatalf("Failed to list webhooks: %v", err)
    }
    
    t.Logf("Found %d webhooks", len(webhooks.Data))
}
```

## Troubleshooting

### Common Issues

1. **Authentication Errors**
   - Verify your API key and secret are correct
   - Ensure the bearer token generation is properly implemented
   - Check that webhook feature is enabled for your LoginRadius site

2. **Connection Issues**
   - Verify network connectivity to `api.loginradius.com`
   - Check firewall settings
   - Ensure HTTPS is accessible

3. **Server Not Responding**
   - Check that environment variables are set correctly
   - Verify the MCP client configuration
   - Check server logs for errors

## API Reference

For detailed API documentation, refer to the LoginRadius Webhook API documentation:
- Base URL: `https://api.loginradius.com/v2/manage`
- Authentication: Bearer Token (M2M)

## License

[Your License Here]

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Support

For LoginRadius API support, contact: support@loginradius.com
For MCP-related questions, visit: https://github.com/mark3labs/mcp-go
