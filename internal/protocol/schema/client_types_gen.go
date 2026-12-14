// Code generated from the vendored codex app-server stable schema. DO NOT EDIT.
//
// Current source: internal/protocol/schema/codex_app_server_protocol.v2.schemas.json
// (vendored by `make sync` from the pinned codex commit; see version.go).
//
// NOTE: the generated method constants below are NOT a coverage signal. A constant merely
// means the protocol declares the method; it says nothing about whether the SDK actually
// wires it up. Implementation coverage is tracked separately in
// gen/implemented-methods.json and enforced by `make conformance`
// (see tasks/plan-schema-alignment-and-coverage.md, T1.1).
// Custom extensions (MarshalJSON, DecodeParams, etc.) live in separate *_ext.go files.
package schema

import (
	"bytes"
	"encoding/json"
)

// --- Enum types ---

type ThreadStatus string

const (
	ThreadStatusNotLoaded   ThreadStatus = "notLoaded"
	ThreadStatusIdle        ThreadStatus = "idle"
	ThreadStatusSystemError ThreadStatus = "systemError"
	ThreadStatusActive      ThreadStatus = "active"
)

const ()

const ()

type TurnItemsView string

const (
	TurnItemsViewNotLoaded TurnItemsView = "notLoaded"
	TurnItemsViewSummary   TurnItemsView = "summary"
	TurnItemsViewFull      TurnItemsView = "full"
)

type ItemKind string

const (
	ItemKindUserMessage         ItemKind = "userMessage"
	ItemKindHookPrompt          ItemKind = "hookPrompt"
	ItemKindAgentMessage        ItemKind = "agentMessage"
	ItemKindPlan                ItemKind = "plan"
	ItemKindReasoning           ItemKind = "reasoning"
	ItemKindCommandExecution    ItemKind = "commandExecution"
	ItemKindFileChange          ItemKind = "fileChange"
	ItemKindMCPToolCall         ItemKind = "mcpToolCall"
	ItemKindDynamicToolCall     ItemKind = "dynamicToolCall"
	ItemKindCollabAgentToolCall ItemKind = "collabAgentToolCall"
	ItemKindSubAgentActivity    ItemKind = "subAgentActivity"
	ItemKindWebSearch           ItemKind = "webSearch"
	ItemKindImageView           ItemKind = "imageView"
	ItemKindSleep               ItemKind = "sleep"
	ItemKindImageGeneration     ItemKind = "imageGeneration"
	ItemKindEnteredReviewMode   ItemKind = "enteredReviewMode"
	ItemKindExitedReviewMode    ItemKind = "exitedReviewMode"
	ItemKindContextCompaction   ItemKind = "contextCompaction"
	// Present upstream as a ThreadItem tag but missing here, so items of this kind were
	// unrecognised. Checked against the aggregate's ThreadItem discriminator values.
	ItemKindFunctionCallOutput ItemKind = "functionCallOutput"
)

type CommandExecutionApprovalDecision string

const (
	CommandExecutionApprovalDecisionAccept                        CommandExecutionApprovalDecision = "accept"
	CommandExecutionApprovalDecisionAcceptForSession              CommandExecutionApprovalDecision = "acceptForSession"
	CommandExecutionApprovalDecisionAcceptWithExecpolicyAmendment CommandExecutionApprovalDecision = "acceptWithExecpolicyAmendment"
	CommandExecutionApprovalDecisionApplyNetworkPolicyAmendment   CommandExecutionApprovalDecision = "applyNetworkPolicyAmendment"
	CommandExecutionApprovalDecisionDecline                       CommandExecutionApprovalDecision = "decline"
	CommandExecutionApprovalDecisionCancel                        CommandExecutionApprovalDecision = "cancel"
)

type FileChangeApprovalDecision string

