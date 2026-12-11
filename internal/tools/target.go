package tools

import (
	"context"
	"strings"
)

// resolveToolTarget determina el chat o JID destino priorizando el destinatario explicito,
// luego el chat activo del contexto y por ultimo el administrador por defecto.
func resolveToolTarget(ctx context.Context, explicitTarget, defaultTarget string) string {
	if t := strings.TrimSpace(explicitTarget); t != "" {
		return t
	}
	if ctx != nil {
		if sender, ok := ctx.Value("sender_jid").(string); ok {
			if s := strings.TrimSpace(sender); s != "" {
				return s
			}
		}
		if sess, ok := ctx.Value("session_id").(string); ok {
			s := strings.TrimSpace(sess)
			if s != "" && !strings.HasPrefix(s, "cli-") && !strings.HasPrefix(s, "subagent:") && s != "desktop-session" {
				return s
			}
		}
	}
	return strings.TrimSpace(defaultTarget)
}
