# Quick Start Guide

## 1. Setup

### Install Go
Make sure you have Go 1.21 or higher installed:
```bash
go version
```

### Get the Code
```bash
# Clone or create the project directory
cd loginradius-webhook-mcp
```

### Install Dependencies
```bash
make deps
# or
go mod download
```

## 2. Configure Credentials

### Option A: Environment Variables
```bash
export LOGINRADIUS_API_KEY="your-api-key"
export LOGINRADIUS_API_SECRET="your-m2m-token"
```

### Option B: .env File
Copy the example and edit:
```bash
cp .env.example .env
# Edit .env with your credentials
```

## 3. Build

```bash
make build
# or
go build -o loginradius-webhook-mcp
```

## 4. Test the Server

Run directly to test:
```bash
./loginradius-webhook-mcp
```

The server should start and wait for MCP protocol messages via stdin.

## 5. Configure with Claude Desktop

### macOS
Edit: `~/Library/Application Support/Claude/claude_desktop_config.json`

### Windows
Edit: `%APPDATA%/Claude/claude_desktop_config.json`

### Linux
Edit: `~/.config/Claude/claude_desktop_config.json`

Add the configuration:
```json
{
  "mcpServers": {
    "loginradius-webhooks": {
      "command": "/full/path/to/loginradius-webhook-mcp",
      "env": {
        "LOGINRADIUS_API_KEY": "your-api-key",
        "LOGINRADIUS_API_SECRET": "your-api-secret"
      }
    }
  }
}
```

**Important:** Use the absolute path to your binary!

## 6. Restart Claude Desktop

After adding the configuration, restart Claude Desktop completely (not just the window).

## 7. Test in Claude

Try these commands in Claude Desktop:

```
"List all my webhooks"
"Show me available webhook events"
"Create a webhook for Login events to https://example.com/hook"
```

## Example Conversations

### List Webhooks
```
You: Show me all configured webhooks
Claude: [Calls list_webhooks tool]
Found 2 webhooks:
1. ID: abc123
   Event: Login
   URL: https://example.com/login
   Name: Login Handler
   Created: 2024-01-15T10:00:00Z
...
```

### Create a Webhook
```
You: Create a webhook for Register events pointing to https://myapp.com/register-hook
Claude: [Calls create_webhook tool]
Webhook created successfully:
- ID: xyz789
- Event: Register
- Target URL: https://myapp.com/register-hook
...
```

### Get Webhook Details
```
You: Get details for webhook abc123
Claude: [Calls get_webhook tool]
Webhook Details:
- ID: abc123
- Event: Login
- Target URL: https://example.com/login
...
```

## Troubleshooting

### "Command not found" Error
- Make sure you're using the absolute path in the configuration
- Verify the binary was built successfully: `ls -la loginradius-webhook-mcp`
- Make the binary executable: `chmod +x loginradius-webhook-mcp`

### Authentication Errors
- Verify your API key and secret are correct
- Check that the webhook feature is enabled in your LoginRadius dashboard
- Update the `authenticate` method in `client.go` if you need custom M2M token logic

### Server Not Appearing in Claude
- Restart Claude Desktop completely
- Check the configuration file for JSON syntax errors
- Look at Claude Desktop logs (Help → View Logs)

### Testing the Binary
Test if the server responds to MCP protocol:
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | ./loginradius-webhook-mcp
```

You should see a JSON response with server capabilities.

## Development Tips

### Hot Reload During Development
While developing, rebuild after changes:
```bash
make build && ./loginradius-webhook-mcp
```

### Add Logging
Add debug logging in your code:
```go
import "log"

log.Printf("Debug: Processing webhook ID: %s", hookID)
```

### Test Individual Functions
Create a test file:
```bash
go test -v
```

## Next Steps

1. **Customize Authentication**: Update the `authenticate` method in `client.go` for your M2M flow
2. **Add More Tools**: Extend `registerTools` in `main.go` to add capabilities
3. **Error Handling**: Improve error messages for better user experience
4. **Add Features**: Implement support for webhook headers, auth, query params

## Resources

- [MCP Go Documentation](https://github.com/mark3labs/mcp-go)
- [LoginRadius API Docs](https://www.loginradius.com/developers/)
- [Model Context Protocol Spec](https://modelcontextprotocol.io/)

## Getting Help

If you encounter issues:
1. Check the troubleshooting section above
2. Review Claude Desktop logs
3. Test the API client independently
4. Check LoginRadius API status
