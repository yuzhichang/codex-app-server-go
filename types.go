// Package codexgo provides a compact client for the Codex app-server.
package codexgo

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/yuzhichang/codex-app-server-go/internal/protocol"
	schematypes "github.com/yuzhichang/codex-app-server-go/internal/protocol/schema"
	"github.com/yuzhichang/codex-app-server-go/internal/transport"
)

type (
	CommandAction                    = schematypes.CommandAction
	DynamicToolCallOutputContentItem = schematypes.DynamicToolCallOutputContentItem
	ThreadStartSource                = schematypes.ThreadStartSource
	Personality                      = schematypes.Personality
	FunctionCallOutputBody           = schematypes.FunctionCallOutputBody
	FunctionCallOutputContentItem    = schematypes.FunctionCallOutputContentItem

	ThreadTurnsListTurn        = schematypes.ThreadTurnsListTurn
	ThreadItemOutputDeferral   = schematypes.ThreadItemOutputDeferral
	ProviderSettings           = schematypes.ProviderSettings
	ProviderSettingsPatch      = schematypes.ProviderSettingsPatch
	ModelProviderSummary       = schematypes.ModelProviderSummary
	GatewayOAuthLoginParams    = schematypes.GatewayOAuthLoginParams
	GatewayOAuthReadParams     = schematypes.GatewayOAuthReadParams
	GatewayOAuthPrompt         = schematypes.GatewayOAuthPrompt
	GatewayOAuthTarget         = schematypes.GatewayOAuthTarget
	GatewayOAuthStatus         = schematypes.GatewayOAuthStatus
	ModelListParams            = schematypes.ModelListParams
	ModelListResponse          = schematypes.ModelListResponse
	GetAccountRateLimitsParams = schematypes.GetAccountRateLimitsParams
	AccountUpdateReason        = schematypes.AccountUpdateReason
	AccountSecuritySetupNotice = schematypes.AccountSecuritySetupNotice
	AccountSecuritySetupAction = schematypes.AccountSecuritySetupAction
	LoginAccountParams         = schematypes.LoginAccountParams
	LoginAccountResponse       = schematypes.LoginAccountResponse
	LoginAppBrand              = schematypes.LoginAppBrand
	ModelAccessPrograms        = schematypes.ModelAccessPrograms
	DaybreakAvailability       = schematypes.DaybreakAvailability
	AgentMessageModeration     = schematypes.AgentMessageModeration
	AgentMessageDisplay        = schematypes.AgentMessageDisplay
	TurnToolOutput             = schematypes.TurnToolOutput
	ModelInfo                  = schematypes.Model
	BedrockProviderId          = schematypes.BedrockProviderId
	GatewayAuth                = schematypes.GatewayAuth

	ClientInfo                 = schematypes.ClientInfo
	InitializeCapabilities     = schematypes.InitializeCapabilities
	InitializeParams           = schematypes.InitializeParams
	InitializeResponse         = schematypes.InitializeResponse
	ThreadStartParams          = schematypes.ThreadStartParams
	ThreadResumeParams         = schematypes.ThreadResumeParams
	ThreadReadParams           = schematypes.ThreadReadParams
	TurnStartParams            = schematypes.TurnStartParams
	TurnInterruptParams        = schematypes.TurnInterruptParams
	ThreadForkParams           = schematypes.ThreadForkParams
	ThreadListParams           = schematypes.ThreadListParams
	ThreadArchiveParams        = schematypes.ThreadArchiveParams
	ThreadUnarchiveParams      = schematypes.ThreadUnarchiveParams
	ThreadSetNameParams        = schematypes.ThreadSetNameParams
	ThreadRevertParams         = schematypes.ThreadRevertParams
	ThreadRevertResponse       = schematypes.ThreadRevertResponse
	TurnSteerParams            = schematypes.TurnSteerParams
	ReviewStartParams          = schematypes.ReviewStartParams
	ThreadListCwdFilter        = schematypes.ThreadListCwdFilter
	ForcedChatgptWorkspaceIds  = schematypes.ForcedChatgptWorkspaceIds
	ConfigEdit                 = schematypes.ConfigEdit
	ConfigLayer                = schematypes.ConfigLayer
	ThreadSourceKind           = schematypes.ThreadSourceKind
	ThreadItem                 = schematypes.ThreadItem
	McpResourceReadTarget      = schematypes.McpResourceReadTarget
	PluginListMarketplaceKind  = schematypes.PluginListMarketplaceKind
	PluginShareDiscoverability = schematypes.PluginShareDiscoverability
	SortDirection              = schematypes.SortDirection
	ThreadSortKey              = schematypes.ThreadSortKey
	ThreadSource               = schematypes.ThreadSource
	SandboxPolicy              = schematypes.SandboxPolicy
	UserInput                  = schematypes.UserInput
	TextElement                = schematypes.TextElement
	ImageDetail                = schematypes.ImageDetail
	ReviewStartResponse        = schematypes.ReviewStartResponse
	TurnSteerResponse          = schematypes.TurnSteerResponse
	ReviewTarget               = schematypes.ReviewTarget
	ReviewDelivery             = schematypes.ReviewDelivery
	Thread                     = protocol.Thread
	Turn                       = protocol.Turn
	Item                       = protocol.Item
	ThreadStatus               = protocol.ThreadStatus
	ThreadActiveFlag           = protocol.ThreadActiveFlag
	TurnStatus                 = protocol.TurnStatus
	TurnItemsView              = protocol.TurnItemsView
	ItemKind                   = protocol.ItemKind
	ThreadTokenUsage           = protocol.ThreadTokenUsage
	TokenUsageBreakdown        = protocol.TokenUsageBreakdown
	TurnError                  = protocol.TurnError
	CodexErrorKind             = protocol.CodexErrorKind

	// Filesystem RPC types (fs/*).
	AbsolutePathBuf           = schematypes.AbsolutePathBuf
	FsReadFileParams          = schematypes.FsReadFileParams
	FsReadFileResponse        = schematypes.FsReadFileResponse
	FsWriteFileParams         = schematypes.FsWriteFileParams
	FsWriteFileResponse       = schematypes.FsWriteFileResponse
	FsCreateDirectoryParams   = schematypes.FsCreateDirectoryParams
	FsCreateDirectoryResponse = schematypes.FsCreateDirectoryResponse
	FsGetMetadataParams       = schematypes.FsGetMetadataParams
	FsGetMetadataResponse     = schematypes.FsGetMetadataResponse
	FsReadDirectoryParams     = schematypes.FsReadDirectoryParams
	FsReadDirectoryResponse   = schematypes.FsReadDirectoryResponse
	FsReadDirectoryEntry      = schematypes.FsReadDirectoryEntry
	FsRemoveParams            = schematypes.FsRemoveParams
	FsRemoveResponse          = schematypes.FsRemoveResponse
	FsCopyParams              = schematypes.FsCopyParams
	FsCopyResponse            = schematypes.FsCopyResponse
	FsWatchParams             = schematypes.FsWatchParams
	FsWatchResponse           = schematypes.FsWatchResponse
	FsUnwatchParams           = schematypes.FsUnwatchParams
	FsUnwatchResponse         = schematypes.FsUnwatchResponse
	// NOTE: FsChangedEvent already exists in events_extra.go (it is one of the
	// notifications wired before the fs/* RPCs were). Do not re-alias it here.

	// MCP lifecycle RPC types (mcpServer/*). Names follow upstream exactly --
	// `ListMcpServerStatusParams` and `McpResourceReadParams` keep their upstream
	// prefixes rather than being renamed for local taste.
	McpServerOauthLoginParams        = schematypes.McpServerOauthLoginParams
	McpServerOauthLoginResponse      = schematypes.McpServerOauthLoginResponse
	ListMcpServerStatusParams        = schematypes.ListMcpServerStatusParams
	ListMcpServerStatusResponse      = schematypes.ListMcpServerStatusResponse
	McpServerStatus                  = schematypes.McpServerStatus
	McpServerStatusDetail            = schematypes.McpServerStatusDetail
	McpResourceReadParams            = schematypes.McpResourceReadParams
	McpResourceReadResponse          = schematypes.McpResourceReadResponse
	McpServerToolCallParams          = schematypes.McpServerToolCallParams
	McpServerToolCallResponse        = schematypes.McpServerToolCallResponse
	McpServerRefreshResponse         = schematypes.McpServerRefreshResponse
	McpServerStartupState            = schematypes.McpServerStartupState
	McpServerStartupFailureReason    = schematypes.McpServerStartupFailureReason
	McpAuthStatus                    = schematypes.McpAuthStatus
	McpServerConnectionStatus        = schematypes.McpServerConnectionStatus
	McpServerOauthClientRegistration = schematypes.McpServerOauthClientRegistration
	McpToolCallResult                = schematypes.McpToolCallResult

	// Notification payload types (decoder targets).
	ThreadRevertedEvent                  = schematypes.ThreadRevertedNotification
	ThreadAttachmentUpdatedEvent         = schematypes.ThreadAttachmentUpdatedNotification
	AccountGatewayOAuthChangedEvent      = schematypes.GatewayOAuthChangedNotification
	FuzzyFileSearchSessionUpdatedEvent   = schematypes.FuzzyFileSearchSessionUpdatedNotification
	FuzzyFileSearchSessionCompletedEvent = schematypes.FuzzyFileSearchSessionCompletedNotification
	ModelSafetyBufferingUpdatedEvent     = schematypes.ModelSafetyBufferingUpdatedNotification

	// Both auth-recovery notifications share ONE payload type, which carries no
	// started/completed discriminator (message/provider/threadId/turnId only). The wire
	// method name is the only way to tell the two events apart, which is why both aliases
	// below point at the same Go type.
	ModelProviderAuthRecoveryStartedEvent   = schematypes.AuthRecoveryNotification
	ModelProviderAuthRecoveryCompletedEvent = schematypes.AuthRecoveryNotification

	// Config RPC types. Upstream names, replacing the SDK's former hand-written
	// ConfigReadRequest / ConfigReadResult / ConfigValueWriteRequest / ConfigBatchWriteRequest.
	Config                 = schematypes.Config
	ConfigReadParams       = schematypes.ConfigReadParams
	ConfigReadResponse     = schematypes.ConfigReadResponse
	ConfigLayerMetadata    = schematypes.ConfigLayerMetadata
	ConfigValueWriteParams = schematypes.ConfigValueWriteParams
	ConfigBatchWriteParams = schematypes.ConfigBatchWriteParams
	ConfigWriteResponse    = schematypes.ConfigWriteResponse
	MergeStrategy          = schematypes.MergeStrategy
	// NOTE: McpServerOauthLoginCompletedEvent and McpServerStatusUpdatedEvent already
	// exist in events_extra.go. Do not re-alias them here.

	// Plugin / marketplace RPC types.
	MarketplaceAddParams             = schematypes.MarketplaceAddParams
	MarketplaceAddResponse           = schematypes.MarketplaceAddResponse
	MarketplaceRemoveParams          = schematypes.MarketplaceRemoveParams
	MarketplaceRemoveResponse        = schematypes.MarketplaceRemoveResponse
	MarketplaceUpgradeParams         = schematypes.MarketplaceUpgradeParams
	MarketplaceUpgradeResponse       = schematypes.MarketplaceUpgradeResponse
	PluginListParams                 = schematypes.PluginListParams
	PluginListResponse               = schematypes.PluginListResponse
	PluginInstalledParams            = schematypes.PluginInstalledParams
	PluginInstalledResponse          = schematypes.PluginInstalledResponse
	PluginReconcileParams            = schematypes.PluginReconcileParams
	PluginReconcileResponse          = schematypes.PluginReconcileResponse
	PluginReadParams                 = schematypes.PluginReadParams
	PluginReadResponse               = schematypes.PluginReadResponse
	PluginSkillReadParams            = schematypes.PluginSkillReadParams
	PluginSkillReadResponse          = schematypes.PluginSkillReadResponse
	PluginShareUpdateDiscoverability = schematypes.PluginShareUpdateDiscoverability
	PluginSummary                    = schematypes.PluginSummary
	PluginDetail                     = schematypes.PluginDetail
	PluginShareSaveParams            = schematypes.PluginShareSaveParams
	PluginShareSaveResponse          = schematypes.PluginShareSaveResponse
	PluginShareUpdateTargetsParams   = schematypes.PluginShareUpdateTargetsParams
	PluginShareUpdateTargetsResponse = schematypes.PluginShareUpdateTargetsResponse
	PluginShareListParams            = schematypes.PluginShareListParams
	PluginShareListResponse          = schematypes.PluginShareListResponse
	PluginShareCheckoutParams        = schematypes.PluginShareCheckoutParams
	PluginShareCheckoutResponse      = schematypes.PluginShareCheckoutResponse
	PluginShareDeleteParams          = schematypes.PluginShareDeleteParams
	PluginShareDeleteResponse        = schematypes.PluginShareDeleteResponse
	PluginShareTarget                = schematypes.PluginShareTarget
	PluginInstallParams              = schematypes.PluginInstallParams
	PluginInstallResponse            = schematypes.PluginInstallResponse
	PluginUninstallParams            = schematypes.PluginUninstallParams
	PluginUninstallResponse          = schematypes.PluginUninstallResponse

	// App registry RPC types. Upstream prefixes these with "Apps", not "App".
	AppsListParams        = schematypes.AppsListParams
	AppsListResponse      = schematypes.AppsListResponse
	AppsInstalledParams   = schematypes.AppsInstalledParams
	AppsInstalledResponse = schematypes.AppsInstalledResponse
	AppsReadParams        = schematypes.AppsReadParams
	AppsReadResponse      = schematypes.AppsReadResponse
)