const (
	FileChangeApprovalDecisionAccept           FileChangeApprovalDecision = "accept"
	FileChangeApprovalDecisionAcceptForSession FileChangeApprovalDecision = "acceptForSession"
	FileChangeApprovalDecisionDecline          FileChangeApprovalDecision = "decline"
	FileChangeApprovalDecisionCancel           FileChangeApprovalDecision = "cancel"
)

type PermissionGrantScope string

const (
	PermissionGrantScopeSession PermissionGrantScope = "session"
	PermissionGrantScopeTurn    PermissionGrantScope = "turn"
)

// --- Shared data types ---

// --- Skill metadata (hand-written: unreachable from any method's params/response) ---
//
// gen_go_types --from-surface only emits types reachable from a method's params or response.
// These two are referenced only by other hand-written skill types, so the generator never
// reaches them, and they must be maintained by hand. Their shapes are the generator's own
// output, so type-shape-check compares clean.

// --- Core data models (schema-faithful; runtime types with custom decoders live in protocol) ---

// Thread and ThreadItem are generated (generated_surface.go). They used to be hand-written
// subsets, which caused two real bugs:
//
//   - ThreadItem kept only id/type, so thread/items/list and turn items dropped their bodies
//     (text, diff, ...), and history backfilled after a reconnect could not restore message
//     text.
//   - Thread typed createdAt/updatedAt as *time.Time, but upstream sends integer seconds, so
//     thread/revert failed to decode its response.
//
// Letting the generator own them keeps the shapes faithful; the runtime types with custom
// decoding remain protocol.Thread / protocol.Turn / protocol.Item.

// NOTE: the SDK deliberately declares NO JSON-RPC envelope types here.
//
// Upstream defines none either -- `app-server-protocol/src/rpc.rs` is explicit that it
// does not do true JSON-RPC 2.0 -- and the wire envelopes are owned by
// internal/transport (requestEnvelope / notificationEnvelope / replyEnvelope). The
// former RPCRequest / RPCResponse / RPCNotification / RPCError / InitializedNotification
// types were SDK inventions with no upstream counterpart and have been removed.

// --- Initialize ---

// ClientInfo identifies the client in the initialize handshake.
//
// `name` and `version` are REQUIRED upstream, so they carry no omitempty: with it, an empty
// name or version was dropped from the payload entirely and the server rejected the handshake.
// The auto-init path defaults both, but Client.Initialize is public and a direct caller could
// pass ClientInfo{} -- the type silently allowed it.
type ClientInfo struct {
	Name    string `json:"name"`
	Title   string `json:"title,omitempty"`
	Version string `json:"version"`
}

// InitializeCapabilities mirrors the upstream InitializeCapabilities
// (app-server-protocol/src/protocol/v1.rs:46-70).
//
// Upstream `capabilities` is `Option<InitializeCapabilities>`; InitializeParams therefore
// holds a pointer so that "no capabilities" is actually omitted from the wire. A struct
// value would always be serialized (encoding/json never treats a struct as empty).
type InitializeCapabilities struct {
	// ExplicitGatewayOauth uses explicit gateway OAuth login instead of automatic browser
	// authorization. Applies to the app-server's gateway runtime.
	ExplicitGatewayOauth bool `json:"explicitGatewayOauth,omitempty"`

	// ExperimentalAPI opts into experimental methods and fields. The SDK defaults this to
	// FALSE: per decision R2 no experimental surface is implemented, so declaring it would
	// only invite notifications we deliberately do not handle.
	ExperimentalAPI bool `json:"experimentalApi,omitempty"`

	// RequiredHumanApproval enables humanCommand prompts with ExperimentalAPI.
	// These prompts require a one-time accept, decline or cancel decision.
	RequiredHumanApproval bool `json:"requiredHumanApproval,omitempty"`

	// RequestAttestation opts into attestation/generate server requests.
	RequestAttestation bool `json:"requestAttestation,omitempty"`

	// MCPServerOpenAIFormElicitation is the legacy opt-in for the `openai/form` MCP
	// extension. New clients should declare it via Extensions instead.
	McpServerOpenaiFormElicitation bool `json:"mcpServerOpenaiFormElicitation,omitempty"`

	// OptOutNotificationMethods lists exact notification method names to suppress for this
	// connection (for example "thread/started").
	//
	// D2: this was previously typed `bool`, which made the field silently useless --
	// upstream is `Option<Vec<String>>` (protocol/v1.rs:65).
	OptOutNotificationMethods []string `json:"optOutNotificationMethods,omitempty"`

	// Extensions declares MCP extension settings.
	Extensions map[string]any `json:"extensions,omitempty"`
}

