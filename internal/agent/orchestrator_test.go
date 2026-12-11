package agent

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"felix-go/internal/config"
	"felix-go/internal/inference"
	"felix-go/internal/tools"
)

type mockLLMProvider struct {
	responses []*ChatCompletionResponse
	calls     int
}

func (m *mockLLMProvider) Execute(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if m.calls < len(m.responses) {
		resp := m.responses[m.calls]
		m.calls++
		return resp, nil
	}
	m.calls++
	return &ChatCompletionResponse{
		Choices: []struct {
			Index        int           `json:"index"`
			Message      OpenAIMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			{
				Index: 0,
				Message: OpenAIMessage{
					Role:    "assistant",
					Content: "Respuesta final por defecto del mock",
				},
				FinishReason: "stop",
			},
		},
	}, nil
}

func (m *mockLLMProvider) Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	return "Mock completion", nil
}

func (m *mockLLMProvider) Status() LLMStatus {
	return LLMStatus{PrimaryHealthy: true}
}

func (m *mockLLMProvider) UpdateCredentials(apiBase, apiKey, model string, keys []string) {}
func (m *mockLLMProvider) SetKeyPool(kp *inference.KeyPool)                                {}
func (m *mockLLMProvider) GetKeyPool() *inference.KeyPool                                 { return nil }

func TestReActOrchestratorDirect(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_orch_hist.db")
	histMgr, err := NewHistoryManager(dbPath, 30)
	if err != nil {
		t.Fatalf("Error creando history manager: %v", err)
	}
	defer histMgr.Close()

	reg := tools.NewRegistry()
	reg.Register(&mockEchoTool{name: "status_checker"})

	cfg := &config.Config{
		Model:         "mock-model",
		MaxIterations: 5,
		SystemPrompt:  "Eres un agente de prueba.",
	}

	assembler := NewContextAssembler(cfg, histMgr, nil)
	dispatcher := NewToolDispatcher(reg)

	// Simular turno donde el modelo primero llama a la herramienta y luego responde
	firstResp := &ChatCompletionResponse{}
	firstResp.Choices = append(firstResp.Choices, struct {
		Index        int           `json:"index"`
		Message      OpenAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	}{
		Index: 0,
		Message: OpenAIMessage{
			Role: "assistant",
			ToolCalls: []ToolCall{
				{
					ID:   "call_status",
					Type: "function",
					Function: ToolCallFunction{
						Name:      "status_checker",
						Arguments: `{}`,
					},
				},
			},
		},
		FinishReason: "tool_calls",
	})

	secondResp := &ChatCompletionResponse{}
	secondResp.Choices = append(secondResp.Choices, struct {
		Index        int           `json:"index"`
		Message      OpenAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	}{
		Index: 0,
		Message: OpenAIMessage{
			Role:    "assistant",
			Content: "El sistema se encuentra 100% operativo.",
		},
		FinishReason: "stop",
	})

	mockProv := &mockLLMProvider{
		responses: []*ChatCompletionResponse{firstResp, secondResp},
	}

	orchestrator := NewReActOrchestrator(
		cfg,
		reg,
		histMgr,
		mockProv,
		assembler,
		dispatcher,
		nil,
	)

	reply, err := orchestrator.Run(context.Background(), "session-orch-1", "¿cual es el estado?", "")
	if err != nil {
		t.Fatalf("Orchestrator.Run fallo: %v", err)
	}

	expected := "El sistema se encuentra 100% operativo."
	if reply != expected {
		t.Errorf("Respuesta esperada '%s', recibida '%s'", expected, reply)
	}

	if mockProv.calls != 2 {
		t.Errorf("Se esperaban 2 llamadas al LLM (tool_call + respuesta final), llamadas: %d", mockProv.calls)
	}

	// Verificar persistencia en historial
	hist := histMgr.Get("session-orch-1")
	if len(hist) != 2 {
		t.Fatalf("Se esperaban 2 mensajes en historial, encontrados: %d", len(hist))
	}
	if hist[0].Role != "user" || hist[1].Role != "assistant" {
		t.Errorf("Roles en historial incorrectos: %+v", hist)
	}
}

type countTool struct {
	name  string
	calls int
}

func (c *countTool) Name() string               { return c.name }
func (c *countTool) Description() string        { return "tool de prueba" }
func (c *countTool) Parameters() map[string]any { return map[string]any{"type": "object"} }
func (c *countTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	c.calls++
	return "contenido del archivo", nil
}