const (
	GatewayOAuthStatusNotReady                     = schematypes.GatewayOAuthStatusNotReady
	GatewayOAuthStatusStarted                      = schematypes.GatewayOAuthStatusStarted
	GatewayOAuthStatusSucceeded                    = schematypes.GatewayOAuthStatusSucceeded
	GatewayOAuthStatusFailed                       = schematypes.GatewayOAuthStatusFailed
	ProviderSettingsTypeOpenai                     = schematypes.ProviderSettingsTypeOpenai
	ProviderSettingsTypeCustomGateway              = schematypes.ProviderSettingsTypeCustomGateway
	ProviderSettingsTypeBedrock                    = schematypes.ProviderSettingsTypeBedrock
	ProviderSettingsTypeGcp                        = schematypes.ProviderSettingsTypeGcp
	AgentMessageDisplayModeShow                    = schematypes.AgentMessageDisplayModeShow
	AgentMessageDisplayModeHide                    = schematypes.AgentMessageDisplayModeHide
	AgentMessageDisplayModeBlock                   = schematypes.AgentMessageDisplayModeBlock
	DaybreakAvailabilityAvailable                  = schematypes.DaybreakAvailabilityAvailable
	DaybreakAvailabilityEnrollmentRequired         = schematypes.DaybreakAvailabilityEnrollmentRequired
	DaybreakAvailabilityUnavailableForModel        = schematypes.DaybreakAvailabilityUnavailableForModel
	DaybreakAvailabilityDefault                    = schematypes.DaybreakAvailabilityDefault
	CommandActionTypeRead                          = schematypes.CommandActionTypeRead
	CommandActionTypeListFiles                     = schematypes.CommandActionTypeListFiles
	CommandActionTypeSearch                        = schematypes.CommandActionTypeSearch
	CommandActionTypeUnknown                       = schematypes.CommandActionTypeUnknown
	LoginAccountParamsTypeAPIKey                   = schematypes.LoginAccountParamsTypeAPIKey
	LoginAccountParamsTypeChatgpt                  = schematypes.LoginAccountParamsTypeChatgpt
	LoginAccountParamsTypeChatgptDeviceCode        = schematypes.LoginAccountParamsTypeChatgptDeviceCode
	LoginAccountParamsTypeChatgptAuthTokens        = schematypes.LoginAccountParamsTypeChatgptAuthTokens
	McpServerElicitationModeURL                    = protocol.McpServerElicitationModeURL
	McpServerElicitationModeOpenAIFormV2           = protocol.McpServerElicitationModeOpenAIFormV2
	ThreadStartSourceStartup                       = schematypes.ThreadStartSourceStartup
	ThreadStartSourceClear                         = schematypes.ThreadStartSourceClear
	DynamicToolCallOutputContentItemTypeInputText  = schematypes.DynamicToolCallOutputContentItemTypeInputText
	DynamicToolCallOutputContentItemTypeInputImage = schematypes.DynamicToolCallOutputContentItemTypeInputImage
	DynamicToolCallOutputContentItemTypeInputAudio = schematypes.DynamicToolCallOutputContentItemTypeInputAudio

	GatewayAuthModeNone                 = schematypes.GatewayAuthModeNone
	GatewayAuthModeEnvironmentVariable  = schematypes.GatewayAuthModeEnvironmentVariable
	GatewayAuthModeExternallyConfigured = schematypes.GatewayAuthModeExternallyConfigured

	ProviderSettingsPatchTypeCustomGateway        = schematypes.ProviderSettingsPatchTypeCustomGateway
	ProviderSettingsPatchTypeBedrock              = schematypes.ProviderSettingsPatchTypeBedrock
	ProviderSettingsPatchTypeGcp                  = schematypes.ProviderSettingsPatchTypeGcp
	GatewayOAuthTargetKindConfigServer            = schematypes.GatewayOAuthTargetKindConfigServer
	AccountUpdateReasonWorkspaceRoutingReady      = schematypes.AccountUpdateReasonWorkspaceRoutingReady
	AccountUpdateReasonUnknown                    = schematypes.AccountUpdateReasonUnknown
	LoginAccountParamsTypeAmazonBedrock           = schematypes.LoginAccountParamsTypeAmazonBedrock
	LoginAccountParamsTypeAmazonBedrockAccessKeys = schematypes.LoginAccountParamsTypeAmazonBedrockAccessKeys
	BedrockProviderAmazonBedrock                  = schematypes.BedrockProviderIdAmazonBedrock
	BedrockProviderAmazonBedrockRuntime           = schematypes.BedrockProviderIdAmazonBedrockRuntime

	ThreadStatusNotLoaded   = protocol.ThreadStatusNotLoaded
	ThreadStatusIdle        = protocol.ThreadStatusIdle
	ThreadStatusSystemError = protocol.ThreadStatusSystemError
	ThreadStatusActive      = protocol.ThreadStatusActive
)

