package xrpl

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// DefaultWSURL is the Post Fiat testnet WebSocket endpoint.
	DefaultWSURL = "wss://ws.testnet.postfiat.org"

	// Timeouts.
	writeTimeout = 10 * time.Second
	readTimeout  = 60 * time.Second
	pingInterval = 30 * time.Second
)

// Client manages a WebSocket connection to an XRPL node.
type Client struct {
	url  string
	conn *websocket.Conn
	mu   sync.Mutex
	done chan struct{}
	seq  int
}

// NewClient creates a new XRPL WebSocket client.
func NewClient(url string) *Client {
	if url == "" {
		url = DefaultWSURL
	}
	return &Client{
		url:  url,
		done: make(chan struct{}),
	}
}

// Connect establishes the WebSocket connection.
func (c *Client) Connect() error {
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 15 * time.Second

	conn, _, err := dialer.Dial(c.url, nil)
	if err != nil {
		return fmt.Errorf("websocket dial failed: %w", err)
	}
	c.conn = conn

	// Set up ping/pong to keep the connection alive.
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(readTimeout))
	})

	return nil
}

// Close shuts down the WebSocket connection.
func (c *Client) Close() error {
	close(c.done)
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// nextID returns an incrementing request ID.
func (c *Client) nextID() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	return c.seq
}

// sendJSON sends a JSON message over the WebSocket.
func (c *Client) sendJSON(v interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return c.conn.WriteJSON(v)
}

// readJSON reads a JSON message from the WebSocket.
func (c *Client) readJSON(v interface{}) error {
	if err := c.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return err
	}
	return c.conn.ReadJSON(v)
}

// Subscribe subscribes to transactions for the given accounts.
func (c *Client) Subscribe(accounts []string) error {
	req := SubscribeRequest{
		ID:       c.nextID(),
		Command:  "subscribe",
		Accounts: accounts,
	}
	return c.sendJSON(req)
}

// GetTransaction fetches a single transaction by hash.
func (c *Client) GetTransaction(hash string) (*WSResponse, error) {
	req := TxRequest{
		ID:          c.nextID(),
		Command:     "tx",
		Transaction: hash,
		Binary:      false,
	}
	if err := c.sendJSON(req); err != nil {
		return nil, fmt.Errorf("failed to send tx request: %w", err)
	}

	var resp WSResponse
	if err := c.readJSON(&resp); err != nil {
		return nil, fmt.Errorf("failed to read tx response: %w", err)
	}

	if resp.Error != "" {
		return nil, fmt.Errorf("XRPL error: %s — %s", resp.Error, resp.ErrorMessage)
	}

	return &resp, nil
}

// GetAccountTransactions fetches recent transactions for an account.
func (c *Client) GetAccountTransactions(account string, limit int) (*WSResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	req := AccountTxRequest{
		ID:      c.nextID(),
		Command: "account_tx",
		Account: account,
		Limit:   limit,
	}
	if err := c.sendJSON(req); err != nil {
		return nil, fmt.Errorf("failed to send account_tx request: %w", err)
	}

	var resp WSResponse
	if err := c.readJSON(&resp); err != nil {
		return nil, fmt.Errorf("failed to read account_tx response: %w", err)
	}

	if resp.Error != "" {
		return nil, fmt.Errorf("XRPL error: %s — %s", resp.Error, resp.ErrorMessage)
	}

	return &resp, nil
}

// ReadMessages reads WebSocket messages and sends them to the provided channel.
// It blocks until the connection is closed or an error occurs.
func (c *Client) ReadMessages(ch chan<- json.RawMessage) error {
	for {
		select {
		case <-c.done:
			return nil
		default:
		}

		if err := c.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			return err
		}

		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			select {
			case <-c.done:
				return nil
			default:
				return fmt.Errorf("read error: %w", err)
			}
		}

		ch <- json.RawMessage(msg)
	}
}

// StartPing sends periodic pings to keep the connection alive.
func (c *Client) StartPing() {
	ticker := time.NewTicker(pingInterval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-c.done:
				return
			case <-ticker.C:
				c.mu.Lock()
				_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
				err := c.conn.WriteMessage(websocket.PingMessage, nil)
				c.mu.Unlock()
				if err != nil {
					return
				}
			}
		}
	}()
}
