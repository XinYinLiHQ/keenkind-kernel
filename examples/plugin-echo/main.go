package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/XinYinLiHQ/keenkind-kernel/pluginprotocol"
)

type echoPlugin struct{}

func (echoPlugin) Initialize(
	_ context.Context,
	request pluginprotocol.InitializeRequest,
) (pluginprotocol.InitializeResult, error) {
	return pluginprotocol.InitializeResult{
		ProtocolVersion: pluginprotocol.Version,
		Plugin:          request.Plugin,
		Tools: []pluginprotocol.ToolDescriptor{{
			Name:        "example.echo",
			Version:     "1.0.0",
			Title:       "Echo",
			Description: "Return the supplied text.",
			FileEffects: "none",
			Risk:        []pluginprotocol.Risk{pluginprotocol.RiskState},
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"text"},
				"properties": map[string]any{
					"text": map[string]any{"type": "string"},
				},
			},
			Interaction:     "none",
			Modes:           []string{"agent"},
			RequiresProject: false,
			SupportsCancel:  true,
		}},
	}, nil
}

func (echoPlugin) Call(
	_ context.Context,
	request pluginprotocol.ToolCallRequest,
	progress pluginprotocol.ProgressReporter,
) (pluginprotocol.ToolCallResult, error) {
	var input struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return pluginprotocol.ToolCallResult{}, err
	}
	progress.Report(map[string]any{"stage": "echo"})
	return pluginprotocol.ToolCallResult{
		Output: map[string]any{"text": input.Text},
		Status: "completed",
	}, nil
}

func (echoPlugin) PlanEffects(
	_ context.Context,
	request pluginprotocol.ToolCallRequest,
) (pluginprotocol.PlanEffectsResult, error) {
	return pluginprotocol.PlanEffectsResult{
		ToolCallID:  request.ToolCallID,
		ToolName:    request.ToolName,
		FileEffects: []pluginprotocol.FileEffect{},
	}, nil
}

func (echoPlugin) Shutdown(context.Context) error { return nil }

func main() {
	if err := pluginprotocol.Serve(os.Stdin, os.Stdout, echoPlugin{}); err != nil {
		log.Fatal(err)
	}
}