const (
	ThreadActiveFlagWaitingOnApproval  = protocol.ThreadActiveFlagWaitingOnApproval
	ThreadActiveFlagWaitingOnUserInput = protocol.ThreadActiveFlagWaitingOnUserInput
)

// MCP enum values. A type alias does not carry its constants, so every enum the SDK
// re-exports needs its values re-exported here too.
const (
	McpAuthStatusUnknown     = schematypes.McpAuthStatusUnknown
	McpAuthStatusUnsupported = schematypes.McpAuthStatusUnsupported
	McpAuthStatusNotLoggedIn = schematypes.McpAuthStatusNotLoggedIn
	McpAuthStatusBearerToken = schematypes.McpAuthStatusBearerToken
	McpAuthStatusOAuth       = schematypes.McpAuthStatusOAuth

	McpServerStartupStateStarting  = schematypes.McpServerStartupStateStarting
	McpServerStartupStateReady     = schematypes.McpServerStartupStateReady
	McpServerStartupStateFailed    = schematypes.McpServerStartupStateFailed
	McpServerStartupStateCancelled = schematypes.McpServerStartupStateCancelled

	McpServerStatusDetailFull             = schematypes.McpServerStatusDetailFull
	McpServerStatusDetailToolsAndAuthOnly = schematypes.McpServerStatusDetailToolsAndAuthOnly

	McpServerConnectionStatusNotStarted             = schematypes.McpServerConnectionStatusNotStarted
	McpServerConnectionStatusStarting               = schematypes.McpServerConnectionStatusStarting
	McpServerConnectionStatusConnected              = schematypes.McpServerConnectionStatusConnected
	McpServerConnectionStatusAuthenticationRequired = schematypes.McpServerConnectionStatusAuthenticationRequired
	McpServerConnectionStatusFailed                 = schematypes.McpServerConnectionStatusFailed
	McpServerConnectionStatusCancelled              = schematypes.McpServerConnectionStatusCancelled
	McpServerConnectionStatusDisabled               = schematypes.McpServerConnectionStatusDisabled

	// Plugin sharing enum values. Note the wire values are SCREAMING_CASE upstream, so the
	// constants keep that shape rather than being re-cased locally.
	PluginShareUpdateDiscoverabilityUNLISTED = schematypes.PluginShareUpdateDiscoverabilityUNLISTED

	// Config merge strategies (upstream enum values).
	// Review target discriminators and delivery values. A type alias does not carry its
	// constants, so the enum values have to be re-exported explicitly.
	ReviewTargetTypeUncommittedChanges = schematypes.ReviewTargetTypeUncommittedChanges
	ReviewTargetTypeBaseBranch         = schematypes.ReviewTargetTypeBaseBranch
	ReviewTargetTypeCommit             = schematypes.ReviewTargetTypeCommit
	ReviewTargetTypeCustom             = schematypes.ReviewTargetTypeCustom

	ReviewDeliveryInline = schematypes.ReviewDeliveryInline

	// SandboxPolicy discriminators (note the camelCase spellings, which differ from the
	// SandboxMode values they correspond to).
	SandboxPolicyTypeDangerFullAccess = schematypes.SandboxPolicyTypeDangerFullAccess
	SandboxPolicyTypeReadOnly         = schematypes.SandboxPolicyTypeReadOnly
	SandboxPolicyTypeExternalSandbox  = schematypes.SandboxPolicyTypeExternalSandbox
	SandboxPolicyTypeWorkspaceWrite   = schematypes.SandboxPolicyTypeWorkspaceWrite

	// UserInput discriminators, matching the upstream variant tags.
	UserInputTypeText       = schematypes.UserInputTypeText
	UserInputTypeImage      = schematypes.UserInputTypeImage
	UserInputTypeLocalImage = schematypes.UserInputTypeLocalImage
	UserInputTypeAudio      = schematypes.UserInputTypeAudio
	UserInputTypeLocalAudio = schematypes.UserInputTypeLocalAudio
	UserInputTypeSkill      = schematypes.UserInputTypeSkill
	UserInputTypeMention    = schematypes.UserInputTypeMention

	// ThreadSourceKind values.
	ThreadSourceKindSubAgentThreadSpawn = schematypes.ThreadSourceKindSubAgentThreadSpawn

	// PluginListMarketplaceKind values.
	PluginListMarketplaceKindLocal              = schematypes.PluginListMarketplaceKindLocal
	PluginListMarketplaceKindVertical           = schematypes.PluginListMarketplaceKindVertical
	PluginListMarketplaceKindWorkspaceDirectory = schematypes.PluginListMarketplaceKindWorkspaceDirectory
	PluginListMarketplaceKindSharedWithMe       = schematypes.PluginListMarketplaceKindSharedWithMe
	PluginListMarketplaceKindCreatedByMeRemote  = schematypes.PluginListMarketplaceKindCreatedByMeRemote

	// PluginShareDiscoverability values.
	PluginShareDiscoverabilityLISTED   = schematypes.PluginShareDiscoverabilityLISTED
	PluginShareDiscoverabilityUNLISTED = schematypes.PluginShareDiscoverabilityUNLISTED
	PluginShareDiscoverabilityPRIVATE  = schematypes.PluginShareDiscoverabilityPRIVATE

	// SortDirection values.
	SortDirectionAsc  = schematypes.SortDirectionAsc
	SortDirectionDesc = schematypes.SortDirectionDesc

	// ThreadSortKey values.
	ThreadSortKeyCreatedAt       = schematypes.ThreadSortKeyCreatedAt
	ThreadSortKeyUpdatedAt       = schematypes.ThreadSortKeyUpdatedAt
	ThreadSortKeyRecencyAt       = schematypes.ThreadSortKeyRecencyAt
	ThreadSortKeySectionPosition = schematypes.ThreadSortKeySectionPosition
	MergeStrategyReplace         = schematypes.MergeStrategyReplace
	MergeStrategyUpsert          = schematypes.MergeStrategyUpsert

	// MCP elicitation enum values. A type alias does not carry its constants, so the
	// action and mode values have to be re-exported explicitly.
	McpServerElicitationActionAccept  = protocol.McpServerElicitationActionAccept
	McpServerElicitationActionDecline = protocol.McpServerElicitationActionDecline
	McpServerElicitationActionCancel  = protocol.McpServerElicitationActionCancel

	McpServerElicitationModeForm             = protocol.McpServerElicitationModeForm
	McpServerElicitationModeOpenAIForm       = protocol.McpServerElicitationModeOpenAIForm
	McpServerElicitationModeUserVerification = protocol.McpServerElicitationModeUserVerification

	// ChatGPT auth token refresh reasons (server -> client request).
	ChatgptAuthTokensRefreshReasonUnauthorized = protocol.ChatgptAuthTokensRefreshReasonUnauthorized

	PluginShareUpdateDiscoverabilityPRIVATE = schematypes.PluginShareUpdateDiscoverabilityPRIVATE
	PluginShareUpdateDiscoverabilityLISTED  = schematypes.PluginShareUpdateDiscoverabilityLISTED
)

