package redix

import "github.com/redis/go-redis/v9"

// Router directs Redis commands to the appropriate client based on
// whether the command is a read or write operation.
type Router struct {
	readClient  redis.UniversalClient
	writeClient redis.UniversalClient
}

// NewRouter creates a Router with separate read and write clients.
// If readClient is nil, all commands are routed to the writeClient.
func NewRouter(writeClient, readClient redis.UniversalClient) *Router {
	if readClient == nil {
		readClient = writeClient
	}
	return &Router{
		readClient:  readClient,
		writeClient: writeClient,
	}
}

// Route returns the appropriate client for the given command.
// Read commands are routed to the read client, write commands to the write client.
func (r *Router) Route(cmd string) redis.UniversalClient {
	if IsReadCommand(cmd) {
		return r.readClient
	}
	return r.writeClient
}

// ReadClient returns the underlying read client.
func (r *Router) ReadClient() redis.UniversalClient {
	return r.readClient
}

// WriteClient returns the underlying write client.
func (r *Router) WriteClient() redis.UniversalClient {
	return r.writeClient
}

// Close closes both the read and write clients.
// If they are the same client, it is closed only once.
func (r *Router) Close() error {
	writeErr := r.writeClient.Close()

	// Only close read client if it's a different instance
	if r.readClient != r.writeClient {
		if err := r.readClient.Close(); err != nil {
			return err
		}
	}

	return writeErr
}
