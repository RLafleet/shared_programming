# URL Resolver

A simple Go HTTP server that redirects short URLs to their corresponding long URLs based on a JSON mapping.

## Features

- HTTP server that listens on port 8080
- JSON mapping of short URLs to long URLs
- Fallback handling for undefined short URLs with helpful error message
- Bonus: Reading URL mappings from a JSON file specified via command-line flag
- Logging of requests for debugging purposes

## Prerequisites

- Go 1.16 or later installed (in WSL if using Windows)

## Usage

To run with default URLs:
```bash
go run main.go
```

To run with a custom JSON file:
```bash
go run main.go -f "path/to/your/shorten_urls.json"
```

To build the application:
```bash
go build -o urlresolver
```

## Default URLs

- `/go-http` -> https://golang.org/pkg/net/http/
- `/go-gophers` -> https://github.com/shalakhin/gophericons/blob/master/preview.jpg

## Custom JSON Format

Create a JSON file with the following structure:

```json
{
	"paths": {
		"/short-url": "https://example.com/very/long/url",
		"/another": "https://another-example.com"
	}
}
```

## Windows Users

If you're on Windows, you can use the provided batch files:
- `run.bat` - Runs the application
- `build.bat` - Builds the application
- `install-go.bat` - Installs Go in WSL (requires sudo password)

Note: The application is designed to run in WSL on Windows systems.