const (
	TurnStatusCompleted   = protocol.TurnStatusCompleted
	TurnStatusInterrupted = protocol.TurnStatusInterrupted
	TurnStatusFailed      = protocol.TurnStatusFailed
	TurnStatusInProgress  = protocol.TurnStatusInProgress
)

const (
	TurnItemsViewNotLoaded = protocol.TurnItemsViewNotLoaded
	TurnItemsViewSummary   = protocol.TurnItemsViewSummary
	TurnItemsViewFull      = protocol.TurnItemsViewFull
)

const (
	ItemKindUserMessage         = protocol.ItemKindUserMessage
	ItemKindHookPrompt          = protocol.ItemKindHookPrompt
	ItemKindAgentMessage        = protocol.ItemKindAgentMessage
	ItemKindPlan                = protocol.ItemKindPlan
	ItemKindReasoning           = protocol.ItemKindReasoning
	ItemKindCommandExecution    = protocol.ItemKindCommandExecution
	ItemKindFileChange          = protocol.ItemKindFileChange
	ItemKindMCPToolCall         = protocol.ItemKindMCPToolCall
	ItemKindDynamicToolCall     = protocol.ItemKindDynamicToolCall
	ItemKindCollabAgentToolCall = protocol.ItemKindCollabAgentToolCall
	ItemKindSubAgentActivity    = protocol.ItemKindSubAgentActivity
	ItemKindWebSearch           = protocol.ItemKindWebSearch
	ItemKindImageView           = protocol.ItemKindImageView
	ItemKindSleep               = protocol.ItemKindSleep
	ItemKindImageGeneration     = protocol.ItemKindImageGeneration
	ItemKindEnteredReviewMode   = protocol.ItemKindEnteredReviewMode
	ItemKindExitedReviewMode    = protocol.ItemKindExitedReviewMode
	ItemKindContextCompaction   = protocol.ItemKindContextCompaction
)

