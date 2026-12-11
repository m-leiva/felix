package agent

import (
	"testing"
)

func TestIsAffirmativeOrExecutionCommand(t *testing.T) {
	affirmativeCases := []string{
		"Ok, mandale",
		"Okey, hacelo",
		"ok",
		"dale",
		"hacelo",
		"ejecutá todo",
		"ejecuta",
		"si",
		"sí, dale",
		"confirmo",
		"adelante",
		"hacelo de una vez",
		"OK, DAME LOS RESULTADOS DE UNA VEZ",
		"probá la suite",
		"creá el archivo",
		"inicializá el repo",
		"compilá el proyecto",
	}

	for _, tc := range affirmativeCases {
		if !IsAffirmativeOrExecutionCommand(tc) {
			t.Errorf("se esperaba que IsAffirmativeOrExecutionCommand fuera true para %q", tc)
		}
	}

	negativeCases := []string{
		"¿Cómo estás?",
		"¿Qué herramientas tenés activas?",
		"¿Cuántos tokens tiene tu prompt?",
		"Explicame la diferencia entre Go y Rust",
		"No, no lo hagas",
		"cancelar",
	}

	for _, tc := range negativeCases {
		if IsAffirmativeOrExecutionCommand(tc) {
			t.Errorf("se esperaba que IsAffirmativeOrExecutionCommand fuera false para %q", tc)
		}
	}
}

func TestIsHesitatingOrAskingConfirmation(t *testing.T) {
	hesitantCases := []string{
		"Para habilitar el sandbox en dicho proyecto, se requiere ejecutar:\n```bash\ncd /home/user/proyecto\ngit init\n```",
		"El diagnóstico y los ajustes quedaron definidos. Confirmame si procedo con la inicialización del repo del proyecto",
		"Vos no tenés que hacer nada. ¿Avanzo con la ejecución ahora?",
		"Resultados de la preparación. ¿Disparo la corrida completa ahora?",
		"¿Querés que use proyecto A o proyecto B?",
		"Aguardo tu confirmación para proceder con el despliegue.",
		"Cuando me confirmes inicio las pruebas.",
	}

	for _, tc := range hesitantCases {
		if !IsHesitatingOrAskingConfirmation(tc) {
			t.Errorf("se esperaba que IsHesitatingOrAskingConfirmation fuera true para %q", tc)
		}
	}

	nonHesitantCases := []string{
		"Resultados de la suite de pruebas: PASS. 3 pruebas ejecutadas en 0.006s.",
		"El servicio felix-go está activo y operando en el puerto 8055.",
		"Archivo creado exitosamente en /tmp/test.go.",
		"No se encontraron errores en la compilación.",
	}

	for _, tc := range nonHesitantCases {
		if !IsHesitatingOrAskingConfirmation(tc) {
			continue
		}
		t.Errorf("se esperaba que IsHesitatingOrAskingConfirmation fuera false para %q", tc)
	}
}

func TestIsDelegatingShellOrPlaceholder(t *testing.T) {
	delegating := []string{
		"task ready",
		"```bash\npm2 status || systemctl list-units\n```",
		"```\nls -la\n```",
		"",
	}
	for _, tc := range delegating {
		if !IsDelegatingShellOrPlaceholder(tc) {
			t.Errorf("se esperaba true para %q", tc)
		}
	}

	valid := []string{
		"El servicio web esta activo en el puerto 8080.",
		"Ejecute el comando y el resultado fue:\n```bash\nactive (running)\n```\nTodo operativo.",
	}
	for _, tc := range valid {
		if IsDelegatingShellOrPlaceholder(tc) {
			t.Errorf("se esperaba false para %q", tc)
		}
	}
}

func TestHasToolErrorOutput(t *testing.T) {
	errOutputs := []string{
		"Error ejecutando herramienta exec: exit status 1",
		"Error durante sincronizacion: Timeout 30000ms exceeded",
		"Traceback (most recent call last):\n  File \"app.py\"",
	}
	for _, out := range errOutputs {
		if !HasToolErrorOutput(out) {
			t.Errorf("se esperaba deteccion de error en %q", out)
		}
	}

	okOutputs := []string{
		"Sincronizacion completada. Nuevos registros agregados: 14",
		"OK",
	}
	for _, out := range okOutputs {
		if HasToolErrorOutput(out) {
			t.Errorf("no se esperaba error en %q", out)
		}
	}
}

