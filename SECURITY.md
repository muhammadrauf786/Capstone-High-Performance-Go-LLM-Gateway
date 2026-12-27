# Security Policy

## Supported version

Only the latest code on the `main` branch is supported. This is a learning project and is not presented as production ready.

## Reporting a vulnerability

Do not open a public issue containing a real token, provider key, exploit details for a live deployment, or private user data. Use the contact route on https://muhammadrauf.com/ and include the affected file, impact, and a safe reproduction using placeholder credentials.

## Known security limitations

- Authentication is a static bearer token comparison, not JWT validation.
- The current proxy forwards the incoming Authorization header upstream.
- Upstream URL and token are set in `main.go`; real secrets must not be committed.
- There is no TLS termination, body size limit, or upstream timeout configuration in this repo.