type InitializeParams struct {
	ClientInfo   ClientInfo              `json:"clientInfo"`
	Capabilities *InitializeCapabilities `json:"capabilities,omitempty"`
}

type InitializeResponse struct {
	UserAgent      string `json:"userAgent,omitempty"`
	CodexHome      string `json:"codexHome,omitempty"`
	PlatformFamily string `json:"platformFamily,omitempty"`
	PlatformOS     string `json:"platformOs,omitempty"`
}

// --- Thread/Turn RPC requests ---

type ThreadStartParams struct {
	ServiceName           string             `json:"serviceName,omitempty"`
	SessionStartSource    *ThreadStartSource `json:"sessionStartSource,omitempty"`
	ThreadSource          *ThreadSource      `json:"threadSource,omitempty"`
	Model                 string             `json:"model,omitempty"`
	CWD                   string             `json:"cwd,omitempty"`
	ApprovalPolicy        *AskForApproval    `json:"approvalPolicy,omitempty"`
	ApprovalsReviewer     *ApprovalsReviewer `json:"approvalsReviewer,omitempty"`
	RuntimeWorkspaceRoots []string           `json:"runtimeWorkspaceRoots,omitempty"`
	Personality           string             `json:"personality,omitempty"`
	DynamicTools          []string           `json:"dynamicTools,omitempty"`
	Ephemeral             bool               `json:"ephemeral,omitempty"`
	Metadata              json.RawMessage    `json:"metadata,omitempty"`

	// ModelProvider selects, by id, which configured model provider this thread uses.
	ModelProvider string `json:"modelProvider,omitempty"`

	// Config is an open-ended per-thread config overlay (upstream types it as object|null). The
	// app-server deep-merges it into its own config for THIS thread only -- the shared server
	// config is left untouched -- so a caller can declare a model provider (base_url / wire_api /
	// bearer token) without editing the server. Keys may be dotted
	// (e.g. "model_providers.acme.base_url"), and a whole provider table can be passed as one
	// nested object under "model_providers.<id>".
	Config map[string]any `json:"config,omitempty"`

	// BaseInstructions / DeveloperInstructions override the thread's instructions. They are the
	// same override set ThreadResumeParams exposes; keeping the two in sync avoids a
	// start-works-differently-from-resume surprise.
	BaseInstructions      string `json:"baseInstructions,omitempty"`
	DeveloperInstructions string `json:"developerInstructions,omitempty"`

	// ServiceTier overrides the service tier for the thread.
	ServiceTier string `json:"serviceTier,omitempty"`

	// Sandbox overrides the sandbox MODE (a string such as "read-only"), NOT a policy object:
	// upstream's thread/start `sandbox` is a SandboxMode, unlike turn/start's `sandboxPolicy`
	// which is a tagged object. Upstream rejects `sandbox` together with `permissions`; the SDK
	// does not expose `permissions`, so the two cannot collide here.
	Sandbox *SandboxMode `json:"sandbox,omitempty"`
}

