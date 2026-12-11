package inference

import (
	"testing"
)

func TestPresets(t *testing.T) {
	gemini, ok := GetPreset("gemini")
	if !ok || gemini.BaseURL == "" {
		t.Fatalf("error obteniendo preset de Gemini")
	}

	openai, ok := GetPreset("openai")
	if !ok || openai.DefaultModel != "gpt-4o" {
		t.Fatalf("error en preset de OpenAI")
	}

	groq, ok := GetPreset("groq")
	if !ok || groq.DefaultModel != "llama-3.3-70b-versatile" {
		t.Fatalf("error en preset de Groq")
	}

	ollama, ok := GetPreset("ollama")
	if !ok || ollama.RequiresKey {
		t.Fatalf("error en preset de Ollama")
	}

	opencode, ok := GetPreset("opencode")
	if !ok || opencode.DefaultModel != "deepseek-v4.1-flash" {
		t.Fatalf("error en preset de OpenCode Go")
	}

	opencodeFree, ok := GetPreset("opencode-free")
	if !ok || opencodeFree.DefaultModel != "deepseek-v4.1-flash-free" {
		t.Fatalf("error en preset de OpenCode Free")
	}
}

func TestOpencodeSessionRouting(t *testing.T) {
	if !IsOpencodeEndpoint("https://opencode.ai/inference/go/openai/v1") {
		t.Fatalf("no detecto el endpoint de OpenCode Go")
	}
	if IsOpencodeEndpoint("https://api.groq.com/openai/v1") {
		t.Fatalf("detecto falsamente un endpoint de OpenCode")
	}
	if DeriveSessionID("hola") != DeriveSessionID("hola") {
		t.Fatalf("el identificador de sesion no es estable")
	}
	if DeriveSessionID("hola") == DeriveSessionID("chau") {
		t.Fatalf("el identificador de sesion no varia por conversacion")
	}
}

func TestKeyPool(t *testing.T) {
	kp := NewKeyPool("key-1", "key-2")
	if kp.Count() != 2 {
		t.Errorf("se esperaban 2 claves, se obtuvieron %d", kp.Count())
	}

	k1 := kp.GetCurrentKey()
	if k1 != "key-1" {
		t.Errorf("clave inicial inesperada: %s", k1)
	}

	k2 := kp.Rotate()
	if k2 != "key-2" {
		t.Errorf("clave rotada inesperada: %s", k2)
	}

	k3 := kp.Rotate()
	if k3 != "key-1" {
		t.Errorf("rotacion circular fallida: %s", k3)
	}

	masked := kp.GetAllMasked()
	if len(masked) != 2 {
		t.Errorf("se esperaban 2 claves enmascaradas")
	}
}
