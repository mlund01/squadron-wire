package protocol

// =============================================================================
// Registration
// =============================================================================

// RegisterPayload is sent by an instance when it connects to commander.
type RegisterPayload struct {
	InstanceName              string         `json:"instanceName"`
	Version                   string         `json:"version"`
	SupportedProtocolVersions []int          `json:"supportedProtocolVersions,omitempty"`
	Capabilities              []string       `json:"capabilities,omitempty"`
	ConfigDigest              string         `json:"configDigest"`
	ConfigReady               bool           `json:"configReady"`
	ConfigError               string         `json:"configError,omitempty"`
	Config                    InstanceConfig `json:"config"`
}

// RegisterAckPayload is the commander's response to a registration.
type RegisterAckPayload struct {
	InstanceID              string   `json:"instanceId"`
	WorkspaceID             string   `json:"workspaceId,omitempty"`
	Accepted                bool     `json:"accepted"`
	Reason                  string   `json:"reason,omitempty"`
	SelectedProtocolVersion int      `json:"selectedProtocolVersion,omitempty"`
	EnabledCapabilities     []string `json:"enabledCapabilities,omitempty"`
}

// =============================================================================
// Instance Config (JSON-safe mirror of squadron config)
// =============================================================================

// InstanceConfig is a JSON-serializable snapshot of a squadron instance's config.
// No HCL expressions or cty values — only plain types.
type InstanceConfig struct {
	Models        []ModelInfo        `json:"models"`
	Agents        []AgentInfo        `json:"agents"`
	Missions      []MissionInfo      `json:"missions"`
	Plugins       []PluginInfo       `json:"plugins"`
	Variables     []VariableInfo     `json:"variables"`
	Skills        []SkillInfo        `json:"skills,omitempty"`
	SharedFolders []SharedFolderInfo `json:"sharedFolders,omitempty"`
}

type SkillInfo struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools,omitempty"`
	Agent        string   `json:"agent,omitempty"`
}

type ModelInfo struct {
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type AgentInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Role        string   `json:"role,omitempty"`
	Model       string   `json:"model"`
	Tools       []string `json:"tools,omitempty"`
	Skills      []string `json:"skills,omitempty"`
	Mission     string   `json:"mission,omitempty"`
}

type MissionInfo struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Source      *ConfigSourceInfo  `json:"source,omitempty"`
	Commander   string             `json:"commander,omitempty"`
	Models      []string           `json:"models,omitempty"`
	Tools       []string           `json:"tools,omitempty"`
	Agents      []string           `json:"agents,omitempty"`
	Inputs      []MissionInputInfo `json:"inputs,omitempty"`
	Datasets    []DatasetInfo      `json:"datasets,omitempty"`
	Tasks       []TaskInfo         `json:"tasks,omitempty"`
	Schedules   []ScheduleInfo     `json:"schedules,omitempty"`
	Trigger     *TriggerInfo       `json:"trigger,omitempty"`
	MaxParallel int                `json:"maxParallel,omitempty"`
}

// ConfigSourceInfo identifies the exact configuration block loaded by the
// runner. Content is the original source slice; FileRevision identifies the
// complete file snapshot it came from.
type ConfigSourceInfo struct {
	Path         string `json:"path"`
	StartLine    int    `json:"startLine"`
	EndLine      int    `json:"endLine"`
	Content      string `json:"content"`
	FileRevision string `json:"fileRevision"`
}

// ScheduleInfo describes a schedule for display in the command center UI.
type ScheduleInfo struct {
	Expression string            `json:"expression"`         // compiled cron expression
	At         []string          `json:"at,omitempty"`       // original friendly field
	Every      string            `json:"every,omitempty"`    // original friendly field
	Weekdays   []string          `json:"weekdays,omitempty"` // original friendly field
	Timezone   string            `json:"timezone,omitempty"`
	Inputs     map[string]string `json:"inputs,omitempty"`
}

