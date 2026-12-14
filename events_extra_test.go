package codexgo

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/yuzhichang/codex-app-server-go/internal/protocol"
)

// TestDecodeExtraNotifications verifies every notification added in the
// notification-coverage phase decodes into its typed event (not the
// RawNotificationEvent fallback). This is a pure unit test — no binary needed.
func TestDecodeExtraNotifications(t *testing.T) {
	cases := []struct {
		method string
		raw    string
		want   any
	}{
		// NP1
		{protocol.MethodThreadDeleted, `{"threadId":"t1"}`, ThreadDeletedEvent{}},
		{protocol.MethodThreadSectionChanged, `{"threadId":"t1","sectionId":null}`, ThreadSectionChangedEvent{}},
		{protocol.MethodThreadNameUpdated, `{"threadId":"t1","threadName":"n"}`, ThreadNameUpdatedEvent{}},
		{protocol.MethodThreadCompacted, `{"threadId":"t1","turnId":"u1"}`, ThreadCompactedEvent{}},
		{protocol.MethodThreadSettingsUpdated, `{"threadId":"t1","threadSettings":{}}`, ThreadSettingsUpdatedEvent{}},
		{protocol.MethodAccountUpdated, `{"authMode":"apiKey"}`, AccountUpdatedEvent{}},
		{protocol.MethodAccountRateLimitsUpdated, `{"rateLimits":{}}`, AccountRateLimitsUpdatedEvent{}},
		// NP2
		{protocol.MethodWarning, `{"message":"w"}`, WarningEvent{}},
		{protocol.MethodConfigWarning, `{"summary":"s"}`, ConfigWarningEvent{}},
		{protocol.MethodDeprecationNotice, `{"summary":"s"}`, DeprecationNoticeEvent{}},
		{protocol.MethodGuardianWarning, `{"threadId":"t1","message":"m"}`, GuardianWarningEvent{}},
		{protocol.MethodWindowsWorldWritableWarning, `{"samplePaths":["a"],"extraCount":1}`, WindowsWorldWritableWarningEvent{}},
		{protocol.MethodWindowsSandboxSetupCompleted, `{"mode":"m","success":true}`, WindowsSandboxSetupCompletedEvent{}},
		{protocol.MethodModelRerouted, `{"threadId":"t1","turnId":"u1","fromModel":"a","toModel":"b"}`, ModelReroutedEvent{}},
		{protocol.MethodModelVerification, `{"threadId":"t1","turnId":"u1","verifications":[]}`, ModelVerificationEvent{}},
		{protocol.MethodTurnModerationMetadata, `{"threadId":"t1","turnId":"u1","metadata":{}}`, TurnModerationMetadataEvent{}},
		// NP3
		{protocol.MethodProcessExited, `{"processHandle":"p","exitCode":0}`, ProcessExitedEvent{}},
		{protocol.MethodProcessOutputDelta, `{"processHandle":"p","stream":"stdout","deltaBase64":"aGk="}`, ProcessOutputDeltaEvent{}},
		{protocol.MethodItemTerminalInteraction, `{"threadId":"t1","turnId":"u1","itemId":"i","processId":"p","stdin":"x"}`, TerminalInteractionEvent{}},
		{protocol.MethodItemMcpToolCallProgress, `{"threadId":"t1","turnId":"u1","itemId":"i","message":"m"}`, McpToolCallProgressEvent{}},
		{protocol.MethodHookStarted, `{"threadId":"t1","run":{}}`, HookStartedEvent{}},
		{protocol.MethodHookCompleted, `{"threadId":"t1","run":{}}`, HookCompletedEvent{}},
		{protocol.MethodRawResponseItemCompleted, `{"threadId":"t1","turnId":"u1","item":{}}`, RawResponseItemCompletedEvent{}},
		// NP4
		{protocol.MethodMcpServerStatusUpdated, `{"name":"s","status":"ready"}`, McpServerStatusUpdatedEvent{}},
		{protocol.MethodMcpServerOauthLoginCompleted, `{"name":"s","success":true}`, McpServerOauthLoginCompletedEvent{}},
		{protocol.MethodSkillsChanged, `{"forceRefetch":true}`, SkillsChangedEvent{}},
		{protocol.MethodFsChanged, `{"watchId":"w","changedPaths":["/a"]}`, FsChangedEvent{}},
		{protocol.MethodAppListUpdated, `{"data":[]}`, AppListUpdatedEvent{}},
		{protocol.MethodRemoteControlStatusChanged, `{"status":"connected","serverName":"s","installationId":"i"}`, RemoteControlStatusChangedEvent{}},
		{protocol.MethodExternalAgentConfigImportDone, `{"importId":"i","itemTypeResults":[]}`, ExternalAgentConfigImportCompletedEvent{}},
		{protocol.MethodExternalAgentConfigImportProg, `{"importId":"i","itemTypeResults":[]}`, ExternalAgentConfigImportProgressEvent{}},
		// NP5
		{protocol.MethodThreadRealtimeStarted, `{"threadId":"t1","version":"v1"}`, ThreadRealtimeStartedEvent{}},
		{protocol.MethodThreadRealtimeClosed, `{"threadId":"t1","reason":"done"}`, ThreadRealtimeClosedEvent{}},
		{protocol.MethodThreadRealtimeError, `{"threadId":"t1","message":"e"}`, ThreadRealtimeErrorEvent{}},
		{protocol.MethodThreadRealtimeItemAdded, `{"threadId":"t1","item":{}}`, ThreadRealtimeItemAddedEvent{}},
		{protocol.MethodThreadRealtimeSdp, `{"threadId":"t1","sdp":"v=0"}`, ThreadRealtimeSdpEvent{}},
		{protocol.MethodThreadRealtimeOutputAudio, `{"threadId":"t1","audio":{}}`, ThreadRealtimeOutputAudioDeltaEvent{}},
		{protocol.MethodThreadRealtimeTranscriptDelta, `{"threadId":"t1","role":"user","delta":"hi"}`, ThreadRealtimeTranscriptDeltaEvent{}},
		{protocol.MethodThreadRealtimeTranscriptDone, `{"threadId":"t1","role":"user","text":"hi"}`, ThreadRealtimeTranscriptDoneEvent{}},
	}

	if len(cases) != 39 {
		t.Fatalf("expected 39 notification cases, got %d", len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			ev := decodeEvent(tc.method, json.RawMessage(tc.raw), 0)
			if ev.Method != tc.method {
				t.Fatalf("method = %q, want %q", ev.Method, tc.method)
			}
			gotType := typeName(ev.Value)
			wantType := typeName(tc.want)
			if gotType != wantType {
				t.Fatalf("decoded type = %s, want %s (fell through to Raw?)", gotType, wantType)
			}
			if _, isRaw := ev.Value.(RawNotificationEvent); isRaw {
				t.Fatalf("method %q fell through to RawNotificationEvent", tc.method)
			}
		})
	}
}