// Approval policy and reviewer types, aliased from the schema package.
//
// These replace the former `ApprovalMode`, which mixed two upstream enums: it offered
// `deny_all` (defined in neither) and `auto_review` (an ApprovalsReviewer value) alongside
// `on-request` and `never`, so a caller could ask for an approval policy the server does not
// have. AskForApproval and ApprovalsReviewer are separate types upstream and are kept
// separate here.
type (
	AskForApproval         = schematypes.AskForApproval
	AskForApprovalGranular = schematypes.AskForApprovalGranular
	ApprovalsReviewer      = schematypes.ApprovalsReviewer
)

// AskForApproval policy values.
const (
	AskForApprovalUntrusted = schematypes.AskForApprovalUntrusted
	AskForApprovalOnRequest = schematypes.AskForApprovalOnRequest
	AskForApprovalNever     = schematypes.AskForApprovalNever
)

// ApprovalsReviewer values. This is where `auto_review` belongs.
const (
	ApprovalsReviewerUser             = schematypes.ApprovalsReviewerUser
	ApprovalsReviewerAutoReview       = schematypes.ApprovalsReviewerAutoReview
	ApprovalsReviewerGuardianSubagent = schematypes.ApprovalsReviewerGuardianSubagent
)

// SandboxMode is a typed sandbox policy. The string values match the wire values the
// app-server expects.
//
// This is an alias of the schema-derived type, not a second declaration: the two were
// separate types with identical values, which meant a *SandboxMode could not be passed
// between them. Aliasing also keeps the type constructible from outside the module, which
// matters because the schema package is internal.
type SandboxMode = schematypes.SandboxMode

