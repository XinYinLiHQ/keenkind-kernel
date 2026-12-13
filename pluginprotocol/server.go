package pluginprotocol

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

const maximumMessageBytes = 32 * 1024 * 1024

type Implementation interface {
	Initialize(context.Context, InitializeRequest) (InitializeResult, error)
	Call(context.Context, ToolCallRequest, ProgressReporter) (ToolCallResult, error)
	PlanEffects(context.Context, ToolCallRequest) (PlanEffectsResult, error)
	Shutdown(context.Context) error
}

type ProgressReporter interface {
	Report(progress any)
}

type Server struct {
	implementation Implementation
	writer         io.Writer
	writeMu        sync.Mutex
	activeMu       sync.Mutex
	active         map[string]context.CancelCauseFunc
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Result  any            `json:"result,omitempty"`
	Error   *responseError `json:"error,omitempty"`
}

type responseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

func Serve(input io.Reader, output io.Writer, implementation Implementation) error {
	if implementation == nil {
		return errors.New("plugin implementation is required")
	}
	server := &Server{
		implementation: implementation,
		writer:         output,
		active:         make(map[string]context.CancelCauseFunc),
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), maximumMessageBytes)
	defer server.cancelAll(errors.New("plugin host disconnected"))
	for scanner.Scan() {
		var message request
		if err := decodeStrict(scanner.Bytes(), &message); err != nil {
			server.respondError(nil, -32700, err.Error())
			continue
		}
		if message.JSONRPC != "2.0" || message.Method == "" {
			server.respondError(message.ID, -32600, "invalid JSON-RPC request")
			continue
		}
		server.dispatch(message)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func (server *Server) dispatch(message request) {
	switch message.Method {
	case MethodToolCall:
		server.handleToolCall(message)
	case MethodToolCancel:
		server.handleCancel(message)
	case MethodInitialize:
		var params InitializeRequest
		if !server.decodeParams(message, &params) {
			return
		}
		result, err := server.implementation.Initialize(context.Background(), params)
		server.respondResult(message.ID, result, err)
	case MethodPlanEffects:
		var params ToolCallRequest
		if !server.decodeParams(message, &params) {
			return
		}
		result, err := server.implementation.PlanEffects(context.Background(), params)
		server.respondResult(message.ID, result, err)
	case MethodShutdown:
		err := server.implementation.Shutdown(context.Background())
		server.respondResult(message.ID, map[string]bool{"shutdown": err == nil}, err)
	default:
		server.respondError(message.ID, -32601, "method not found")
	}
}

func (server *Server) handleToolCall(message request) {
	var params ToolCallRequest
	if !server.decodeParams(message, &params) {
		return
	}
	ctx, cancel := context.WithCancelCause(context.Background())
	if !server.addActive(params.ToolCallID, cancel) {
		cancel(nil)
		server.respondError(message.ID, -32001, "tool call is already running")
		return
	}
	go func() {
		defer cancel(nil)
		defer server.removeActive(params.ToolCallID)
		result, err := server.implementation.Call(ctx, params, progressReporter{server: server, toolCallID: params.ToolCallID})
		server.respondResult(message.ID, result, err)
	}()
}

func (server *Server) handleCancel(message request) {
	var params ToolCancelRequest
	if !server.decodeParams(message, &params) {
		return
	}
	server.activeMu.Lock()
	cancel := server.active[params.ToolCallID]
	server.activeMu.Unlock()
	if cancel != nil {
		reason := errors.New(params.Reason)
		if params.Reason == "" {
			reason = errors.New("tool call cancelled")
		}
		cancel(reason)
	}
	server.respondResult(message.ID, ToolCancelResult{ToolCallID: params.ToolCallID, Cancelled: cancel != nil}, nil)
}

func (server *Server) decodeParams(message request, target any) bool {
	content := message.Params
	if len(content) == 0 {
		content = []byte("{}")
	}
	if err := decodeStrict(content, target); err != nil {
		server.respondError(message.ID, -32602, err.Error())
		return false
	}
	return true
}

func (server *Server) respondResult(id any, result any, err error) {
	if err != nil {
		server.respondError(id, -32000, err.Error())
		return
	}
	server.write(response{JSONRPC: "2.0", ID: id, Result: result})
}

func (server *Server) respondError(id any, code int, message string) {
	server.write(response{JSONRPC: "2.0", ID: id, Error: &responseError{Code: code, Message: message}})
}

func (server *Server) notify(method string, params any) {
	server.write(notification{JSONRPC: "2.0", Method: method, Params: params})
}

func (server *Server) write(value any) {
	server.writeMu.Lock()
	defer server.writeMu.Unlock()
	_ = json.NewEncoder(server.writer).Encode(value)
}

func (server *Server) addActive(toolCallID string, cancel context.CancelCauseFunc) bool {
	server.activeMu.Lock()
	defer server.activeMu.Unlock()
	if toolCallID == "" || server.active[toolCallID] != nil {
		return false
	}
	server.active[toolCallID] = cancel
	return true
}

func (server *Server) removeActive(toolCallID string) {
	server.activeMu.Lock()
	delete(server.active, toolCallID)
	server.activeMu.Unlock()
}

func (server *Server) cancelAll(reason error) {
	server.activeMu.Lock()
	cancellations := make([]context.CancelCauseFunc, 0, len(server.active))
	for _, cancel := range server.active {
		cancellations = append(cancellations, cancel)
	}
	server.activeMu.Unlock()
	for _, cancel := range cancellations {
		cancel(reason)
	}
}

type progressReporter struct {
	server     *Server
	toolCallID string
}

func (reporter progressReporter) Report(progress any) {
	reporter.server.notify(EventToolProgress, ToolProgress{ToolCallID: reporter.toolCallID, Progress: progress})
}

func decodeStrict(content []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("invalid trailing JSON data")
	}
	return nil
}
