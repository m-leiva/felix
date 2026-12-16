package whatsapp

import (
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/types/events"
)

func TestIsGroupMentionByName(t *testing.T) {
	c := &Client{}
	evt := &events.Message{}

	mentions := []string{
		"hola Félix, ayudame",
		"Feli respondeme",
		"FELIX estas?",
		"che felix revisa esto",
	}
	for _, text := range mentions {
		if !c.isGroupMention(evt, text) {
			t.Errorf("se esperaba mencion en %q", text)
		}
	}

	nonMentions := []string{
		"felicidad total",
		"felix123",
		"hola a todos",
		"",
	}
	for _, text := range nonMentions {
		if c.isGroupMention(evt, text) {
			t.Errorf("no debia detectar mencion en %q", text)
		}
	}
}

func TestGroupHistoryBuffer(t *testing.T) {
	c := &Client{}
	for i := 0; i < maxGroupHistory+5; i++ {
		c.recordGroupMessage("grupo@g.us", "Patricio", "mensaje", false, false)
	}
	hist := c.recentGroupHistory("grupo@g.us")
	if got := strings.Count(hist, "mensaje"); got != maxGroupHistory {
		t.Errorf("se esperaban %d mensajes en el historial, se obtuvieron %d", maxGroupHistory, got)
	}
	if c.recentGroupHistory("grupo@g.us") != "" {
		t.Errorf("el historial debia vaciarse tras entregarse al agente")
	}

	c.recordGroupMessage("grupo@g.us", "Ruben", "mira esto", true, true)
	got := c.recentGroupHistory("grupo@g.us")
	if !strings.Contains(got, "[documento adjunto]") || !strings.Contains(got, "[imagen adjunta]") {
		t.Errorf("se esperaban marcadores de adjuntos en %q", got)
	}
}
