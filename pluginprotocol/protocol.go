package pluginprotocol

import "encoding/json"

const Version = 1

const (
	MethodInitialize  = "plugin.initialize"
	MethodShutdown    = "plugin.shutdown"
	MethodToolCall    = "tool.call"
	MethodToolCancel  = "tool.cancel"
	MethodPlanEffects = "tool.planEffects"
	EventToolProgress = "tool.progress"
)

type Risk string

const (
	RiskRead    Risk = "read"
	RiskWrite   Risk = "write"
	RiskExecute Risk = "execute"
	RiskNetwork Risk = "network"
	RiskProcess Risk = "process"
	RiskPTY     Risk = "pty"
	RiskState   Risk = "state"
)

type Manifest struct {
	SchemaVersion int           `json:"schemaVersion"`
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Version       string        `json:"version"`
	Description   string        `json:"description,omitempty"`
	Runtime       Runtime       `json:"runtime"`
	Permissions   []Risk        `json:"permissions"`
	Resources     Resources     `json:"resources,omitempty"`
	Compatibility Compatibility `json:"compatibility,omitempty"`
}

type Resources struct {
	Skills []string `json:"skills,omitempty"`
}

type Runtime struct {
	Type     string            `json:"type"`
	Command  string            `json:"command,omitempty"`
	Commands map[string]string `json:"commands,omitempty"`
	Args     []string          `json:"args,omitempty"`
}

type Compatibility struct {
	Ecosystem string `json:"ecosystem,omitempty"`
	Package   string `json:"package,omitempty"`
}

type InitializeRequest struct {
	ProtocolVersion    int            `json:"protocolVersion"`
	Host               HostInfo       `json:"host"`
	Plugin             PluginIdentity `json:"plugin"`
	GrantedPermissions []Risk         `json:"grantedPermissions"`
}

type HostInfo struct {
	Name     string `json:"name"`
	Version  string `json:"version,omitempty"`
	Platform string `json:"platform"`
	Arch     string `json:"arch"`
}

type PluginIdentity struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InitializeResult struct {
	ProtocolVersion int              `json:"protocolVersion"`
	Plugin          PluginIdentity   `json:"plugin"`
	Tools           []ToolDescriptor `json:"tools"`
}

type ToolDescriptor struct {
	Name            string         `json:"name"`
	Version         string         `json:"version"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	FileEffects     string         `json:"fileEffects"`
	Risk            []Risk         `json:"risk"`
	InputSchema     map[string]any `json:"inputSchema"`
	Interaction     string         `json:"interaction"`
	Modes           []string       `json:"modes"`
	RequiresProject bool           `json:"requiresProject"`
	SupportsCancel  bool           `json:"supportsCancel"`
	TimeoutMS       int            `json:"timeoutMs,omitempty"`
}

type SandboxPolicy struct {
	Enforcement string `json:"enforcement"`
	Filesystem  string `json:"filesystem,omitempty"`
	Network     string `json:"network,omitempty"`
}

type ToolCallRequest struct {
	ToolCallID     string          `json:"toolCallId"`
	ToolName       string          `json:"toolName"`
	ContentOffset  int             `json:"contentOffset"`
	ConversationID string          `json:"conversationId"`
	ProjectID      string          `json:"projectId,omitempty"`
	TurnID         string          `json:"turnId,omitempty"`
	CheckpointID   string          `json:"checkpointId,omitempty"`
	PermissionID   string          `json:"permissionId,omitempty"`
	Sequence       int             `json:"sequence"`
	WorkspaceRoot  string          `json:"workspaceRoot,omitempty"`
	Sandbox        SandboxPolicy   `json:"sandbox"`
	Input          json.RawMessage `json:"input,omitempty"`
}

type ToolCallResult struct {
	Artifacts    []Artifact `json:"artifacts,omitempty"`
	ErrorCode    string     `json:"errorCode,omitempty"`
	ErrorMessage string     `json:"errorMessage,omitempty"`
	Output       any        `json:"output,omitempty"`
	Retryable    *bool      `json:"retryable,omitempty"`
	Status       string     `json:"status"`
}

type Artifact struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	MimeType string `json:"mimeType"`
	Name     string `json:"name,omitempty"`
	Path     string `json:"path"`
}

type ToolCancelRequest struct {
	ToolCallID string `json:"toolCallId"`
	Reason     string `json:"reason,omitempty"`
}

type ToolCancelResult struct {
	ToolCallID string `json:"toolCallId"`
	Cancelled  bool   `json:"cancelled"`
}

type FileEffect struct {
	Path     string `json:"path"`
	Role     string `json:"role"`
	Snapshot string `json:"snapshot"`
}

type PlanEffectsResult struct {
	ToolCallID  string       `json:"toolCallId"`
	ToolName    string       `json:"toolName"`
	FileEffects []FileEffect `json:"fileEffects"`
}

type ToolProgress struct {
	ToolCallID string `json:"toolCallId"`
	Progress   any    `json:"progress"`
}