func TestOrchestratorPreventsReReadLoopAndLateGate(t *testing.T) {
	tempDir := t.TempDir()
	histMgr, err := NewHistoryManager(filepath.Join(tempDir, "orch_loop.db"), 30)
	if err != nil {
		t.Fatalf("error history: %v", err)
	}
	defer histMgr.Close()

	reg := tools.NewRegistry()
	readTool := &countTool{name: "file_read"}
	editTool := &countTool{name: "file_edit"}
	reg.Register(readTool)
	reg.Register(editTool)

	cfg := &config.Config{
		Model:         "mock-model",
		MaxIterations: 10,
		SystemPrompt:  "Asistente de prueba",
	}

	makeToolResp := func(id, name, args string) *ChatCompletionResponse {
		r := &ChatCompletionResponse{}
		r.Choices = append(r.Choices, struct {
			Index        int           `json:"index"`
			Message      OpenAIMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			Index: 0,
			Message: OpenAIMessage{
				Role: "assistant",
				ToolCalls: []ToolCall{{
					ID:       id,
					Type:     "function",
					Function: ToolCallFunction{Name: name, Arguments: args},
				}},
			},
			FinishReason: "tool_calls",
		})
		return r
	}
	makeTextResp := func(text string) *ChatCompletionResponse {
		r := &ChatCompletionResponse{}
		r.Choices = append(r.Choices, struct {
			Index        int           `json:"index"`
			Message      OpenAIMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			Index:        0,
			Message:      OpenAIMessage{Role: "assistant", Content: text},
			FinishReason: "stop",
		})
		return r
	}

	// Iter 0: lee main.go
	// Iter 1: intenta re-leer exactamente main.go (debe dedup sin llamar Execute)
	// Iter 2: intenta responder pidiendo permiso ("Decime si aplico...") -> gate lo frena
	// Iter 3: edita main.go
	// Iter 4: respuesta final
	mockProv := &mockLLMProvider{
		responses: []*ChatCompletionResponse{
			makeToolResp("c1", "file_read", `{"path":"main.go"}`),
			makeToolResp("c2", "file_read", `{"path":"main.go"}`),
			makeTextResp("Decime si aplico la edición ahora mismo."),
			makeToolResp("c3", "file_edit", `{"path":"main.go"}`),
			makeTextResp("Parche aplicado correctamente en main.go."),
		},
	}

	orch := NewReActOrchestrator(cfg, reg, histMgr, mockProv, NewContextAssembler(cfg, histMgr, nil), NewToolDispatcher(reg), nil)
	reply, err := orch.Run(context.Background(), "sess-loop", "Confirmo", "")
	if err != nil {
		t.Fatalf("Run fallo: %v", err)
	}
	if readTool.calls != 1 {
		t.Errorf("file_read debia ejecutarse 1 vez por deduplicacion, llamadas: %d", readTool.calls)
	}
	if editTool.calls != 1 {
		t.Errorf("file_edit debia ejecutarse 1 vez tras el gate, llamadas: %d", editTool.calls)
	}
	if reply != "Parche aplicado correctamente en main.go." {
		t.Errorf("respuesta final inesperada: %q", reply)
	}
}