// ThreadResumeParams resumes a thread.
//
// Aligned with the upstream field set. Four fields this used to carry did not exist upstream
// -- `history`, `path` and `initialTurnsPage` are invented, and `excludeTurns` was typed
// []string where upstream is a plain boolean. Nothing could set it correctly, and because the
// slice was omitempty it was never sent either.
//
// Types are deliberately the SDK's ergonomic ones rather than the generated shapes. Upstream
// declares approvalPolicy/approvalsReviewer/personality as unions or enums, and the generated
// Go types for them live in an internal package, so a field typed that way could not be set by
// an external caller at all. Unifying the SDK's ApprovalMode/SandboxMode with the schema enums
// is the follow-up that would let these fields adopt the generated shape.
type ThreadResumeParams struct {
	ThreadID string `json:"threadId"`

	// ApprovalPolicy overrides the approval policy.
	ApprovalPolicy *AskForApproval `json:"approvalPolicy,omitempty"`
	// ApprovalsReviewer routes approval requests to a reviewer.
	ApprovalsReviewer *ApprovalsReviewer `json:"approvalsReviewer,omitempty"`
	// BaseInstructions / DeveloperInstructions override the thread's instructions.
	BaseInstructions      string `json:"baseInstructions,omitempty"`
	DeveloperInstructions string `json:"developerInstructions,omitempty"`
	// Config is an open-ended config overlay; upstream types it as an object or null.
	Config map[string]any `json:"config,omitempty"`
	// CWD sets the working directory for the resumed thread.
	CWD string `json:"cwd,omitempty"`
	// ExcludeTurns drops the stored turns instead of replaying them.
	ExcludeTurns bool `json:"excludeTurns,omitempty"`
	// Model / ModelProvider / ServiceTier override the thread's model settings.
	Model         string `json:"model,omitempty"`
	ModelProvider string `json:"modelProvider,omitempty"`
	ServiceTier   string `json:"serviceTier,omitempty"`
	// Personality accepts the upstream personality wire value.
	Personality string `json:"personality,omitempty"`
	// Sandbox overrides the sandbox mode for the resumed thread.
	Sandbox *SandboxMode `json:"sandbox,omitempty"`
}

type ThreadReadParams struct {
	ThreadID     string `json:"threadId"`
	IncludeTurns bool   `json:"includeTurns,omitempty"`
}

// AskForApproval is the approval policy for a turn or thread.
//
// Upstream declares it as a union of a plain enum string (untrusted / on-request / never) and
// an object {"granular": {...}}. Because one arm is a bare string, this cannot be a
// type-tagged struct the way SandboxPolicy is -- a struct always encodes as an object. It
// therefore carries its own JSON encoding. Prefer the constructors.
//
// This replaces the SDK's ApprovalMode, which mixed two upstream enums: it offered `deny_all`
// (valid in neither) and `auto_review` (an ApprovalsReviewer value), so a caller could ask for
// an approval policy the server does not define.
type AskForApproval struct {
	policy   string
	granular *AskForApprovalGranular
}

// AskForApproval policy values.
const (
	AskForApprovalUntrusted = "untrusted"
	AskForApprovalOnRequest = "on-request"
	AskForApprovalNever     = "never"
)

// ApprovalUntrusted asks for approval before running anything not explicitly trusted.
func ApprovalUntrusted() AskForApproval { return AskForApproval{policy: AskForApprovalUntrusted} }

// ApprovalOnRequest asks for approval when the agent decides it needs it.
func ApprovalOnRequest() AskForApproval { return AskForApproval{policy: AskForApprovalOnRequest} }

// ApprovalNever never asks for approval.
func ApprovalNever() AskForApproval { return AskForApproval{policy: AskForApprovalNever} }

// ApprovalGranular asks for approval per category.
func ApprovalGranular(g AskForApprovalGranular) AskForApproval {
	return AskForApproval{granular: &g}
}

// Policy returns the enum arm, or "" when the granular arm is set.
func (a AskForApproval) Policy() string { return a.policy }

// Granular returns the granular arm, or nil for an enum policy.
func (a AskForApproval) Granular() *AskForApprovalGranular { return a.granular }

// MarshalJSON writes the string arm bare and the granular arm as an object, matching upstream.
func (a AskForApproval) MarshalJSON() ([]byte, error) {
	if a.granular != nil {
		return json.Marshal(struct {
			Granular *AskForApprovalGranular `json:"granular"`
		}{a.granular})
	}
	return json.Marshal(a.policy)
}

