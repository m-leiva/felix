package tools

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSendVoiceToolTargetResolutionAndTextFlag(t *testing.T) {
	var gotTarget string
	var gotPayload string
	var gotIsText bool

	tool := &SendVoiceTool{
		DefaultJID: "admin@s.whatsapp.net",
		SendVoiceFunc: func(ctx context.Context, targetJID, textOrAudioPath string, isText bool) error {
			gotTarget = targetJID
			gotPayload = textOrAudioPath
			gotIsText = isText
			return nil
		},
	}

	// 1. Si hay session_id de un chat activo, debe priorizarse frente a DefaultJID
	ctxChat := context.WithValue(context.Background(), "session_id", "5491199998888@s.whatsapp.net")
	out, err := tool.Execute(ctxChat, json.RawMessage(`{"text":"hola mundo"}`))
	if err != nil {
		t.Fatalf("Execute fallo: %v", err)
	}
	if gotTarget != "5491199998888@s.whatsapp.net" || gotPayload != "hola mundo" || !gotIsText {
		t.Errorf("parametros inesperados: target=%q payload=%q isText=%v out=%q", gotTarget, gotPayload, gotIsText, out)
	}

	// 2. Si session_id es interno (cli-session), debe usar DefaultJID
	ctxCLI := context.WithValue(context.Background(), "session_id", "cli-session")
	_, err = tool.Execute(ctxCLI, json.RawMessage(`{"audio_path":"/tmp/test.ogg"}`))
	if err != nil {
		t.Fatalf("Execute CLI fallo: %v", err)
	}
	if gotTarget != "admin@s.whatsapp.net" || gotPayload != "/tmp/test.ogg" || gotIsText {
		t.Errorf("fallback a DefaultJID incorrecto: target=%q payload=%q isText=%v", gotTarget, gotPayload, gotIsText)
	}
}