// TriggerInfo describes a trigger for display in the command center UI.
type TriggerInfo struct {
	Type        string `json:"type"`                  // "webhook"
	WebhookPath string `json:"webhookPath,omitempty"` // path suffix, e.g. "/my_mission"
	HasSecret   bool   `json:"hasSecret,omitempty"`   // whether a secret is configured
	Secret      string `json:"secret,omitempty"`      // actual secret value (for command center validation)
}

type DatasetInfo struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	BindTo      string         `json:"bindTo,omitempty"`
	Schema      []DatasetField `json:"schema,omitempty"`
}

type DatasetField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
}

type MissionInputInfo struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Type        string             `json:"type,omitempty"`
	Required    bool               `json:"required"`
	Protected   bool               `json:"protected,omitempty"`
	Items       *MissionInputInfo  `json:"items,omitempty"`
	Properties  []MissionInputInfo `json:"properties,omitempty"`
}

type TaskInfo struct {
	Name              string            `json:"name"`
	Description       string            `json:"description,omitempty"`
	Objective         string            `json:"objective,omitempty"`
	Models            []string          `json:"models,omitempty"`
	Tools             []string          `json:"tools,omitempty"`
	MaxRetries        int               `json:"maxRetries,omitempty"`
	RetryDelaySeconds int               `json:"retryDelaySeconds,omitempty"`
	Agent             string            `json:"agent,omitempty"`
	Commander         string            `json:"commander,omitempty"`
	DependsOn         []string          `json:"dependsOn,omitempty"`
	SendTo            []string          `json:"sendTo,omitempty"`
	Iterator          *TaskIteratorInfo `json:"iterator,omitempty"`
	Router            *TaskRouterInfo   `json:"router,omitempty"`
}

type TaskIteratorInfo struct {
	Dataset          string `json:"dataset"`
	Parallel         bool   `json:"parallel"`
	MaxRetries       int    `json:"maxRetries,omitempty"`
	ConcurrencyLimit int    `json:"concurrencyLimit,omitempty"`
}

type TaskRouterInfo struct {
	Routes []TaskRouteInfo `json:"routes"`
}

type TaskRouteInfo struct {
	Target    string `json:"target"`
	Condition string `json:"condition"`
	IsMission bool   `json:"isMission,omitempty"`
}

type PluginInfo struct {
	Name    string     `json:"name"`
	Path    string     `json:"path"`
	Version string     `json:"version,omitempty"`
	Builtin bool       `json:"builtin,omitempty"`
	Kind    string     `json:"kind,omitempty"` // "builtin", "plugin", or "mcp"
	Tools   []ToolInfo `json:"tools,omitempty"`
}

type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Parameters  *ToolSchema `json:"parameters,omitempty"`
}

type ToolSchema struct {
	Type       string                  `json:"type"`
	Properties map[string]ToolProperty `json:"properties,omitempty"`
	Required   []string                `json:"required,omitempty"`
}

type ToolProperty struct {
	Type        string                  `json:"type"`
	Description string                  `json:"description,omitempty"`
	Items       *ToolProperty           `json:"items,omitempty"`
	Properties  map[string]ToolProperty `json:"properties,omitempty"`
	Required    []string                `json:"required,omitempty"`
}

type VariableInfo struct {
	Name   string `json:"name"`
	Secret bool   `json:"secret"`
}

// =============================================================================
// Heartbeat
// =============================================================================

type HeartbeatPayload struct{}

type HeartbeatAckPayload struct{}

// =============================================================================
// Config queries
// =============================================================================

type GetConfigPayload struct{}

type GetConfigResultPayload struct {
	Config InstanceConfig `json:"config"`
}

// =============================================================================
// Mission execution
// =============================================================================