// UnmarshalJSON accepts either arm.
func (a *AskForApproval) UnmarshalJSON(data []byte) error {
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '{' {
		var obj struct {
			Granular *AskForApprovalGranular `json:"granular"`
		}
		if err := json.Unmarshal(data, &obj); err != nil {
			return err
		}
		a.granular, a.policy = obj.Granular, ""
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	a.policy, a.granular = s, nil
	return nil
}

// AskForApprovalGranular selects which approval categories apply.
//
// Field names are snake_case upstream, unlike the rest of the protocol, so the JSON tags are
// deliberately not camelCase. The three required fields have no omitempty: upstream rejects a
// granular object that omits them.
type AskForApprovalGranular struct {
	MCPElicitations    bool `json:"mcp_elicitations"`
	Rules              bool `json:"rules"`
	SandboxApproval    bool `json:"sandbox_approval"`
	RequestPermissions bool `json:"request_permissions,omitempty"`
	SkillApproval      bool `json:"skill_approval,omitempty"`
}

// DangerFullAccessPolicy runs without sandboxing.
func DangerFullAccessPolicy() SandboxPolicy {
	return SandboxPolicy{Type: SandboxPolicyTypeDangerFullAccess}
}

// ReadOnlyPolicy allows reads only.
func ReadOnlyPolicy() SandboxPolicy {
	return SandboxPolicy{Type: SandboxPolicyTypeReadOnly}
}

// ExternalSandboxPolicy uses an externally managed sandbox.
func ExternalSandboxPolicy() SandboxPolicy {
	return SandboxPolicy{Type: SandboxPolicyTypeExternalSandbox}
}

// WorkspaceWritePolicy writes only inside the workspace. Set WritableRoots and the Exclude*
// fields on the returned value to widen or narrow it.
func WorkspaceWritePolicy() SandboxPolicy {
	return SandboxPolicy{Type: SandboxPolicyTypeWorkspaceWrite}
}

// SandboxPolicyFromMode maps a SandboxMode onto the equivalent policy object.
//
// The two are different types upstream with different value spellings, so this conversion is
// not cosmetic: it is what stops a mode from being sent where a policy object is required.
func SandboxPolicyFromMode(m SandboxMode) *SandboxPolicy {
	policy := DangerFullAccessPolicy()
	switch m {
	case SandboxModeReadOnly:
		policy = ReadOnlyPolicy()
	case SandboxModeWorkspaceWrite:
		policy = WorkspaceWritePolicy()
	}
	return &policy
}

type TurnStartParams struct {
	DisabledPluginIDs  []string        `json:"disabledPluginIds,omitempty"`
	ParentTurnID       string          `json:"parentTurnId,omitempty"`
	RootTurnID         string          `json:"rootTurnId,omitempty"`
	ServiceTierForTurn string          `json:"serviceTierForTurn,omitempty"`
	ToolOutput         *TurnToolOutput `json:"toolOutput,omitempty"`
	TurnTrigger        string          `json:"turnTrigger,omitempty"`
	Personality        *Personality    `json:"personality,omitempty"`
	ThreadID           string          `json:"threadId"`
	// Input is required upstream and is an array of tagged objects, not a bare string. Use
	// TextInput for the common case, or build the elements directly.
	Input               []UserInput `json:"input"`
	ClientUserMessageID string      `json:"clientUserMessageId,omitempty"`
	CWD                 string      `json:"cwd,omitempty"`
	// ApprovalPolicy overrides the approval policy for this turn and onwards.
	ApprovalPolicy *AskForApproval `json:"approvalPolicy,omitempty"`
	// ApprovalsReviewer routes approval requests to a reviewer. This is where `auto_review`
	// belongs -- it is an ApprovalsReviewer value, not an approval policy.
	ApprovalsReviewer *ApprovalsReviewer `json:"approvalsReviewer,omitempty"`
	// SandboxPolicy must be a tagged OBJECT upstream, not a mode string: sending
	// "workspace-write" is rejected, and the discriminators are the camelCase
	// readOnly/workspaceWrite/dangerFullAccess -- not the SandboxMode spellings.
	// Use the SandboxPolicy constructors.
	SandboxPolicy     *SandboxPolicy  `json:"sandboxPolicy,omitempty"`
	Permissions       []string        `json:"permissions,omitempty"`
	Model             string          `json:"model,omitempty"`
	ServiceTier       string          `json:"serviceTier,omitempty"`
	Effort            string          `json:"effort,omitempty"`
	Summary           string          `json:"summary,omitempty"`
	OutputSchema      json.RawMessage `json:"outputSchema,omitempty"`
	CollaborationMode string          `json:"collaborationMode,omitempty"`
	MultiAgentMode    string          `json:"multiAgentMode,omitempty"`
}

// --- Thread fork / list / archive / setName / rollback ---

type ThreadListResponse struct {
	Threads []Thread `json:"threads"`
	Cursor  string   `json:"cursor,omitempty"`
}

type ThreadSetNameParams struct {
	ThreadID string `json:"threadId"`
	Name     string `json:"name"`
}

// ThreadRevertParams excludes beforeTurnID, together with every later turn, from the
// thread's replacement history.
type ThreadRevertParams struct {
	ThreadID     string `json:"threadId"`
	BeforeTurnID string `json:"beforeTurnId"`
}

// ThreadRevertResponse returns the updated thread metadata plus cursors for hydrating the
// retained history. `Thread.Turns` is always empty here: page it back with
// thread/turns/list (via TurnsBackwardsCursor) and thread/items/list.
type ThreadRevertResponse struct {
	Thread               Thread  `json:"thread"`
	TurnsBackwardsCursor *string `json:"turnsBackwardsCursor,omitempty"`
	ItemsBackwardsCursor *string `json:"itemsBackwardsCursor,omitempty"`
}

// --- Turn steer ---

// TurnSteerParams adds input to a turn that is already running.
//
// ExpectedTurnID is REQUIRED upstream. The field used to be named TurnID and was sent as
// "turnId", which upstream does not define on this request -- so the required expectedTurnId
// was omitted entirely and every steer was rejected. It had no omitempty, so the wrong field
// was always sent.
type TurnSteerParams struct {
	ThreadID string `json:"threadId"`
	// ExpectedTurnID is the turn this input is steered into. Required.
	ExpectedTurnID string `json:"expectedTurnId"`
	// Input is []UserInput for the same reason as TurnStartParams.Input.
	Input               []UserInput `json:"input"`
	ClientUserMessageID string      `json:"clientUserMessageId,omitempty"`
}

// --- Review ---

// ReviewStartParams starts a review of a thread.
//
// `target` is REQUIRED upstream and says what to review. It was previously absent, so the
// SDK sent {threadId, turnId} and the server rejected every review/start; `turnId` was an
// invented field with no upstream counterpart and is gone with it.
type ReviewStartParams struct {
	ThreadID string `json:"threadId"`
	// Target is required. Use one of the ReviewTarget constructors below.
	Target ReviewTarget `json:"target"`
	// Delivery defaults to inline upstream.
	Delivery *ReviewDelivery `json:"delivery,omitempty"`
}

// ReviewDelivery admits only `inline`: upstream removed `detached` in codex 0.166.0
// (protocol/v2/review.rs). A review that needs its own thread now starts one and reviews
// inline there, so the removed value is rejected by the server rather than deprecated.

// UncommittedChangesTarget reviews the working tree: staged, unstaged and untracked files.
func UncommittedChangesTarget() ReviewTarget {
	return ReviewTarget{Type: ReviewTargetTypeUncommittedChanges}
}

// BaseBranchTarget reviews everything since the given base branch.
func BaseBranchTarget(branch string) ReviewTarget {
	return ReviewTarget{Type: ReviewTargetTypeBaseBranch, Branch: branch}
}

// CommitTarget reviews a single commit. title is optional context for the UI.
//
// A nil title and an empty title are the same on the wire: the generated field is a plain
// string with omitempty, so neither is sent. (Upstream declares `title` as string|null, which
// a Go string cannot distinguish.)
func CommitTarget(sha string, title *string) ReviewTarget {
	target := ReviewTarget{Type: ReviewTargetTypeCommit, Sha: sha}
	if title != nil {
		target.Title = *title
	}
	return target
}

// CustomTarget reviews according to free-form instructions.
func CustomTarget(instructions string) ReviewTarget {
	return ReviewTarget{Type: ReviewTargetTypeCustom, Instructions: instructions}
}

// --- Turn diff ---
//
// NOTE: there is no `turn/diff` request upstream. The turn's aggregated diff is only ever
// PUSHED, via the `turn/diff/updated` notification (TurnDiffUpdatedEvent). Per-file diffs
// are pullable from ThreadItem fileChange entries. The old pull-style TurnDiffRequest /
// TurnDiffResult pair was removed accordingly (see plan T1.5).

// --- Skills ---

const ()

// SkillInterface holds UI-facing metadata for a skill (display name, icon, etc.).
// SkillToolDependency describes a tool dependency declared by a skill.
type SkillToolDependency struct {
	Type        string `json:"type"`
	Value       string `json:"value"`
	Command     string `json:"command,omitempty"`
	Description string `json:"description,omitempty"`
	Transport   string `json:"transport,omitempty"`
	URL         string `json:"url,omitempty"`
}

// SkillMetadata is the full metadata for a skill (name, path, scope, etc.).
// SkillSummary is a lighter view of a skill (no path or scope required).
type SkillSummary struct {
	Name             string          `json:"name"`
	Description      string          `json:"description"`
	Enabled          bool            `json:"enabled"`
	Path             string          `json:"path,omitempty"`
	ShortDescription string          `json:"shortDescription,omitempty"`
	Interface        *SkillInterface `json:"interface,omitempty"`
}

// SkillsListEntry groups skills and errors for a single cwd.
type SkillsListEntry struct {
	CWD    string           `json:"cwd"`
	Skills []SkillMetadata  `json:"skills"`
	Errors []SkillErrorInfo `json:"errors"`
}

// SkillsChangedNotification is sent when watched skill files change on disk.
type SkillsChangedNotification struct{}

// SkillsConfigWriteParams enables or disables a skill by name or path.
type SkillsConfigWriteParams struct {
	Enabled bool   `json:"enabled"`
	Name    string `json:"name,omitempty"`
	Path    string `json:"path,omitempty"`
}

// SkillsExtraRootsSetParams sets extra filesystem roots to scan for skills.
type SkillsExtraRootsSetParams struct {
	ExtraRoots []string `json:"extraRoots"`
}

// SkillsExtraRootsSetResponse is the empty response for skills/extraRoots/set.
type SkillsExtraRootsSetResponse struct{}

// --- ThreadGoal ---

const ()

// ThreadGoal tracks a goal/objective set for a thread, including usage budgets.
type ThreadGoal struct {
	ThreadID        string           `json:"threadId"`
	Objective       string           `json:"objective"`
	Status          ThreadGoalStatus `json:"status"`
	CreatedAt       int64            `json:"createdAt"`
	UpdatedAt       int64            `json:"updatedAt"`
	TimeUsedSeconds int64            `json:"timeUsedSeconds"`
	TokensUsed      int64            `json:"tokensUsed"`
	TokenBudget     *int64           `json:"tokenBudget,omitempty"`
}

// ThreadGoalUpdatedNotification is emitted when a thread's goal is created or updated.
type ThreadGoalUpdatedNotification struct {
	ThreadID string     `json:"threadId"`
	TurnID   string     `json:"turnId,omitempty"`
	Goal     ThreadGoal `json:"goal"`
}
