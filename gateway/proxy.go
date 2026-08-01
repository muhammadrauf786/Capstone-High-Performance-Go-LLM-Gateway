package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// ProxyServer handles the reverse proxying and authentication.
type ProxyServer struct {
	TargetURL *url.URL
	Proxy     *httputil.ReverseProxy
	Limiter   *IPRateLimiter
	AuthToken string
}

// NewProxyServer creates a new proxy server.
func NewProxyServer(target string, limiter *IPRateLimiter, authToken string) (*ProxyServer, error) {
	parsedURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(parsedURL)

	// Ensure Host header is correctly set to upstream
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = parsedURL.Host
	}

	return &ProxyServer{
		TargetURL: parsedURL,
		Proxy:     proxy,
		Limiter:   limiter,
		AuthToken: authToken,
	}, nil
}

func (p *ProxyServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. IP Rate Limiting
	ip := strings.Split(r.RemoteAddr, ":")[0]
	limiter := p.Limiter.GetLimiter(ip)
	if !limiter.Allow() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{"error": "Too Many Requests"})
		return
	}

	// 2. JWT / Bearer Token Authentication
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Missing or invalid Authorization header"})
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token != p.AuthToken {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid token"})
		return
	}

	// 3. Proxy the request
	p.Proxy.ServeHTTP(w, r)
}
