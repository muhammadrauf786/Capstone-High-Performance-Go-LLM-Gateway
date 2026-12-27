# Capstone High Performance Go LLM Gateway: OpenAI Compatible Reverse Proxy

A small Go reverse proxy for one OpenAI compatible chat completions endpoint, with per IP token bucket rate limiting and a static bearer token check. It is a learning and capstone project, not a production gateway.

Full guide: [Go LLM Gateway with Token Bucket Rate Limiting](https://muhammadrauf.com/go-llm-gateway-token-bucket-rate-limiter/)

## Features

- One route: `POST /v1/chat/completions` on port `8080`, registered in `main.go`.
- Reverse proxy built on Go standard library `net/http/httputil.NewSingleHostReverseProxy`.
- Per IP token bucket in `gateway/ratelimit.go`: capacity 5, one token refills every 200 milliseconds in the default `main.go` wiring.
- Bearer token check in `gateway/proxy.go` before proxying. This is a static shared token comparison, not JWT signature validation.
- JSON errors from the gateway itself: `429` for rate limit, `401` for a missing or malformed Authorization header, and `403` for a wrong token.
- No third party dependencies. `go.mod` declares Go 1.20 and module `github.com/ShahzadSial/llm-gateway`.
- Unit tests for the token bucket and per IP limiter in `tests/ratelimit_test.go`.

## How a request flows

1. `ServeHTTP` reads the client address from `RemoteAddr` and gets that IP bucket.
2. If the bucket is empty, the gateway returns `429` with `{"error":"Too Many Requests"}`.
3. If the Authorization header is missing or does not start with `Bearer `, it returns `401`.
4. If the token does not equal the configured token, it returns `403`.
5. Otherwise the standard library reverse proxy forwards the request to the upstream and sets the upstream Host header.

Rate limiting runs before authentication, so unauthenticated requests also consume tokens from their IP bucket.

## Installation

Prerequisite: Go 1.20 or newer.

```bash
git clone https://github.com/muhammadrauf786/Capstone-High-Performance-Go-LLM-Gateway.git
cd Capstone-High-Performance-Go-LLM-Gateway
go test ./tests
go run main.go
```

The server listens on `:8080` and logs the upstream URL at startup.

## Usage

The default code points at `https://api.openai.com` and uses a placeholder token value in `main.go`. Change both values in code before any real use, and do not commit a real secret.

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer YOUR_GATEWAY_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-3.5-turbo","messages":[{"role":"user","content":"Hello!"}]}'
```

Important: the current proxy forwards the incoming Authorization header upstream. That means the gateway token is also sent to the provider, so this default wiring will not authenticate correctly against OpenAI unless you change the code to replace the header with a provider key stored outside source control. Treat the current version as a local learning scaffold until that separation is implemented.

## Configuration

There are no environment variables in the current code. These values are set in `main.go`:

| Setting | Current value | Meaning |
|---|---|---|
| `upstreamURL` | `https://api.openai.com` | Provider base URL |
| `authToken` | placeholder in source | Static bearer token clients must send |
| Bucket capacity | `5` | Burst size per IP |
| Refill interval | `time.Second/5` | One token every 200 milliseconds |
| Port | `:8080` | Listen address |

## Testing

```bash
go test ./tests
```

The tests cover consuming a bucket of 3, rejection on the fourth immediate request, refill after 150 milliseconds with a 100 millisecond interval, and separate buckets for two IP addresses. There are no proxy handler tests yet.

## Limitations

- Static token only. No JWT parsing, expiry, issuer, audience, scopes, per user keys, or key rotation.
- The Authorization header is forwarded upstream, so gateway and provider credentials are not separated yet.
- Upstream and token are hardcoded in `main.go`. Move them to environment variables or a secret manager before deployment.
- Client IP parsing splits `RemoteAddr` on the first colon, which is not correct for IPv6 and does not handle trusted proxy headers such as X-Forwarded-For.
- Limiter state is in memory in one process. It resets on restart, is not shared across instances, and old IP entries are never cleaned up.
- No request body size limit, upstream timeout configuration, retry, circuit breaker, metrics, structured logging, model allowlist, or cost accounting.
- Only `/v1/chat/completions` is registered. Other OpenAI compatible routes are not exposed by `main.go`.
- Streaming depends on the standard library reverse proxy behavior. There is no explicit SSE flush, idle timeout, or streaming test in this repo.
- No benchmark is included, so high performance in the project name is a design goal, not a measured claim.

## Project structure

```text
main.go                  server wiring, upstream, token, limiter, route
gateway/proxy.go         rate limit, bearer check, reverse proxy
gateway/ratelimit.go     token bucket and per IP limiter map
tests/ratelimit_test.go  token bucket and IP limiter tests
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security reports: see [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE). The existing license file names Shahzad Sial as copyright holder, and the Go module path also uses ShahzadSial. That attribution is kept as found.

Maintainer: Muhammad Rauf, [AI Solutions](https://muhammadrauf.com/ai-solutions/).
