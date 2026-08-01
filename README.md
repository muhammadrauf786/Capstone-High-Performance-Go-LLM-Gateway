# Capstone High Performance Go LLM Gateway

A robust, high-performance Go-based gateway that proxies LLM requests to upstream providers (like OpenAI). It features IP-based token bucket rate limiting and basic JWT validation.

## Features
- **Rate Limiting:** Token-bucket IP rate limit to prevent abuse.
- **JWT Authentication:** Ensures requests possess a valid Bearer token.
- **Reverse Proxy:** Efficiently proxies requests to the target LLM API, supporting streaming.

## Getting Started

### Prerequisites
- Go 1.20+

### Setup
1. Clone the repository and navigate to this folder.
2. Run tests:
   ```bash
   go test ./tests
   ```
3. Run the server:
   ```bash
   go run main.go
   ```

### Usage
Send a request with a Bearer token:
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer my-secret-token" \
  -H "Content-Type: application/json" \
  -d '{"model": "gpt-3.5-turbo", "messages": [{"role": "user", "content": "Hello!"}]}'
```

## Disclaimer
This project is for educational purposes. Ensure you comply with upstream provider API terms.