func TestOrchestratorStopsPythonReadSpinAndDeferral(t *testing.T) {
	tempDir := t.TempDir()
	histMgr, err := NewHistoryManager(filepath.Join(tempDir, "orch_spin.db"), 30)
	if err != nil {
		t.Fatalf("error history: %v", err)
	}
	defer histMgr.Close()

	reg := tools.NewRegistry()
	execTool := &countTool{name: "exec"}
	writeTool := &countTool{name: "file_write"}
	reg.Register(execTool)
	reg.Register(writeTool)

	cfg := &config.Config{
		Model:         "mock-model",
		MaxIterations: 12,
		SystemPrompt:  "Asistente de prueba",
	}

	makeToolResp := func(id, name, args string) *ChatCompletionResponse {
		r := &ChatCompletionResponse{}
		r.Choices = append(r.Choices, struct {
			Index        int           `json:"index"`
			Message      OpenAIMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			Index: 0,
			Message: OpenAIMessage{
				Role: "assistant",
				ToolCalls: []ToolCall{{
					ID:       id,
					Type:     "function",
					Function: ToolCallFunction{Name: name, Arguments: args},
				}},
			},
			FinishReason: "tool_calls",
		})
		return r
	}
	makeTextResp := func(text string) *ChatCompletionResponse {
		r := &ChatCompletionResponse{}
		r.Choices = append(r.Choices, struct {
			Index        int           `json:"index"`
			Message      OpenAIMessage `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			Index:        0,
			Message:      OpenAIMessage{Role: "assistant", Content: text},
			FinishReason: "stop",
		})
		return r
	}

	// 5 inspecciones read-only con python3 -c -> la 6ta debe bloquearse sin llamar Execute ->
	// luego intenta responder dejando pendiente -> gate lo frena -> escribe con file_write -> responde final
	mockProv := &mockLLMProvider{
		responses: []*ChatCompletionResponse{
			makeToolResp("e1", "exec", `{"command":"python3 -c 'print(1)'"}`),
			makeToolResp("e2", "exec", `{"command":"python3 -c 'print(2)'"}`),
			makeToolResp("e3", "exec", `{"command":"python3 -c 'print(3)'"}`),
			makeToolResp("e4", "exec", `{"command":"python3 -c 'print(4)'"}`),
			makeToolResp("e5", "exec", `{"command":"python3 -c 'print(5)'"}`),
			makeToolResp("e6", "exec", `{"command":"python3 -c 'print(6)'"}`),
			makeTextResp("Queda lista la estructura para el volcado físico en disco."),
			makeToolResp("w1", "file_write", `{"path":"club.html","content":"<h1>Club</h1>"}`),
			makeTextResp("Paginas HTML generadas en disco."),
		},
	}

	orch := NewReActOrchestrator(cfg, reg, histMgr, mockProv, NewContextAssembler(cfg, histMgr, nil), NewToolDispatcher(reg), nil)
	reply, err := orch.Run(context.Background(), "sess-spin", "Hacelos, generalos", "")
	if err != nil {
		t.Fatalf("Run fallo: %v", err)
	}
	if execTool.calls != 5 {
		t.Errorf("la 6ta lectura consecutiva debia bloquearse antes de Execute, llamadas exec: %d", execTool.calls)
	}
	if writeTool.calls != 1 {
		t.Errorf("debia ejecutarse file_write tras bloqueo de lectura y gate, llamadas: %d", writeTool.calls)
	}
	if reply != "Paginas HTML generadas en disco." {
		t.Errorf("respuesta final inesperada: %q", reply)
	}
}

func TestOrchestratorAllowsReadOnlyCheckRequest(t *testing.T) {
	tempDir := t.TempDir()
	histMgr, err := NewHistoryManager(filepath.Join(tempDir, "orch_ro.db"), 30)
	if err != nil {
		t.Fatalf("error history: %v", err)
	}
	defer histMgr.Close()

	reg := tools.NewRegistry()
	execTool := &countTool{name: "exec"}
	reg.Register(execTool)

	cfg := &config.Config{
		Model:         "mock-model",
		MaxIterations: 6,
		SystemPrompt:  "Asistente de prueba",
	}

	r1 := &ChatCompletionResponse{}
	r1.Choices = append(r1.Choices, struct {
		Index        int           `json:"index"`
		Message      OpenAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	}{
		Index: 0,
		Message: OpenAIMessage{
			Role: "assistant",
			ToolCalls: []ToolCall{{
				ID:       "r1",
				Type:     "function",
				Function: ToolCallFunction{Name: "exec", Arguments: `{"command":"pm2 logs --lines 20"}`},
			}},
		},
		FinishReason: "tool_calls",
	})

	r2 := &ChatCompletionResponse{}
	r2.Choices = append(r2.Choices, struct {
		Index        int           `json:"index"`
		Message      OpenAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	}{
		Index:        0,
		Message:      OpenAIMessage{Role: "assistant", Content: "Los logs muestran el servicio en linea."},
		FinishReason: "stop",
	})

	mockProv := &mockLLMProvider{responses: []*ChatCompletionResponse{r1, r2}}
	orch := NewReActOrchestrator(cfg, reg, histMgr, mockProv, NewContextAssembler(cfg, histMgr, nil), NewToolDispatcher(reg), nil)
	reply, err := orch.Run(context.Background(), "sess-ro", "revisa los logs", "")
	if err != nil {
		t.Fatalf("Run fallo: %v", err)
	}
	if execTool.calls != 1 || reply != "Los logs muestran el servicio en linea." {
		t.Errorf("consulta de solo lectura alterada: calls=%d reply=%q", execTool.calls, reply)
	}
}
