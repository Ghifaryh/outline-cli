# outline-cli

CLI wrapper for the [Outline](https://www.getoutline.com/) wiki/docs API. Used by [agent-discord-harness](https://github.com/Ghifaryh/agent-discord-harness).

## Build

```bash
go build -o outline-cli .
```

## Usage

```bash
# List documents
outline-cli doc list [--limit 25] [--collection-id "..."]

# Create a document
outline-cli doc create --title "Title" --body "Markdown content" [--collection-id "..."]

# Get a document
outline-cli doc get --id "<document-id>"

# Update a document
outline-cli doc update --id "<document-id>" --body "Updated content" [--title "New Title"]
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `OUTLINE_URL` | Base URL of your Outline instance |
| `OUTLINE_API_KEY` | Outline API authentication token |

## Output

All output is JSON to stdout. Errors are JSON to stderr with an `"error"` key.
