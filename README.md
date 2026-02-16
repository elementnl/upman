# upman — Dead Simple Uptime Monitor

A single-binary uptime monitor written in Go. No dependencies, no complex setup. Just download, configure, and run.

## Features

- **Single binary** - No runtime dependencies, everything embedded
- **Embedded SQLite** - No external database required
- **Built-in dashboard** - Clean web interface included
- **HTTP & TCP checks** - Monitor websites and TCP ports
- **Alert integrations** - Discord, Slack, email, and custom webhooks
- **Simple configuration** - YAML-based config with sensible defaults
- **Lightweight** - Memory footprint under 50MB

## Quick Start

1. Download the binary for your platform from releases

2. Create a `config.yaml` file:

```yaml
checks:
  - name: My Website
    url: https://example.com

alerts:
  - type: webhook
    url: https://discord.com/api/webhooks/YOUR_WEBHOOK_URL
```

3. Run upman:

```bash
./upman
```

4. Open http://localhost:8080 in your browser

## Configuration

See [config.yaml.example](config.yaml.example) for a full configuration example.

### Minimal Configuration

```yaml
checks:
  - name: My Website
    url: https://example.com

alerts:
  - type: webhook
    url: https://discord.com/api/webhooks/xxx/yyy
```

### Full Configuration Options

```yaml
checks:
  - name: string              # Required. Display name
    url: string               # Required for HTTP checks
    type: http | tcp          # Optional. Default: http
    host: string              # Required for TCP checks (hostname:port)
    interval: duration        # Optional. Default: 1m
    timeout: duration         # Optional. Default: 10s
    method: string            # Optional. Default: GET
    headers:                  # Optional. HTTP headers
      Header-Name: value
    body: string              # Optional. Request body
    expect:                   # Optional. Validation rules
      status: int             # Expected status code
      body_contains: string   # Body must contain this
      body_matches: string    # Body must match regex
    tags:                     # Optional. For filtering
      - production

alerts:
  - type: webhook | email     # Required
    url: string               # Webhook URL
    after: int                # Optional. Default: 1
    # Email-specific:
    smtp_host: string
    smtp_port: int
    from: string
    to: [string]

server:
  port: int                   # Optional. Default: 8080
  host: string                # Optional. Default: 0.0.0.0
  auth: string                # Optional. "username:password"
  public_page: bool           # Optional. Default: false

storage:
  path: string                # Optional. Default: upman.db
  retention: duration         # Optional. Default: 30d

log:
  level: debug|info|warn|error # Optional. Default: info
  format: text|json            # Optional. Default: text
```

## Commands

```bash
# Run the monitor (default)
upman

# Validate configuration
upman validate

# Print current status
upman status

# Run a single check
upman check my-website

# Print version
upman version
```

## Building from Source

```bash
# Build
make build

# Run tests
make test

# Build for all platforms
make release
```

## Docker

```bash
# Build image
docker build -t upman .

# Run
docker run -v $(pwd)/config.yaml:/config.yaml -p 8080:8080 upman
```

## API Endpoints

- `GET /api/status` - Current status of all checks
- `GET /api/checks/{name}` - Detailed check history
- `GET /api/incidents` - Recent incidents
- `GET /health` - Health check for upman itself

## Alert Integrations

### Discord

Auto-detected when URL contains `discord.com/api/webhooks`

### Slack

Auto-detected when URL contains `hooks.slack.com`

### Email

```yaml
alerts:
  - type: email
    smtp_host: smtp.gmail.com
    smtp_port: 587
    username: your-email@gmail.com
    password: your-app-password
    from: your-email@gmail.com
    to:
      - recipient@example.com
```

### Custom Webhooks

```yaml
alerts:
  - type: webhook
    url: https://your-webhook.com
    template: |
      {
        "alert": "{{ .Type }}",
        "service": "{{ .CheckName }}",
        "error": "{{ .Error }}"
      }
```

## License

MIT License - see LICENSE file for details
