# Product Requirements Document (PRD)

**Project Title:** Capstone: Custom Go LLM Server (Capstone High Performance Go LLM Gateway)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** DevOps, Backend Engineers, and AI Researchers.

## 1. Executive Summary & Objective
This capstone project marks the final project of the 365 AI Projects journey! The objective is to build a high-performance LLM gateway and server written in Go. This gateway will act as a unified proxy that accepts OpenAI-compatible API requests, handles rate-limiting, implements a token-bucket based rate limiter, validates JWTs, and proxies requests to an underlying LLM provider (like OpenAI, Anthropic, or local endpoints). 

## 2. Core Features & Capabilities
- **OpenAI Compatible Endpoint:** Exposes a `/v1/chat/completions` endpoint.
- **JWT Gatekeeper:** Validates incoming requests to ensure they have a valid Bearer token.
- **Token Bucket Rate Limiting:** Implements in-memory IP-based rate limiting to prevent abuse.
- **Reverse Proxy Engine:** Efficiently forwards requests and streams Server-Sent Events (SSE) back to the client.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `net/http/httputil`, `context`, `sync`, `encoding/json`

### 3.1 Required Directory Structure
```text
Capstone_High_Performance_Go_LLM_Gateway/
├── Capstone_High_Performance_Go_LLM_Gateway_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── main.go
├── gateway/
│   ├── proxy.go
│   └── ratelimit.go
└── tests/
    └── ratelimit_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Professional Gateway Tooling with clear installation and testing steps.
- **Commit Strategy:** 
  - `init capstone project structure`
  - `add jwt gatekeeper and rate limiting logic`
  - `implement reverse proxy and tests`

## 5. Security & Edge Cases
- **Security:** Requires robust handling of invalid JWTs without crashing.
- **Edge Cases:** Gracefully handles upstream LLM provider timeouts and connection resets.