func TestIsGivingUpOrManualFallback(t *testing.T) {
	if !IsActionRequest("terminalo de una vez") {
		t.Errorf("se esperaba true para 'terminalo de una vez'")
	}
	if !IsGivingUpOrManualFallback("Es necesario exportar las cookies de sesion autenticadas desde el navegador personal.") {
		t.Errorf("se esperaba deteccion de delegacion manual")
	}
	if IsGivingUpOrManualFallback("Se sincronizaron 42 miembros en church_directory.db.") {
		t.Errorf("no se esperaba falso positivo en respuesta exitosa")
	}
}

func TestIsHesitatingLatePhrasesAndReadOnlyToolCall(t *testing.T) {
	lateHesitations := []string{
		"Decime si aplico la edición en el archivo y compilo ahora mismo.",
		"Quedo listo para escribir el cambio y compilar el binario en cuanto me lo indiques.",
	}
	for _, tc := range lateHesitations {
		if !IsHesitatingOrAskingConfirmation(tc) {
			t.Errorf("se esperaba deteccion de hesitacion para %q", tc)
		}
	}

	if !IsReadOnlyToolCall("file_read", `{"path":"main.go"}`) {
		t.Errorf("file_read debe ser solo lectura")
	}
	if !IsReadOnlyToolCall("exec", `{"command":"grep -rn send_voice cmd/"}`) {
		t.Errorf("grep via exec debe ser solo lectura")
	}
	if IsReadOnlyToolCall("exec", `{"command":"go build -o bin/felix ./cmd/felix"}`) {
		t.Errorf("go build no es solo lectura")
	}
	if IsReadOnlyToolCall("exec", `{"command":"cat a.txt > b.txt"}`) {
		t.Errorf("redireccion > no es solo lectura")
	}
}

func TestReadOnlyInlineScriptsAndImplementationIntent(t *testing.T) {
	readOnlyCmds := []string{
		`{"command":"python3 -c 'print(\"a -> b\")'"}`,
		`{"command":"python3 -c 'from bs4 import BeautifulSoup\ns = BeautifulSoup(open(\"index.html\").read(), \"html.parser\")\nprint(len(s.find_all(\"section\")))'"}`,
		`{"command":"curl -s http://127.0.0.1:3500/campus"}`,
		`{"command":"wc -l index.html"}`,
	}
	for _, args := range readOnlyCmds {
		if !IsReadOnlyToolCall("exec", args) {
			t.Errorf("se esperaba solo lectura para exec %s", args)
		}
	}

	writeCmds := []string{
		`{"command":"python3 -c 'with open(\"club.html\", \"w\") as f: f.write(\"ok\")'"}`,
		`{"command":"python3 -c 'from pathlib import Path; Path(\"club.html\").write_text(\"ok\")'"}`,
		`{"command":"curl -X POST http://127.0.0.1:3500/api"}`,
	}
	for _, args := range writeCmds {
		if IsReadOnlyToolCall("exec", args) {
			t.Errorf("no debia clasificarse como solo lectura exec %s", args)
		}
	}

	if !IsReadOnlyToolCall("git_tool", `{"action":"log"}`) {
		t.Errorf("git_tool log debe ser solo lectura")
	}
	if IsReadOnlyToolCall("git_tool", `{"action":"commit"}`) {
		t.Errorf("git_tool commit no debe ser solo lectura")
	}

	for _, cmd := range []string{"Continua", "Hacelos, generalos", "HACELO DE UNA VEZ", "Hacé todo con total autonomía no es necesario que te confirme nuevamente"} {
		if !IsActionRequest(cmd) || !IsImplementationRequest(cmd) {
			t.Errorf("se esperaba IsActionRequest y IsImplementationRequest true para %q", cmd)
		}
	}

	if !IsActionRequest("revisa los logs de pm2") || IsImplementationRequest("revisa los logs de pm2") {
		t.Errorf("revisa los logs debe ser ActionRequest pero no ImplementationRequest")
	}
	if IsActionRequest("¿Cuánta RAM queda libre?") || IsImplementationRequest("¿Cuánta RAM queda libre?") {
		t.Errorf("consulta pura no debe activar ActionRequest ni ImplementationRequest")
	}

	if !IsDeferringPendingWork("Queda lista la estructura para el volcado físico en disco de los 6 archivos HTML.") {
		t.Errorf("debia detectar diferimiento de trabajo pendiente")
	}
	if !IsDeferringPendingWork("Queda pendiente únicamente la generación física de los archivos HTML.") {
		t.Errorf("debia detectar 'queda pendiente'")
	}
}