// RunMissionPayload is sent by commander to trigger a mission on an instance.
type RunMissionPayload struct {
	MissionName string            `json:"missionName"`
	Inputs      map[string]string `json:"inputs"`
	// RunAs is the authorized execution identity (user:<id>, service_principal:<id>,
	// or an unprivileged webhook:<id> identity).
	// It is selected by Command Center, not by the mission or its model.
	RunAs string `json:"runAs,omitempty"`
}

// RunMissionAckPayload is the instance's response to a run request.
type RunMissionAckPayload struct {
	Accepted  bool   `json:"accepted"`
	MissionID string `json:"missionId,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// StopMissionPayload is sent by commander to stop a running mission.
type StopMissionPayload struct {
	MissionID string `json:"missionId"`
}

// StopMissionAckPayload is the instance's response to a stop request.
type StopMissionAckPayload struct {
	Accepted bool   `json:"accepted"`
	Reason   string `json:"reason,omitempty"`
}

// ResumeMissionPayload is sent by commander to resume a failed/stopped mission.
type ResumeMissionPayload struct {
	MissionID   string `json:"missionId"`
	MissionName string `json:"missionName"`
}

// ResumeMissionAckPayload is the instance's response to a resume request.
type ResumeMissionAckPayload struct {
	Accepted  bool   `json:"accepted"`
	MissionID string `json:"missionId,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// MissionEventPayload wraps a streaming mission execution event.
type MissionEventPayload struct {
	MissionID string           `json:"missionId"`
	EventType MissionEventType `json:"eventType"`
	Data      interface{}      `json:"data"`
}

// MissionCompletePayload signals terminal status for a mission.
type MissionCompletePayload struct {
	MissionID string `json:"missionId"`
	Status    string `json:"status"` // "completed" or "failed"
	Error     string `json:"error,omitempty"`
}

// NotificationPayload is a mission-lifecycle notification pushed to the
// command center. Event is one of "mission_completed" or "mission_failed".
// Error is set for "mission_failed".
type NotificationPayload struct {
	MissionID   string `json:"missionId"`
	MissionName string `json:"missionName"`
	Event       string `json:"event"`
	Title       string `json:"title"`
	Message     string `json:"message,omitempty"`
	OccurredAt  string `json:"occurredAt"` // RFC3339Nano
	Error       string `json:"error,omitempty"`
}

// =============================================================================
// Historical queries
// =============================================================================

type GetMissionsPayload struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type GetMissionsResultPayload struct {
	Missions []MissionRecordInfo `json:"missions"`
	Total    int                 `json:"total"`
}

type GetMissionPayload struct {
	MissionID string `json:"missionId"`
}

type GetMissionResultPayload struct {
	Mission MissionRecordInfo   `json:"mission"`
	Tasks   []MissionTaskInfo   `json:"tasks"`
	Runtime *MissionRuntimeInfo `json:"runtime,omitempty"`
}

// MissionRuntimeInfo is an operator-facing projection of the durable mission
// checkpoint. It is present for mission-scoped runs; older runs keep their
// existing task/session records. The worker, not Command Center, interprets
// the checkpoint and returns only fields intended for the run UI.
type MissionRuntimeInfo struct {
	Revision  uint64                      `json:"revision"`
	State     string                      `json:"state"`
	TotalCost float64                     `json:"totalCost"`
	Commander MissionRuntimeCommanderInfo `json:"commander"`
	Tasks     []MissionRuntimeTaskInfo    `json:"tasks"`
}

type MissionRuntimeCommanderInfo struct {
	ID       string                      `json:"id"`
	State    string                      `json:"state"`
	Cost     float64                     `json:"cost"`
	Messages []MissionRuntimeMessageInfo `json:"messages"`
}

type MissionRuntimeMessageInfo struct {
	ID    string                       `json:"id,omitempty"`
	Role  string                       `json:"role"`
	Parts []MissionRuntimeContentPart  `json:"parts"`
	Model *MissionRuntimeModelTurnInfo `json:"model,omitempty"`
}

type MissionRuntimeContentPart struct {
	Type              string `json:"type"`
	Text              string `json:"text,omitempty"`
	ToolUseID         string `json:"toolUseId,omitempty"`
	ToolName          string `json:"toolName,omitempty"`
	ToolInputJSON     string `json:"toolInputJson,omitempty"`
	IsError           *bool  `json:"isError,omitempty"`
	ImageData         string `json:"imageData,omitempty"`
	ImageMediaType    string `json:"imageMediaType,omitempty"`
	DocumentData      string `json:"documentData,omitempty"`
	DocumentMediaType string `json:"documentMediaType,omitempty"`
	DocumentFilename  string `json:"documentFilename,omitempty"`
}

type MissionRuntimeModelTurnInfo struct {
	ID               string `json:"id"`
	Model            string `json:"model,omitempty"`
	InputTokens      int    `json:"inputTokens,omitempty"`
	OutputTokens     int    `json:"outputTokens,omitempty"`
	CacheWriteTokens int    `json:"cacheWriteTokens,omitempty"`
	CacheReadTokens  int    `json:"cacheReadTokens,omitempty"`
}

type MissionRuntimeTaskInfo struct {
	Name         string                        `json:"name"`
	State        string                        `json:"state"`
	Attempt      int                           `json:"attempt"`
	Cost         float64                       `json:"cost"`
	Summary      string                        `json:"summary,omitempty"`
	Error        string                        `json:"error,omitempty"`
	RetryReadyAt *string                       `json:"retryReadyAt,omitempty"`
	HumanInput   *MissionRuntimeHumanInputInfo `json:"humanInput,omitempty"`
	Attempts     []MissionRuntimeAttemptInfo   `json:"attempts,omitempty"`
}

type MissionRuntimeHumanInputInfo struct {
	Question     string  `json:"question"`
	ShortSummary string  `json:"shortSummary,omitempty"`
	RequestedAt  string  `json:"requestedAt"`
	DeadlineAt   *string `json:"deadlineAt,omitempty"`
}

type MissionRuntimeAttemptInfo struct {
	ID             string                            `json:"id"`
	Number         int                               `json:"number"`
	Model          string                            `json:"model"`
	Tools          []string                          `json:"tools,omitempty"`
	RunAs          string                            `json:"runAs,omitempty"`
	DispatchedAt   string                            `json:"dispatchedAt"`
	Phase          string                            `json:"phase,omitempty"`
	Messages       []MissionRuntimeMessageInfo       `json:"messages,omitempty"`
	ToolOperations []MissionRuntimeToolOperationInfo `json:"toolOperations,omitempty"`
}

type MissionRuntimeToolOperationInfo struct {
	ToolUseID string  `json:"toolUseId"`
	ToolName  string  `json:"toolName"`
	Status    string  `json:"status"`
	StartedAt *string `json:"startedAt,omitempty"`
	IsError   bool    `json:"isError,omitempty"`
}

type GetTaskDetailPayload struct {
	TaskID string `json:"taskId"`
}

type GetTaskDetailResultPayload struct {
	Task         MissionTaskInfo   `json:"task"`
	Outputs      []TaskOutputInfo  `json:"outputs"`
	Sessions     []SessionInfoDTO  `json:"sessions"`
	ToolResults  []ToolResultDTO   `json:"toolResults"`
	Subtasks     []SubtaskInfo     `json:"subtasks"`
	Inputs       []TaskInputInfo   `json:"inputs"`
	DatasetItems []DatasetItemInfo `json:"datasetItems,omitempty"`
}

type TaskInputInfo struct {
	IterationIndex *int   `json:"iterationIndex,omitempty"`
	Objective      string `json:"objective"`
}

type DatasetItemInfo struct {
	Index    int    `json:"index"`
	ItemJSON string `json:"itemJson"`
}

type SubtaskInfo struct {
	Index          int     `json:"index"`
	Title          string  `json:"title"`
	Status         string  `json:"status"` // pending, in_progress, completed
	SessionID      string  `json:"sessionId"`
	IterationIndex *int    `json:"iterationIndex,omitempty"`
	CompletedAt    *string `json:"completedAt,omitempty"`
}

type ToolResultDTO struct {
	ID          string         `json:"id"`
	SessionID   string         `json:"sessionId"`
	ToolCallId  string         `json:"toolCallId,omitempty"`
	ToolName    string         `json:"toolName"`
	InputParams string         `json:"inputParams,omitempty"`
	Output      string         `json:"output,omitempty"`
	Media       []ToolMediaDTO `json:"media,omitempty"`
	StartedAt   string         `json:"startedAt"`
	FinishedAt  string         `json:"finishedAt"`
}

// ToolMediaDTO is a persisted media attachment with explicit ownership by the
// enclosing tool result. Data contains base64 without a data-URL prefix.
type ToolMediaDTO struct {
	Kind      string `json:"kind"`
	MediaType string `json:"mediaType"`
	Data      string `json:"data"`
	Filename  string `json:"filename,omitempty"`
}

type GetEventsPayload struct {
	MissionID string `json:"missionId"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

type GetEventsResultPayload struct {
	Events []MissionEventInfo `json:"events"`
}

// =============================================================================
// Dataset queries
// =============================================================================

type GetDatasetsPayload struct {
	MissionID string `json:"missionId"`
}

type DatasetRecordInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	ItemCount   int    `json:"itemCount"`
}

type GetDatasetsResultPayload struct {
	Datasets []DatasetRecordInfo `json:"datasets"`
}

type GetDatasetItemsPayload struct {
	DatasetID string `json:"datasetId"`
	Offset    int    `json:"offset"`
	Limit     int    `json:"limit"`
}

type GetDatasetItemsResultPayload struct {
	Items []string `json:"items"`
	Total int      `json:"total"`
}

// =============================================================================
// Historical data types (JSON mirrors of store types)
// =============================================================================

type MissionRecordInfo struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	InputsJSON string  `json:"inputsJson,omitempty"`
	ConfigJSON string  `json:"configJson,omitempty"`
	StartedAt  string  `json:"startedAt"`
	FinishedAt *string `json:"finishedAt,omitempty"`
}

type MissionTaskInfo struct {
	ID         string  `json:"id"`
	MissionID  string  `json:"missionId"`
	TaskName   string  `json:"taskName"`
	Status     string  `json:"status"`
	ConfigJSON string  `json:"configJson,omitempty"`
	StartedAt  *string `json:"startedAt,omitempty"`
	FinishedAt *string `json:"finishedAt,omitempty"`
	OutputJSON *string `json:"outputJson,omitempty"`
	Summary    *string `json:"summary,omitempty"`
	Error      *string `json:"error,omitempty"`
}

type TaskOutputInfo struct {
	ID           string  `json:"id"`
	TaskID       string  `json:"taskId"`
	DatasetName  *string `json:"datasetName,omitempty"`
	DatasetIndex *int    `json:"datasetIndex,omitempty"`
	ItemID       *string `json:"itemId,omitempty"`
	OutputJSON   string  `json:"outputJson"`
	CreatedAt    string  `json:"createdAt"`
}

type SessionInfoDTO struct {
	ID             string  `json:"id"`
	TaskID         string  `json:"taskId"`
	Role           string  `json:"role"`
	AgentName      string  `json:"agentName,omitempty"`
	Model          string  `json:"model,omitempty"`
	Status         string  `json:"status"`
	StartedAt      string  `json:"startedAt"`
	FinishedAt     *string `json:"finishedAt,omitempty"`
	IterationIndex *int    `json:"iterationIndex,omitempty"`
}

type MissionEventInfo struct {
	ID             string  `json:"id"`
	MissionID      string  `json:"missionId"`
	TaskID         *string `json:"taskId,omitempty"`
	SessionID      *string `json:"sessionId,omitempty"`
	IterationIndex *int    `json:"iterationIndex,omitempty"`
	EventType      string  `json:"eventType"`
	DataJSON       string  `json:"dataJson"`
	CreatedAt      string  `json:"createdAt"`
}

// =============================================================================
// Agent chat
// =============================================================================

// ChatMessagePayload is sent by commander to start/continue a chat with an agent.
type ChatMessagePayload struct {
	SessionID string `json:"sessionId,omitempty"`
	AgentName string `json:"agentName"`
	Content   string `json:"content"`
}

// ChatMessageAckPayload is the instance's acknowledgement.
type ChatMessageAckPayload struct {
	SessionID string `json:"sessionId"`
	Accepted  bool   `json:"accepted"`
	Reason    string `json:"reason,omitempty"`
}

// ChatEventPayload wraps a streaming chat event.
type ChatEventPayload struct {
	SessionID string        `json:"sessionId"`
	EventType ChatEventType `json:"eventType"`
	Data      interface{}   `json:"data"`
}

// ChatCompletePayload signals the agent finished its turn.
type ChatCompletePayload struct {
	SessionID string `json:"sessionId"`
	Status    string `json:"status"` // "completed" or "error"
	Error     string `json:"error,omitempty"`
}

// =============================================================================
// Chat history queries
// =============================================================================

type GetChatHistoryPayload struct {
	AgentName string `json:"agentName,omitempty"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

type GetChatHistoryResultPayload struct {
	Chats []ChatSessionInfo `json:"chats"`
	Total int               `json:"total"`
}

type GetChatMessagesPayload struct {
	SessionID string `json:"sessionId"`
}

type GetChatMessagesResultPayload struct {
	Messages []ChatMessageInfo `json:"messages"`
}

type ChatSessionInfo struct {
	SessionID string `json:"sessionId"`
	AgentName string `json:"agentName"`
	Model     string `json:"model"`
	Status    string `json:"status"`
	StartedAt string `json:"startedAt"`
}

type ChatMessageInfo struct {
	ID        int    `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// =============================================================================
// Chat management
// =============================================================================

type ArchiveChatPayload struct {
	SessionID string `json:"sessionId"`
}

type ArchiveChatAckPayload struct {
	Accepted bool   `json:"accepted"`
	Reason   string `json:"reason,omitempty"`
}

// =============================================================================
// Config reload
// =============================================================================

type ReloadConfigPayload struct{}

type ReloadConfigResultPayload struct {
	Success bool           `json:"success"`
	Error   string         `json:"error,omitempty"`
	Config  InstanceConfig `json:"config,omitempty"`
}

// =============================================================================
// Config file operations
// =============================================================================

type ListConfigFilesPayload struct{}

type ConfigFileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type ListConfigFilesResultPayload struct {
	Files []ConfigFileInfo `json:"files"`
	Path  string           `json:"path"`
}

type GetConfigFilePayload struct {
	Name string `json:"name"`
}

type GetConfigFileResultPayload struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type WriteConfigFilePayload struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type WriteConfigFileResultPayload struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type ValidateConfigPayload struct {
	Files map[string]string `json:"files"` // filename → proposed content
}

type ValidateConfigResultPayload struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// SyncVariablesPayload is the complete workspace-value snapshot sent by
// Command Center. The worker replaces its in-memory snapshot atomically.
type SyncVariablesPayload struct {
	Values map[string]WorkspaceRuntimeVariable `json:"values"`
}

// WorkspaceRuntimeVariable keeps sensitivity attached to a synchronized value.
type WorkspaceRuntimeVariable struct {
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

// ModelConnection is the runtime-only provider configuration delivered by
// Command Center. API keys must never be persisted by the worker.
type ModelConnection struct {
	Provider      string `json:"provider"`
	BaseURL       string `json:"baseUrl,omitempty"`
	APIKey        string `json:"apiKey,omitempty"`
	PromptCaching bool   `json:"promptCaching"`
}

type SyncModelConnectionsPayload struct {
	Connections map[string]ModelConnection `json:"connections"`
}

// =============================================================================
// Shared folder operations
// =============================================================================

type SharedFolderInfo struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Editable    bool     `json:"editable"`
	IsShared    bool     `json:"isShared"`
	Missions    []string `json:"missions,omitempty"`
}

type ListSharedFoldersPayload struct{}

type ListSharedFoldersResultPayload struct {
	Folders []SharedFolderInfo `json:"folders"`
}

type BrowseDirectoryPayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
}

type BrowseEntryInfo struct {
	Name    string `json:"name"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

type BrowseDirectoryResultPayload struct {
	BrowserName string            `json:"browserName"`
	RelPath     string            `json:"relPath"`
	Entries     []BrowseEntryInfo `json:"entries"`
}

type ReadBrowseFilePayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
}

type ReadBrowseFileResultPayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
	Content     string `json:"content"`
	Size        int64  `json:"size"`
	IsBinary    bool   `json:"isBinary"`
}

type WriteBrowseFilePayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
	Content     string `json:"content"`
}

