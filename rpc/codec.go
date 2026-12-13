package rpc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

const maxIncomingMessageBytes = 128 * 1024 * 1024

type ID any

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      ID              `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      ID     `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

type Event struct {
	Type      string `json:"type"`
	Payload   any    `json:"payload,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

type Codec struct {
	reader *bufio.Scanner
	writer io.Writer
	mu     sync.Mutex
}

func NewCodec(input io.Reader, output io.Writer) *Codec {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), maxIncomingMessageBytes)
	return &Codec{
		reader: scanner,
		writer: output,
	}
}

func (c *Codec) Read() (Request, bool, error) {
	if !c.reader.Scan() {
		if err := c.reader.Err(); err != nil {
			return Request{}, false, err
		}
		return Request{}, false, nil
	}
	var req Request
	if err := json.Unmarshal(c.reader.Bytes(), &req); err != nil {
		return Request{}, true, err
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return Request{}, true, fmt.Errorf("invalid JSON-RPC request")
	}
	return req, true, nil
}

func (c *Codec) Respond(id ID, result any) {
	c.write(Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func (c *Codec) RespondError(id ID, code int, message string, data any) {
	c.write(Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	})
}

func (c *Codec) Emit(eventType string, payload any) {
	c.write(Event{
		Type:      eventType,
		Payload:   payload,
		Timestamp: time.Now().UnixMilli(),
	})
}

func (c *Codec) write(value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := json.NewEncoder(c.writer).Encode(value); err != nil {
		fmt.Fprintf(os.Stderr, "rpc: failed to send outgoing message: %v\n", err)
	}
}
