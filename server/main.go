package main

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	socketPath := getEnv("SOCKET_PATH", "/tmp/birdnet-collage.sock")
	backendURL := getEnv("BIRDNET_GO_URL", "http://localhost:8080")
	staticDir := getEnv("STATIC_DIR", ".")
	basicUser := getEnv("BASIC_AUTH_USER", "birdnet")
	basicPass := getEnv("BASIC_AUTH_PASS", "")

	absDir, err := filepath.Abs(staticDir)
	if err != nil {
		log.Fatalf("Invalid STATIC_DIR %q: %v", staticDir, err)
	}

	target, err := url.Parse(backendURL)
	if err != nil {
		log.Fatalf("Invalid BIRDNET_GO_URL %q: %v", backendURL, err)
	}

	// reverse proxy for /api/* to birdnet-go
	proxy := httputil.NewSingleHostReverseProxy(target)
	orig := proxy.Director
	proxy.Director = func(req *http.Request) {
		orig(req)
		req.Host = target.Host
	}

	mux := http.NewServeMux()

	// API proxy
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})

	// Static files
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(absDir, "index.html"))
			return
		}
		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if strings.HasPrefix(clean, "..") {
			http.NotFound(w, r)
			return
		}
		p := filepath.Join(absDir, clean)
		if fi, err := os.Stat(p); err != nil || fi.IsDir() {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	}))

	// Optional basic-auth wrapper
	var handler http.Handler = mux
	if basicPass != "" {
		handler = basicAuth(basicUser, basicPass, mux)
		log.Printf("Basic auth enabled (user: %s)", basicUser)
	}

	// start UDS
	if err := os.Remove(socketPath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: could not remove old socket %s: %v", socketPath, err)
	}
	socketDir := filepath.Dir(socketPath)
	if err := os.MkdirAll(socketDir, 0755); err != nil {
		log.Fatalf("Failed to create socket directory %s: %v", socketDir, err)
	}

	udsListener, err := net.Listen("unix", socketPath)
	if err != nil {
		log.Fatalf("Failed to listen on Unix socket %s: %v", socketPath, err)
	}
	if err := os.Chmod(socketPath, 0666); err != nil {
		log.Fatalf("Failed to chmod socket %s: %v", socketPath, err)
	}

	log.Printf("Serving static files from %s", absDir)
	log.Printf("Proxying /api/* to %s", backendURL)
	log.Printf("Listening on Unix socket: %s", socketPath)

	go func() {
		if err := http.Serve(udsListener, handler); err != nil {
			log.Fatalf("UDS server error: %v", err)
		}
	}()

	// Optional TCP listener (debug / local testing only)
	if tcpAddr := os.Getenv("LISTEN_TCP"); tcpAddr != "" {
		tcpListener, err := net.Listen("tcp", tcpAddr)
		if err != nil {
			log.Fatalf("Failed to listen on TCP %s: %v", tcpAddr, err)
		}
		log.Printf("Debug TCP listener on %s", tcpAddr)
		go func() {
			if err := http.Serve(tcpListener, handler); err != nil {
				log.Fatalf("TCP server error: %v", err)
			}
		}()
	}

	select {}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// basicAuth wraps handler with HTTP Basic Authentication.
func basicAuth(user, pass string, next http.Handler) http.Handler {
	realm := "birdnet collage"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok ||
			subtle.ConstantTimeCompare([]byte(u), []byte(user)) != 1 ||
			subtle.ConstantTimeCompare([]byte(p), []byte(pass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="`+realm+`"`)
			http.Error(w, "401 unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
