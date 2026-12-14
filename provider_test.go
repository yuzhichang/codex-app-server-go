package codexgo_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	codexgo "github.com/yuzhichang/codex-app-server-go"
)

func TestProviderSettingsPatch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch codexgo.ProviderSettingsPatch
		want  string
	}{
		{"create", codexgo.ProviderSettingsPatch{Type: codexgo.ProviderSettingsPatchTypeCustomGateway, Name: "Demo", BaseURL: codexgo.SetProviderField("https://example.test/v1")}, `{"type":"customGateway","name":"Demo","baseUrl":"https://example.test/v1"}`},
		{"clear", codexgo.ProviderSettingsPatch{Type: codexgo.ProviderSettingsPatchTypeCustomGateway, ProviderID: "demo", EnvKey: codexgo.ClearProviderField()}, `{"type":"customGateway","providerId":"demo","envKey":null}`},
		{"bedrock", codexgo.ProviderSettingsPatch{Type: codexgo.ProviderSettingsPatchTypeBedrock, ProviderID: "amazon-bedrock", Region: codexgo.SetProviderField("us-west-2")}, `{"type":"bedrock","providerId":"amazon-bedrock","region":"us-west-2"}`},
		{"gcp", codexgo.ProviderSettingsPatch{Type: codexgo.ProviderSettingsPatchTypeGcp, ProviderID: "gcp", CredentialFile: codexgo.ClearProviderField()}, `{"type":"gcp","providerId":"gcp","credentialFile":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.patch)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s, want %s", raw, tc.want)
			}
		})
	}
}

func TestGatewayOAuthOptions(t *testing.T) {
	client, mock := newClientFromMock(t)
	mock.Handle("account/gatewayOAuth/read", func(json.RawMessage) (any, error) {
		return map[string]any{"providerId": "demo", "supportsDeviceAuth": true}, nil
	})
	mock.Handle("account/gatewayOAuth/login", func(raw json.RawMessage) (any, error) {
		var req codexgo.GatewayOAuthLoginParams
		if err := json.Unmarshal(raw, &req); err != nil {
			return nil, err
		}
		if req.ModelProvider != "demo" || !req.DeviceAuth || req.Target == nil || req.Target.Kind != "configServer" {
			t.Errorf("incorrect gateway params: %s", raw)
		}
		return map[string]any{"prompt": map[string]string{"loginId": "l1", "userCode": "example", "verificationUrl": "https://example.test"}}, nil
	})
	read, err := client.GatewayOAuthRead(t.Context())
	if err != nil || !read.SupportsDeviceAuth {
		t.Fatalf("read: %+v %v", read, err)
	}
	if _, err := client.GatewayOAuthRead(t.Context(), nil, nil); err == nil {
		t.Fatal("accepted multiple request objects")
	}
	login, err := client.GatewayOAuthLogin(t.Context(), &codexgo.GatewayOAuthLoginParams{ModelProvider: read.ProviderID, DeviceAuth: true, Target: &codexgo.GatewayOAuthTarget{Kind: codexgo.GatewayOAuthTargetKindConfigServer}})
	if err != nil || login.Prompt == nil || login.Prompt.LoginID != "l1" {
		t.Fatalf("login: %+v %v", login, err)
	}
}

func TestAttestationGenerate(t *testing.T) {
	d := &codexgo.Dispatcher{Attestation: func(context.Context, codexgo.AttestationGenerateParams) (codexgo.AttestationGenerateResponse, error) {
		return codexgo.AttestationGenerateResponse{Token: "example"}, nil
	}}
	_, mock := newClientFromMock(t, codexgo.WithRequestHandler(d))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	raw, err := mock.RequestAndWait(ctx, 23, "attestation/generate", map[string]any{})
	if err != nil || string(raw) != `{"token":"example"}` {
		t.Fatalf("response: %s, %v", raw, err)
	}
}

func TestDynamicToolReplyForms(t *testing.T) {
	var req codexgo.DynamicToolCallRequest
	if err := json.Unmarshal([]byte(`{"threadId":"t","turnId":"u","callId":"c","tool":"lookup","namespace":"docs","arguments":{"q":"a"},"supportedResultFormat":"structuredContent"}`), &req); err != nil {
		t.Fatal(err)
	}
	if req.ItemID != "c" || req.ToolName != "lookup" || string(req.ToolInput) != `{"q":"a"}` || req.Namespace != "docs" || req.SupportedResultFormat != "structuredContent" {
		t.Fatalf("request: %+v", req)
	}
	for _, tc := range []struct {
		result codexgo.DynamicToolCallResult
		key    string
	}{
		{codexgo.DynamicToolCallResult{Content: []json.RawMessage{}, Success: true}, "contentItems"},
		{codexgo.DynamicToolCallResult{StructuredContent: json.RawMessage(`{"value":42}`), Success: true}, "structuredContent"},
		{codexgo.DynamicToolCallResult{ErrorMessage: "missing"}, "errorMessage"},
		{codexgo.DynamicToolCallResult{ErrorMessage: "missing", Success: true}, ""},
		{codexgo.DynamicToolCallResult{Content: []json.RawMessage{}, StructuredContent: json.RawMessage(`{}`)}, ""},
	} {
		raw, err := json.Marshal(tc.result)
		if tc.key == "" {
			if err == nil {
				t.Errorf("invalid reply accepted: %s", raw)
			}
			continue
		}
		var wire map[string]any
		if err != nil || json.Unmarshal(raw, &wire) != nil || wire[tc.key] == nil || len(wire) != 2 || wire["success"] != tc.result.Success {
			t.Errorf("invalid %s reply: %s, %v", tc.key, raw, err)
		}
	}
}

func TestRequiredHumanApproval(t *testing.T) {
	d := &codexgo.Dispatcher{Exec: execApprovalHandlerFunc(func(_ context.Context, req codexgo.CommandExecutionApprovalRequest) (codexgo.CommandExecutionApprovalResult, error) {
		if req.Kind != "humanCommand" || len(req.CommandActions) != 1 || req.CommandActions[0].Command != "date" {
			t.Fatalf("unexpected request: %+v", req)
		}
		return codexgo.CommandExecutionApprovalResult{Decision: codexgo.CommandExecutionApprovalDecisionAcceptForSession}, nil
	})}
	result, err := d.HandleServerRequest(t.Context(), codexgo.ServerRequest{Method: "item/commandExecution/requestApproval", Params: json.RawMessage(`{"kind":"humanCommand","commandActions":[{"type":"unknown","command":"date"}]}`)})
	if err != nil || string(result.Result) != `{"decision":"decline"}` {
		t.Fatalf("invalid human decision: %s, %v", result.Result, err)
	}
}
