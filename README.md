# vwsproxy

A lightweight WebSocket proxy server written in Go that forwards WebSocket traffic between clients and target servers.

## Features

- **WebSocket Proxying**: Seamlessly forwards WebSocket traffic between clients and target servers
- **Connection Management**: Tracks and manages multiple concurrent client connections
- **Management API**: Provides HTTP endpoint to disconnect all active connections
- **Cross-Origin Support**: Allows connections from all origins
- **Concurrent Processing**: Handles multiple connections simultaneously with goroutines
- **Error Handling**: Robust error handling and logging for connection issues

## Installation

### Prerequisites

- Go 1.25.0 or later

### Build from Source

```bash
git clone https://github.com/vogo/vwsproxy.git
cd vwsproxy
go mod download
go build -o vwsproxy main.go
```

## Usage

### Basic Usage

```bash
./vwsproxy <listen_address> <target_websocket_url>
```

### Examples

```bash
# Listen on port 8080 and proxy to a WebSocket server
./vwsproxy :8080 ws://localhost:9000/ws

# Listen on specific interface and proxy to secure WebSocket
./vwsproxy 127.0.0.1:8080 wss://api.example.com/websocket

# Proxy to external WebSocket service
./vwsproxy :3000 wss://echo.websocket.org
```

### Endpoints

- **WebSocket Endpoint**: `ws://localhost:<port>/ws`
  - Main WebSocket proxy endpoint for client connections

- **Management Endpoint**: `http://localhost:<port>/manage/disconnect-all`
  - HTTP POST endpoint to forcefully disconnect all active connections

## Configuration

The proxy uses the following default settings:

- **Read Buffer Size**: 1024 bytes
- **Write Buffer Size**: 1024 bytes
- **Handshake Timeout**: 45 seconds
- **Cross-Origin Policy**: Allow all origins

## Architecture

The proxy operates with the following components:

1. **Client Connection Handler**: Upgrades HTTP requests to WebSocket connections
2. **Target Connection**: Establishes connection to the target WebSocket server
3. **Bidirectional Proxy**: Two goroutines handle message forwarding:
   - Client → Target: Forwards messages from client to target server
   - Target → Client: Forwards messages from target server back to client
4. **Connection Manager**: Tracks active connections and handles cleanup

## Dependencies

- [gorilla/websocket](https://github.com/gorilla/websocket) v1.5.3 - WebSocket implementation

## Logging

The proxy provides detailed logging for:

- New client connections with connection count
- Connection errors and failures
- Normal connection closures
- Management operations (disconnect all)
- Proxy goroutine lifecycle events

## Error Handling

- Graceful handling of client disconnections
- Automatic cleanup of failed connections
- Proper resource cleanup with deferred operations
- Detailed error logging for debugging

## Use Cases

- **Development**: Proxy WebSocket connections during local development
- **Load Balancing**: Route WebSocket traffic through a proxy layer
- **Protocol Translation**: Bridge between different WebSocket implementations
- **Monitoring**: Add logging and metrics to WebSocket traffic
- **Security**: Add authentication or filtering layers

## License

This project is part of the [vogo](https://github.com/vogo) organization.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.