// SandboxMode values. The shorter names are kept because they are the ones callers already
// use; the schema-derived names are re-exported alongside them.
const (
	SandboxReadOnly       = schematypes.SandboxModeReadOnly
	SandboxWorkspaceWrite = schematypes.SandboxModeWorkspaceWrite
	SandboxFullAccess     = schematypes.SandboxModeDangerFullAccess
)

// CodexError wraps an RPCError and exposes the structured codexErrorInfo payload.
type CodexError struct {
	RPCCode        int
	RPCMessage     string
	ErrorType      string // codexErrorInfo.type  e.g. "HttpConnectionFailed"
	HTTPStatusCode int    // codexErrorInfo.httpStatusCode e.g. 429
	AdditionalInfo string // additionalDetails
}

func (e *CodexError) Error() string {
	if e.HTTPStatusCode != 0 {
		return fmt.Sprintf("codex error %d (HTTP %d): %s", e.RPCCode, e.HTTPStatusCode, e.RPCMessage)
	}
	return fmt.Sprintf("codex error %d: %s", e.RPCCode, e.RPCMessage)
}

// AsCodexError unwraps err into a *CodexError if the underlying cause is a
// transport.RPCError that carries a codexErrorInfo payload.
func AsCodexError(err error) (*CodexError, bool) {
	var rpcErr *transport.RPCError
	if !errors.As(err, &rpcErr) {
		return nil, false
	}
	ce := &CodexError{RPCCode: rpcErr.Code, RPCMessage: rpcErr.Message}
	if len(rpcErr.Data) > 0 {
		var envelope struct {
			CodexErrorInfo struct {
				Type           string `json:"type"`
				HTTPStatusCode int    `json:"httpStatusCode"`
			} `json:"codexErrorInfo"`
			AdditionalDetails string `json:"additionalDetails"`
		}
		if json.Unmarshal(rpcErr.Data, &envelope) == nil {
			ce.ErrorType = envelope.CodexErrorInfo.Type
			ce.HTTPStatusCode = envelope.CodexErrorInfo.HTTPStatusCode
			ce.AdditionalInfo = envelope.AdditionalDetails
		}
	}
	return ce, true
}