func TestThreadSectionMoveAndRemoval(t *testing.T) {
	for _, section := range []string{"work", ""} {
		raw, err := json.Marshal(ThreadSectionMoveParams{ThreadID: "t", SectionID: section})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil || fields["sectionId"] == nil {
			t.Fatalf("missing sectionId: %s", raw)
		}
		change := decodeEvent(protocol.MethodThreadSectionChanged, raw, 0).Value.(ThreadSectionChangedEvent)
		if change.ThreadID != "t" || (change.SectionID == nil) != (section == "") || change.SectionID != nil && *change.SectionID != section {
			t.Fatalf("section move %s decoded as %+v", raw, change)
		}
	}
}

func TestUpdatedNotificationFields(t *testing.T) {
	item := decodeEvent(protocol.MethodItemCompleted, json.RawMessage(`{"completedAtMs":42,"contentTokenCount":0,"item":{"type":"agentMessage","id":"i","text":"done"}}`), 0).Value.(ItemCompletedEvent)
	if item.CompletedAtMS != 42 || item.ContentTokenCount == nil || *item.ContentTokenCount != 0 {
		t.Fatalf("lost item metadata: %+v", item)
	}
	status := decodeEvent(protocol.MethodMcpServerStatusUpdated, json.RawMessage(`{"environmentId":"env","durationMs":0,"name":"demo","status":"ready"}`), 0).Value.(McpServerStatusUpdatedEvent)
	if status.EnvironmentID != "env" || status.DurationMS == nil || *status.DurationMS != 0 {
		t.Fatalf("lost MCP metadata: %+v", status)
	}
}

func typeName(v any) string {
	return fmt.Sprintf("%T", v)
}

// TestErrorEventNestedDetailAndRetry pins the upstream ErrorNotification shape, which the
// v2 schema aggregate does not export: the message is nested under `error` (a top-level
// `message` never arrives), and `willRetry` marks a transient error the server recovers
// from in place. Reading the flat fields produced "an error with no detail" for every
// real error.
func TestErrorEventNestedDetailAndRetry(t *testing.T) {
	ev := decodeEvent(protocol.MethodError, json.RawMessage(
		`{"threadId":"t","turnId":"u","willRetry":true,`+
			`"error":{"message":"stream disconnected","codexErrorInfo":{"kind":"stream"},"additionalDetails":"after 30s"}}`), 0)
	e, ok := ev.Value.(ErrorEvent)
	if !ok {
		t.Fatalf("decoded %T, want ErrorEvent", ev.Value)
	}
	if !e.WillRetry {
		t.Error("willRetry lost")
	}
	if got := e.Detail(); got != "stream disconnected" {
		t.Errorf("Detail() = %q, want the nested message", got)
	}
	if e.Error == nil || e.Error.AdditionalDetails != "after 30s" {
		t.Errorf("additionalDetails lost: %+v", e.Error)
	}
	if got := e.ErrorCode(); got == "" {
		t.Error("ErrorCode() should surface codexErrorInfo")
	}

	// A terminal error has no willRetry; Detail still reads the nested message.
	term := decodeEvent(protocol.MethodError, json.RawMessage(`{"error":{"message":"boom"}}`), 0).Value.(ErrorEvent)
	if term.WillRetry {
		t.Error("a terminal error must not claim willRetry")
	}
	if got := term.Detail(); got != "boom" {
		t.Errorf("Detail() = %q", got)
	}
}

// terminalError is the stream rule: a retryable error does NOT end the turn, everything
// else does.
func TestTerminalErrorRespectsWillRetry(t *testing.T) {
	if terminalError(ErrorEvent{WillRetry: true}) {
		t.Error("a retryable error must not end the turn stream")
	}
	if !terminalError(ErrorEvent{}) {
		t.Error("a non-retryable error must end the turn stream")
	}
	if !terminalError(RawNotificationEvent{}) {
		t.Error("an undecoded error notification must be treated as terminal")
	}
}
