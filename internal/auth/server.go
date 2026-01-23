package auth

import (
	"context"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

var (
	server     *http.Server
	serverMu   sync.Mutex
	serverDone chan struct{}
)

// StartCallbackServer starts a local HTTP server to handle the OAuth2 callback
func StartCallbackServer(codeChan chan<- string, errChan chan<- error, addr string) error {
	serverMu.Lock()
	defer serverMu.Unlock()

	// Check if server is already running
	if server != nil {
		return fmt.Errorf("server already running")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errorMsg := r.URL.Query().Get("error")
			if errorMsg == "" {
				errorMsg = "unknown error"
			}
			errChan <- fmt.Errorf("authorization failed: %s", errorMsg)
			sendResponse(w, "Authorization failed. You can close this window.", false)
			return
		}

		// Send the code to the channel
		codeChan <- code
		sendResponse(w, "Authorization successful! You can close this window.", true)
	})

	// Create listener to get the actual port
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to create listener: %w", err)
	}

	serverDone = make(chan struct{})
	server = &http.Server{
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		defer close(serverDone)
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("server error: %w", err)
		}
	}()

	return nil
}

// ShutdownCallbackServer shuts down the callback server
func ShutdownCallbackServer() {
	serverMu.Lock()
	defer serverMu.Unlock()

	if server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		server = nil

		// Wait for server to fully stop
		if serverDone != nil {
			<-serverDone
			serverDone = nil
		}
	}
}

// sendResponse sends an HTML response to the browser
func sendResponse(w http.ResponseWriter, message string, success bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	title := "Authorization"
	iconColor := "#f44336"
	iconSVG := `<svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
		<circle cx="12" cy="12" r="10"/>
		<line x1="15" y1="9" x2="9" y2="15"/>
		<line x1="9" y1="9" x2="15" y2="15"/>
	</svg>`

	if success {
		title = "Authorization Successful"
		iconColor = "#4caf50"
		iconSVG = `<svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
			<polyline points="20 6 9 17 4 12"/>
		</svg>`
		w.WriteHeader(http.StatusOK)
	} else {
		title = "Authorization Failed"
		w.WriteHeader(http.StatusBadRequest)
	}

	html := `<!DOCTYPE html>
<html>
<head>
	<title>` + title + `</title>
	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
			display: flex;
			justify-content: center;
			align-items: center;
			height: 100vh;
			margin: 0;
			background-color: #f5f5f5;
		}
		.container {
			text-align: center;
			padding: 40px;
			background: white;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0,0,0,0.1);
			max-width: 400px;
		}
		.icon {
			margin-bottom: 20px;
			color: ` + iconColor + `;
		}
		h1 {
			margin: 0 0 10px 0;
			color: #333;
		}
		p {
			margin: 0;
			color: #666;
		}
	</style>
</head>
<body>
	<div class="container">
		<div class="icon">` + iconSVG + `</div>
		<h1>` + title + `</h1>
		<p>` + html.EscapeString(message) + `</p>
	</div>
</body>
</html>`

	w.Write([]byte(html))
	log.Printf("Sent response: %s", message)
}