// IsRateLimited reports whether err is an HTTP 429 rate-limit error from Codex.
func IsRateLimited(err error) bool {
	ce, ok := AsCodexError(err)
	return ok && ce.HTTPStatusCode == 429
}

// IsUnauthorized reports whether err is an HTTP 401 authentication error.
func IsUnauthorized(err error) bool {
	ce, ok := AsCodexError(err)
	return ok && ce.HTTPStatusCode == 401
}

// IsInternalServerError reports whether err is an HTTP 500 from Codex.
func IsInternalServerError(err error) bool {
	ce, ok := AsCodexError(err)
	return ok && ce.HTTPStatusCode == 500
}

// IsHttpConnectionFailed reports whether err is a connection failure.
func IsHttpConnectionFailed(err error) bool {
	ce, ok := AsCodexError(err)
	return ok && ce.ErrorType == "HttpConnectionFailed"
}

// Provider-failure classification carried on a turn failure (`error.codexErrorInfo`). See the
// CodexErrorKind docs for the union shape and the kinds whose HTTP status is populated.
const (
	CodexErrorAPIKeySpendLimitExceeded       = protocol.CodexErrorAPIKeySpendLimitExceeded
	CodexErrorProjectSpendLimitExceeded      = protocol.CodexErrorProjectSpendLimitExceeded
	CodexErrorOrganizationSpendLimitExceeded = protocol.CodexErrorOrganizationSpendLimitExceeded
	CodexErrorBioPolicy                      = protocol.CodexErrorBioPolicy
	CodexErrorInferenceHookDenied            = protocol.CodexErrorInferenceHookDenied
	CodexErrorUnknown                        = protocol.CodexErrorUnknown
	CodexErrorOther                          = protocol.CodexErrorOther
	CodexErrorInternalServer                 = protocol.CodexErrorInternalServer
	CodexErrorServerOverloaded               = protocol.CodexErrorServerOverloaded
	CodexErrorTooManyFailedAttempts          = protocol.CodexErrorTooManyFailedAttempts
	CodexErrorHTTPConnectionFailed           = protocol.CodexErrorHTTPConnectionFailed
	CodexErrorResponseStreamConnectionFailed = protocol.CodexErrorResponseStreamConnectionFailed
	CodexErrorResponseStreamDisconnected     = protocol.CodexErrorResponseStreamDisconnected
	CodexErrorUnauthorized                   = protocol.CodexErrorUnauthorized
	CodexErrorBadRequest                     = protocol.CodexErrorBadRequest
	CodexErrorContextWindowExceeded          = protocol.CodexErrorContextWindowExceeded
	CodexErrorUsageLimitExceeded             = protocol.CodexErrorUsageLimitExceeded
	CodexErrorCyberPolicy                    = protocol.CodexErrorCyberPolicy
)

