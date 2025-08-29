package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Proxy represents a WebSocket proxy that can manage multiple client connections.
type Proxy struct {
	mu           sync.Mutex
	connections  map[*websocket.Conn]struct{} // Set of active client connections
	targetURL    string
	upgrader     websocket.Upgrader
	dialer       websocket.Dialer
	shutdownOnce sync.Once
}

// NewProxy creates and initializes a new Proxy instance.
func NewProxy(targetURL string) *Proxy {
	return &Proxy{
		connections: make(map[*websocket.Conn]struct{}),
		targetURL:   targetURL,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins
			},
		},
		dialer: websocket.Dialer{
			HandshakeTimeout: 45 * time.Second,
		},
	}
}

// serveWs handles incoming WebSocket connections, upgrades them, and proxies traffic.
func (p *Proxy) serveWs(w http.ResponseWriter, r *http.Request) {
	// Upgrade the HTTP request to a WebSocket connection for the client.
	clientConn, err := p.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade client connection: %v", err)
		return
	}
	defer clientConn.Close()

	// Add the new client connection to the proxy's map.
	p.mu.Lock()
	p.connections[clientConn] = struct{}{}
	p.mu.Unlock()

	log.Printf("New client connected from %s. Active connections: %d", clientConn.RemoteAddr(), len(p.connections))

	// Connect to the target WebSocket server.
	targetConn, _, err := p.dialer.Dial(p.targetURL, nil)
	if err != nil {
		log.Printf("Failed to dial target WebSocket server %s: %v", p.targetURL, err)
		// Remove the client connection on failure
		p.removeConnection(clientConn)
		return
	}
	defer targetConn.Close()

	// Use a WaitGroup to ensure all goroutines complete before returning.
	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine 1: Read from client and write to target
	go func() {
		defer wg.Done()
		defer log.Println("Client-to-target proxy goroutine finished.")
		defer targetConn.Close()
		defer p.removeConnection(clientConn)

		for {
			mt, message, err := clientConn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("Client disconnected normally from %s", clientConn.RemoteAddr())
				} else {
					log.Printf("Error reading from client: %v", err)
				}
				return // Exit the loop on error
			}

			// Write message to the target server
			if err := targetConn.WriteMessage(mt, message); err != nil {
				log.Printf("Error writing to target: %v", err)
				return // Exit the loop on error
			}
		}
	}()

	// Goroutine 2: Read from target and write to client
	go func() {
		defer wg.Done()
		defer log.Println("Target-to-client proxy goroutine finished.")
		defer clientConn.Close()
		defer p.removeConnection(clientConn)

		for {
			mt, message, err := targetConn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("Target connection closed normally.")
				} else {
					log.Printf("Error reading from target: %v", err)
				}
				return // Exit the loop on error
			}

			// Write message back to the client
			if err := clientConn.WriteMessage(mt, message); err != nil {
				log.Printf("Error writing to client: %v", err)
				return // Exit the loop on error
			}
		}
	}()

	// Wait for both goroutines to finish.
	wg.Wait()

	log.Printf("Connection from %s closed. Active connections: %d", clientConn.RemoteAddr(), len(p.connections))
}

// removeConnection safely removes a connection from the map.
func (p *Proxy) removeConnection(conn *websocket.Conn) {
	p.mu.Lock()
	delete(p.connections, conn)
	p.mu.Unlock()
}

// disconnectAll handles the management endpoint to close all active connections.
func (p *Proxy) disconnectAll(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request to disconnect all clients.")

	p.mu.Lock()
	defer p.mu.Unlock()

	// Close each connection and collect errors.
	for conn := range p.connections {
		if err := conn.Close(); err != nil {
			log.Printf("Error closing connection %s: %v", conn.RemoteAddr(), err)
		}
	}
	// Clear the map of connections.
	p.connections = make(map[*websocket.Conn]struct{})

	log.Printf("All %d active connections have been forcefully closed.", len(p.connections))

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "All connections have been disconnected.")
}

func main() {
	listenAddr := os.Args[1]
	targetURL := os.Args[2]

	proxy := NewProxy(targetURL)

	// Set up HTTP routes.
	http.HandleFunc("/ws", proxy.serveWs)
	http.HandleFunc("/manage/disconnect-all", proxy.disconnectAll)

	log.Printf("Starting WebSocket proxy server on %s", listenAddr)
	log.Printf("Proxying WebSocket traffic to target: %s", targetURL)
	log.Printf("Management endpoint is at http://%s/manage/disconnect-all", listenAddr)

	// Start the HTTP server.
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
