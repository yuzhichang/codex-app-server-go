package codexgo_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	codexgo "github.com/yuzhichang/codex-app-server-go"
)

type inputHandlerFunc func(context.Context, codexgo.UserInputRequest) (codexgo.UserInputResponse, error)

func (fn inputHandlerFunc) HandleUserInput(ctx context.Context, req codexgo.UserInputRequest) (codexgo.UserInputResponse, error) {
	return fn(ctx, req)
}

func TestConcurrentUserInput(t *testing.T) {
	entered := make(chan struct{})
	resume := make(chan struct{})
	ack := make(chan error, 2)
	handler := inputHandlerFunc(func(ctx context.Context, req codexgo.UserInputRequest) (codexgo.UserInputResponse, error) {
		if len(req.Questions) != 1 || !req.Questions[0].IsOther || !req.Questions[0].IsSecret {
			t.Error("question flags lost")
		}
		if req.ThreadID == "first" {
			close(entered)
			select {
			case <-resume:
			case <-ctx.Done():
				return codexgo.UserInputResponse{}, ctx.Err()
			}
		}
		return codexgo.UserInputResponse{Answers: map[string]codexgo.UserInputAnswer{"q": {Answers: []string{req.ThreadID}}}, OnReply: func(err error) { ack <- err }}, nil
	})
	_, server := newClientFromMock(t, codexgo.WithRequestHandler(&codexgo.Dispatcher{UserInput: handler}))
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	ask := func(id int, thread string) {
		raw, err := server.RequestAndWait(ctx, id, "item/tool/requestUserInput", map[string]any{"threadId": thread, "questions": []map[string]any{{"id": "q", "isOther": true, "isSecret": true}}})
		var response codexgo.UserInputResponse
		if err != nil || json.Unmarshal(raw, &response) != nil || len(response.Answers["q"].Answers) != 1 || response.Answers["q"].Answers[0] != thread {
			t.Errorf("thread %s got %s, %v", thread, raw, err)
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); ask(301, "first") }()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	ask(302, "second")
	close(resume)
	<-done
	for range 2 {
		select {
		case err := <-ack:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