type WriteBrowseFileResultPayload struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type DownloadFilePayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
}

type DownloadFileResultPayload struct {
	Content     string `json:"content"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
}

type DownloadDirectoryPayload struct {
	BrowserName string `json:"browserName"`
	RelPath     string `json:"relPath"`
}

type DownloadDirectoryResultPayload struct {
	Content  string `json:"content"`
	Filename string `json:"filename"`
}

// =============================================================================
// Error
// =============================================================================

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// =============================================================================
// Cost tracking
// =============================================================================

// =============================================================================
// Event subscriptions
// =============================================================================

type SubscribePayload struct {
	Scope     string `json:"scope"`               // "global" or "mission"
	MissionID string `json:"missionId,omitempty"` // required when scope = "mission"
}

type UnsubscribePayload struct {
	Scope     string `json:"scope"`               // "global" or "mission"
	MissionID string `json:"missionId,omitempty"` // required when scope = "mission"
}

// =============================================================================
// Cost tracking
// =============================================================================

type GetCostSummaryPayload struct {
	From           string `json:"from"`           // ISO timestamp
	To             string `json:"to"`             // ISO timestamp
	GroupBy        string `json:"groupBy"`        // "model", "mission_name", "date"
	BreakdownField string `json:"breakdownField"` // optional: "model" or "mission_name" — returns date × field pivot
}

type CostSummaryRow struct {
	GroupKey       string  `json:"groupKey"`
	Turns          int     `json:"turns"`
	TotalCost      float64 `json:"totalCost"`
	InputCost      float64 `json:"inputCost"`
	OutputCost     float64 `json:"outputCost"`
	CacheReadCost  float64 `json:"cacheReadCost"`
	CacheWriteCost float64 `json:"cacheWriteCost"`
}

type MissionCostRow struct {
	MissionID   string  `json:"missionId"`
	MissionName string  `json:"missionName"`
	Status      string  `json:"status"`
	Turns       int     `json:"turns"`
	TotalCost   float64 `json:"totalCost"`
	StartedAt   string  `json:"startedAt"`
}

type CostTotals struct {
	TotalCost         float64 `json:"totalCost"`
	InputCost         float64 `json:"inputCost"`
	OutputCost        float64 `json:"outputCost"`
	CacheReadCost     float64 `json:"cacheReadCost"`
	CacheWriteCost    float64 `json:"cacheWriteCost"`
	TotalTurns        int     `json:"totalTurns"`
	TotalInputTokens  int     `json:"totalInputTokens"`
	TotalOutputTokens int     `json:"totalOutputTokens"`
}

type DateFieldCostRow struct {
	Date      string  `json:"date"`
	FieldKey  string  `json:"fieldKey"`
	TotalCost float64 `json:"totalCost"`
}

type GetCostSummaryResultPayload struct {
	Totals         CostTotals         `json:"totals"`
	ByGroup        []CostSummaryRow   `json:"byGroup"`
	RecentMissions []MissionCostRow   `json:"recentMissions"`
	ByDateAndField []DateFieldCostRow `json:"byDateAndField,omitempty"`
}

// =============================================================================
// Human-in-the-loop (ask_human tool)
// =============================================================================
//
// Squadron owns persistence; commander proxies via GetHumanInputs,
// GetHumanInput, and ResolveHumanInput. Live updates flow through the
// existing mission event channel as requested, resolved, or canceled events.

// HumanInputRecord is the JSON-safe mirror of squadron's stored row.
// MissionName/TaskName are filled in server-side so clients don't have
// to resolve ULIDs themselves.
type HumanInputRecord struct {
	ID                string   `json:"id"`
	MissionID         string   `json:"missionId,omitempty"`
	MissionName       string   `json:"missionName,omitempty"`
	TaskID            string   `json:"taskId,omitempty"`
	TaskName          string   `json:"taskName,omitempty"`
	ToolCallID        string   `json:"toolCallId"`
	Question          string   `json:"question"`
	ShortSummary      string   `json:"shortSummary,omitempty"`
	AdditionalContext string   `json:"additionalContext,omitempty"`
	Choices           []string `json:"choices,omitempty"`
	MultiSelect       bool     `json:"multiSelect,omitempty"`
	State             string   `json:"state"` // "open" | "resolved" | "expired" | "canceled"
	RequestedAt       string   `json:"requestedAt"`
	DeadlineAt        string   `json:"deadlineAt,omitempty"`
	ResolvedAt        string   `json:"resolvedAt,omitempty"`
	ExpiredAt         string   `json:"expiredAt,omitempty"`
	CanceledAt        string   `json:"canceledAt,omitempty"`
	CancelReason      string   `json:"cancelReason,omitempty"`
	Response          string   `json:"response,omitempty"`
	ResponderUserID   string   `json:"responderUserId,omitempty"`
}

// GetHumanInputsPayload is sent by commander to squadron to list
// requests. Filters mirror the common list shape elsewhere in the API.
type GetHumanInputsPayload struct {
	State       string `json:"state,omitempty"`       // "open" (default), "resolved", "expired", or "canceled"
	MissionID   string `json:"missionId,omitempty"`   // restrict to one mission
	OldestFirst bool   `json:"oldestFirst,omitempty"` // default ordering is oldest-first
	Limit       int    `json:"limit,omitempty"`
	Offset      int    `json:"offset,omitempty"`
}

type GetHumanInputsResultPayload struct {
	HumanInputs []HumanInputRecord `json:"humanInputs"`
	Total       int                `json:"total"`
}

// GetHumanInputPayload identifies one persisted request, independent of
// inbox status and pagination. The worker remains its source of truth.
type GetHumanInputPayload struct {
	ToolCallID string `json:"toolCallId"`
}

type GetHumanInputResultPayload struct {
	Found      bool             `json:"found"`
	HumanInput HumanInputRecord `json:"humanInput,omitempty"`
}

// ResolveHumanInputPayload carries the human's response from commander
// to squadron. Response is the chosen choice verbatim or the free-text
// the human typed — squadron returns it as the tool's observation string
// without further interpretation.
type ResolveHumanInputPayload struct {
	ToolCallID      string `json:"toolCallId"`
	Response        string `json:"response"`
	ResponderUserID string `json:"responderUserId,omitempty"`
}

type ResolveHumanInputResultPayload struct {
	Accepted   bool             `json:"accepted"`
	Reason     string           `json:"reason,omitempty"`
	HumanInput HumanInputRecord `json:"humanInput,omitempty"`
}
