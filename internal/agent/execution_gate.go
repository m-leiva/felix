package agent

import (
	"encoding/json"
	"regexp"
	"strings"
)

var affirmativePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^\s*(ok|okay|okey|dale|hacelo[s]?|hacel[oa][s]?|mandale|metele|ejecuta(lo|la|los|las)?|procede|adelante|si|confirmo|confirmado|avanza|continua|continuar|segui|seguir|general[oa][s]?|claro|por supuesto|hace todo|hacelo de una vez|dame los resultados|avanzar|iniciar|go ahead|do it|run it|proceed|yes)\b`),
	regexp.MustCompile(`(?i)\b(hacelo[s]?|ejecuta todo|hace todo|mandale|procede|adelante|confirmado|continua|segui|general[oa][s]?|hacelo de una vez|dame los resultados de una vez|total autonomia|sin confirmacion|no es necesario que te confirme|no hace falta que me pidas confirmacion|do it now|run it)\b`),
}

var executionCommandVerbs = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(ejecuta|ejecutar|ejecutalo|proba|probar|crea|crear|hace|hacer|hacelo|hacelos|genera|generar|generalo|generalos|compila|compilar|instala|instalar|corre|correr|testea|testear|actualiza|actualizar|inicializa|inicializar|inicia|iniciar|borra|borrar|elimina|eliminar|reinicia|reiniciar|saca|sacar|sacalo|pone|poner|ponelo|cambia|cambiar|cambialo|reemplaza|reemplazar|reemplazalo|quita|quitar|quitalo|subi|subir|agrega|agregar|corregi|corregir|arregla|arreglar|desplega|desplegar|verifica|verificar|revisa|revisar|chequea|chequear|termina|terminar|terminalo|completa|completar|completalo|resuelve|resolver|resolvelo|implementa|implementar|implementalo|continua|continuar|segui|seguir|aplica|aplicar|aplicalo|modifica|modificar|edita|editar)\b`),
	regexp.MustCompile(`(?i)^\s*(run|create|build|install|test|update|start|stop|restart|delete|remove|fix|check|verify|deploy|inspect|edit|implement|continue|proceed|apply)\b`),
}

var implementationCommandVerbs = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(ejecuta|ejecutar|ejecutalo|crea|crear|hace|hacer|hacelo|hacelos|genera|generar|generalo|generalos|compila|compilar|instala|instalar|actualiza|actualizar|inicializa|inicializar|borra|borrar|elimina|eliminar|reinicia|reiniciar|saca|sacar|sacalo|pone|poner|ponelo|cambia|cambiar|cambialo|reemplaza|reemplazar|reemplazalo|quita|quitar|quitalo|subi|subir|agrega|agregar|corregi|corregir|arregla|arreglar|desplega|desplegar|termina|terminar|terminalo|completa|completar|completalo|resuelve|resolver|resolvelo|implementa|implementar|implementalo|continua|continuar|segui|seguir|aplica|aplicar|aplicalo|modifica|modificar|edita|editar)\b`),
	regexp.MustCompile(`(?i)^\s*(run|create|build|install|update|restart|delete|remove|fix|deploy|edit|implement|continue|proceed|apply)\b`),
}

var actionRequestPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(no veo (ninguno|los|nada|que|esos)|no cambio nada|sigue igual|no veo los cambios|no veo absolutamente nada|falta|hace todo|hacelo todo|entonces\?|y lo demas|y el resto|que pasa con|no responde|no funciona|tira error)\b`),
	regexp.MustCompile(`(?i)\b(sacalo y pone|sacala y pone|cambialo por|reemplazalo por|pone en|saca de|saca la parte|en la parte de)\b`),
}

var claimingActionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(se ha(n)? (aplicado|actualizado|generado|creado|modificado|eliminado|corregido|subido|guardado|instalado|configurado|compilado|vinculado|procesado|ejecutado|verificado|completado))\b`),
	regexp.MustCompile(`(?i)\b(han sido (generados|actualizados|creados|modificados|eliminados|subidos|guardados|instalados|compilados|vinculados|procesados))\b`),
	regexp.MustCompile(`(?i)\b(ya (aplique|actualice|genere|cree|modifique|elimine|corregi|subi|guarde|instale|compile|quedo|fue creado|fue probado|fue verificado|se completo))\b`),
	regexp.MustCompile(`(?i)\b(he (aplicado|actualizado|generado|creado|modificado|eliminado|corregido|subido|guardado|instalado|compilado|ejecutado|verificado))\b`),
	regexp.MustCompile(`(?i)\b(ejecute la|completo la|se procesaron|sin duplicados|sin errores|quedo actualizado|quedo modificado|se encuentra actualizado|se encuentran actualizados|fueron aplicados|fueron actualizados)\b`),
	regexp.MustCompile(`(?i)\b(aplicadas y verificadas|aplicados y verificados|probado y verificado|operaciones tecnicas ejecutadas|successfully (created|updated|completed|executed|verified))\b`),
}

var hesitationPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)¿\s*(procedo|avanzo|lo hago|queres que|desea que|confirmo|ejecuto|hago|disparo|arranco|inicio|continuo|sigo)\b`),
	regexp.MustCompile(`(?i)\b(confirmame si|confirmame para|avisame si|avisame para|aguardo tu confirmacion|aguardo confirmacion|espero tu confirmacion|si estas de acuerdo|cuando me des el visto bueno|cuando me confirmes|indicame si procedo|decime si (avanzo|procedo|aplico|edito|compilo|ejecuto|lo hago|sigo|continuo)|en cuanto me (lo )?(indiques|confirmes|digas|avises)|quedo (listo|a disposicion|a la espera) para (aplicar|escribir|editar|compilar|ejecutar|implementar)|should i proceed|would you like me to|let me know if (you want|i should)|ready to apply)\b`),
	regexp.MustCompile(`(?i)se requiere ejecutar\s*:?\s*` + "```"),
}

var deferringPendingPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(queda(n)? pendiente(s)?|queda lista la estructura|queda listo para|listo(s|a|as)? para el volcado|listo(s|a|as)? para su persistencia|listo(s|a|as)? para consolidar|listo(s|a|as)? para sustituirse|resta volcar|restan (generar|crear|escribir|aplicar)|falta(n)? (generar|crear|escribir|aplicar|reemplazar|volcar)|pendientes de (generacion|ejecucion|escritura|aplicacion))\b`),
}

var shellBlockPattern = regexp.MustCompile("(?s)^```(?:bash|sh|zsh|shell)?\\s*\n.+?\n```\\s*$")

var placeholderReplyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^(task ready|ready|done|ok\.?|processing\.{0,3})$`),
}

var manualFallbackPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(exportar las cookies|iniciar sesion manualmente|inicio de sesion manual|desde el navegador personal|desde tu navegador|desde tu computadora personal|no es posible automatizar|manualmente desde|necesario que ingreses manualmente|intervencion humana|cookies de sesion|storage_state\.json|you need to manually|manual login required)\b`),
}

var toolErrorMarkers = []string{
	"error ejecutando herramienta",
	"exit status ",
	"timeout ",
	"timed out",
	"traceback (most recent call last)",
	"permission denied",
	"connection refused",
	"no such file or directory",
	"command not found",
	"error durante ",
}

func normalizeLower(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "á", "a")
	s = strings.ReplaceAll(s, "é", "e")
	s = strings.ReplaceAll(s, "í", "i")
	s = strings.ReplaceAll(s, "ó", "o")
	s = strings.ReplaceAll(s, "ú", "u")
	return s
}

func IsAffirmativeOrExecutionCommand(userInput string) bool {
	norm := normalizeLower(strings.TrimSpace(userInput))
	if norm == "" {
		return false
	}

	for _, p := range affirmativePatterns {
		if p.MatchString(norm) {
			return true
		}
	}

	for _, p := range executionCommandVerbs {
		if p.MatchString(norm) {
			return true
		}
	}

	return false
}

func IsActionRequest(userInput string) bool {
	if IsAffirmativeOrExecutionCommand(userInput) {
		return true
	}
	norm := normalizeLower(strings.TrimSpace(userInput))
	if norm == "" {
		return false
	}
	for _, p := range actionRequestPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

// IsImplementationRequest identifica pedidos o aprobaciones que requieren modificar archivos, codigo o estado del sistema.
func IsImplementationRequest(userInput string) bool {
	norm := normalizeLower(strings.TrimSpace(userInput))
	if norm == "" {
		return false
	}
	for _, p := range affirmativePatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	for _, p := range implementationCommandVerbs {
		if p.MatchString(norm) {
			return true
		}
	}
	for _, p := range actionRequestPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

// IsDeferringPendingWork detecta respuestas que resumen trabajo previo dejando pendiente la ejecucion solicitada.
func IsDeferringPendingWork(reply string) bool {
	norm := normalizeLower(strings.TrimSpace(reply))
	if norm == "" {
		return false
	}
	for _, p := range deferringPendingPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

func IsClaimingActionCompleted(reply string) bool {
	norm := normalizeLower(strings.TrimSpace(reply))
	if norm == "" {
		return false
	}
	for _, p := range claimingActionPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

func IsHesitatingOrAskingConfirmation(reply string) bool {
	norm := normalizeLower(strings.TrimSpace(reply))
	if norm == "" {
		return false
	}

	for _, p := range hesitationPatterns {
		if p.MatchString(norm) {
			return true
		}
	}

	return false
}

// IsDelegatingShellOrPlaceholder detecta si el modelo respondio unicamente con un bloque shell
// para que lo ejecute el usuario o con un texto placeholder vacio en lugar de actuar.
func IsDelegatingShellOrPlaceholder(reply string) bool {
	trimmed := strings.TrimSpace(reply)
	if trimmed == "" {
		return true
	}
	if shellBlockPattern.MatchString(trimmed) {
		return true
	}
	norm := normalizeLower(trimmed)
	for _, p := range placeholderReplyPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

// IsGivingUpOrManualFallback detecta si el modelo se rinde delegando pasos manuales al usuario.
func IsGivingUpOrManualFallback(reply string) bool {
	norm := normalizeLower(strings.TrimSpace(reply))
	if norm == "" {
		return false
	}
	for _, p := range manualFallbackPatterns {
		if p.MatchString(norm) {
			return true
		}
	}
	return false
}

// HasToolErrorOutput inspecciona la salida de una herramienta buscando indicadores objetivos de fallo.
func HasToolErrorOutput(output string) bool {
	lower := strings.ToLower(strings.TrimSpace(output))
	if lower == "" {
		return false
	}
	for _, marker := range toolErrorMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

var readOnlyToolNames = map[string]bool{
	"file_read":        true,
	"file_ls":          true,
	"skills_list":      true,
	"skills_read":      true,
	"sqlite_inspector": true,
	"sqlite_query":     true,
	"memory_search":    true,
	"session_search":   true,
	"session_history":  true,
	"web_search":       true,
	"web_fetch":        true,
	"vision_inspect":   true,
}

var readOnlyExecPrefixes = []string{
	"ls", "cat", "head", "tail", "grep", "rg", "find", "which", "whereis",
	"wc", "stat", "file", "tree", "du", "nl", "sed -n",
	"ps", "pwd", "date", "uname", "uptime", "free", "df", "go doc",
	"pm2 status", "pm2 list", "pm2 describe", "pm2 info", "pm2 show", "pm2 logs",
	"git status", "git diff", "git log", "git branch", "git show", "git ls-files",
	"sqlite3 -readonly",
}

var inlineScriptWriteMarkers = []string{
	".write(", ".writelines(", ".write_text(", ".write_bytes(",
	"writefilesync", "writefile(", "appendfile",
	`"w"`, `'w'`, `"wb"`, `'wb'`, `"a"`, `'a'`, `"ab"`, `'ab'`, `"r+"`, `'r+'`, `"w+"`, `'w+'`,
	"os.remove", "os.unlink", "os.rename", "os.replace", "os.mkdir", "os.makedirs", "os.rmdir",
	"os.chmod", "os.chown", "shutil.", "subprocess.", "os.system", "os.popen",
	"fs.write", "fs.rm", "fs.unlink", "fs.mkdir", "fs.rename",
	".commit(", "execute(\"insert", "execute('insert", "execute(\"update", "execute('update",
	"execute(\"delete", "execute('delete", "execute(\"create", "execute('create",
	`method="post"`, `method='post'`, `method="put"`, `method='put'`, `method="delete"`, `method='delete'`,
}

func hasShellRedirect(cmd string) bool {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && !inSingle {
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && ch == '>' {
			return true
		}
	}
	return false
}

func isReadOnlyInlineScript(lower string) bool {
	isInline := strings.HasPrefix(lower, "python3 -c") ||
		strings.HasPrefix(lower, "python -c") ||
		strings.HasPrefix(lower, "python3 -") ||
		strings.HasPrefix(lower, "node -e")
	if !isInline {
		return false
	}
	for _, marker := range inlineScriptWriteMarkers {
		if strings.Contains(lower, marker) {
			return false
		}
	}
	return true
}

func isReadOnlyCurl(lower string) bool {
	if !strings.HasPrefix(lower, "curl ") {
		return false
	}
	mutatingFlags := []string{" -x post", " -x put", " -x delete", " -x patch", " --request post", " --request put", " --request delete", " -d ", " --data", " -f ", " --form", " -o ", " --output"}
	for _, flag := range mutatingFlags {
		if strings.Contains(lower, flag) {
			return false
		}
	}
	return true
}

// IsReadOnlyToolCall distingue invocaciones de inspeccion frente a ejecuciones que modifican estado.
func IsReadOnlyToolCall(toolName, rawArgs string) bool {
	if readOnlyToolNames[toolName] {
		return true
	}
	if toolName == "git_tool" || toolName == "goal_manager" || toolName == "scratchpad" {
		var p struct {
			Action string `json:"action"`
		}
		if json.Unmarshal([]byte(rawArgs), &p) == nil {
			act := strings.ToLower(strings.TrimSpace(p.Action))
			switch toolName {
			case "git_tool":
				return act == "status" || act == "diff" || act == "log" || act == "branch" || act == "show"
			case "goal_manager":
				return act == "get" || act == "list"
			case "scratchpad":
				return act == "get"
			}
		}
		return false
	}
	if toolName != "exec" {
		return false
	}
	var params struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &params); err != nil {
		return false
	}
	cmd := strings.TrimSpace(params.Command)
	if cmd == "" || hasShellRedirect(cmd) || strings.Contains(cmd, "sed -i") || strings.Contains(cmd, "tee ") {
		return false
	}
	if idx := strings.Index(cmd, "&&"); idx != -1 && strings.HasPrefix(strings.TrimSpace(cmd[:idx]), "cd ") {
		cmd = strings.TrimSpace(cmd[idx+2:])
	}
	lower := strings.ToLower(cmd)
	for _, prefix := range readOnlyExecPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix+" ") || strings.HasPrefix(lower, prefix+"\t") {
			return true
		}
	}
	if isReadOnlyInlineScript(lower) || isReadOnlyCurl(lower) {
		return true
	}
	return false
}