// ParseCodexErrorInfo decodes a raw `codexErrorInfo` value into its kind and HTTP status.
func ParseCodexErrorInfo(raw json.RawMessage) (CodexErrorKind, int) {
	return protocol.ParseCodexErrorInfo(raw)
}

// ClassifyTurnError classifies a failed turn's `error` payload: kind, HTTP status, message.
func ClassifyTurnError(t *Turn) (CodexErrorKind, int, string) {
	return protocol.ClassifyTurnError(t)
}

// Package codexgo provides a compact client for the Codex app-server.

// ReviewTarget constructors.
//
// ReviewTarget is a `type`-tagged union upstream. A type alias carries no functions, so these
// wrap the schema-package constructors to give callers a compile-time-complete way to build
// the required `target` field. Building the struct literally also works, but the zero value is
// not a valid target, which is how review/start came to omit it entirely.

// UncommittedChangesTarget reviews the working tree: staged, unstaged and untracked files.
func UncommittedChangesTarget() ReviewTarget { return schematypes.UncommittedChangesTarget() }

// BaseBranchTarget reviews everything since the given base branch.
func BaseBranchTarget(branch string) ReviewTarget { return schematypes.BaseBranchTarget(branch) }

// CommitTarget reviews a single commit. title is optional context for the UI.
func CommitTarget(sha string, title *string) ReviewTarget {
	return schematypes.CommitTarget(sha, title)
}

// CustomTarget reviews according to free-form instructions.
func CustomTarget(instructions string) ReviewTarget {
	return schematypes.CustomTarget(instructions)
}

// SandboxPolicy constructors. A type alias carries no functions, so these wrap the
// schema-package ones to give callers a way to build the tagged object the wire requires.
func DangerFullAccessPolicy() SandboxPolicy { return schematypes.DangerFullAccessPolicy() }

// ReadOnlyPolicy allows reads only.
func ReadOnlyPolicy() SandboxPolicy { return schematypes.ReadOnlyPolicy() }

// ExternalSandboxPolicy uses an externally managed sandbox.
func ExternalSandboxPolicy() SandboxPolicy { return schematypes.ExternalSandboxPolicy() }

// WorkspaceWritePolicy writes only inside the workspace. Set WritableRoots and the Exclude*
// fields on the returned value to widen or narrow it.
func WorkspaceWritePolicy() SandboxPolicy { return schematypes.WorkspaceWritePolicy() }

// SandboxPolicyFromMode maps a SandboxMode onto the equivalent policy object.
func SandboxPolicyFromMode(m SandboxMode) *SandboxPolicy { return schematypes.SandboxPolicyFromMode(m) }

// AskForApproval constructors. A type alias carries no functions, so these wrap the
// schema-package ones.
func ApprovalUntrusted() AskForApproval { return schematypes.ApprovalUntrusted() }

// ApprovalOnRequest asks for approval when the agent decides it needs it.
func ApprovalOnRequest() AskForApproval { return schematypes.ApprovalOnRequest() }

// ApprovalNever never asks for approval.
func ApprovalNever() AskForApproval { return schematypes.ApprovalNever() }

// ApprovalGranular asks for approval per category.
func ApprovalGranular(g AskForApprovalGranular) AskForApproval {
	return schematypes.ApprovalGranular(g)
}

// Ptr returns a pointer to v.
//
// The optional fields in the request params structs are pointers, because upstream
// distinguishes "absent" from "present". That makes struct literals awkward for the common
// case of just setting a value, so this keeps them readable:
//
//	codexgo.TurnStartParams{ApprovalPolicy: codexgo.Ptr(codexgo.ApprovalOnRequest())}
func Ptr[T any](v T) *T { return &v }

// ThreadListCwdFilterFromString selects the string arm: one working directory.
func ThreadListCwdFilterFromString(v string) ThreadListCwdFilter {
	return schematypes.ThreadListCwdFilterFromString(v)
}

// ThreadListCwdFilterFromList selects the array arm: several working directories.
func ThreadListCwdFilterFromList(v []string) ThreadListCwdFilter {
	return schematypes.ThreadListCwdFilterFromList(v)
}

// ForcedChatgptWorkspaceIdsFromString selects the string arm.
func ForcedChatgptWorkspaceIdsFromString(v string) ForcedChatgptWorkspaceIds {
	return schematypes.ForcedChatgptWorkspaceIdsFromString(v)
}

// ForcedChatgptWorkspaceIdsFromList selects the array arm.
func ForcedChatgptWorkspaceIdsFromList(v []string) ForcedChatgptWorkspaceIds {
	return schematypes.ForcedChatgptWorkspaceIdsFromList(v)
}
