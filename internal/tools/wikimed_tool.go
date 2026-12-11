package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// WikiMedTool permite consultar articulos medicos y primeros auxilios desde la instancia local de Kiwix WikiMed.
type WikiMedTool struct {
	BaseURL string
	CLIPath string
}

func (t *WikiMedTool) Name() string { return "wikimed_search" }
func (t *WikiMedTool) Description() string {
	return "Consulta la enciclopedia medica offline WikiMed en el servidor local (patologias, sintomas, farmacos, dosis, primeros auxilios, emergencias y protocolos clinicos). Retorna texto estructurado y limpio."
}

func (t *WikiMedTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "Termino medico, sintoma o patologia a buscar (ej: 'apendicitis', 'paracetamol dosis', 'torniquete hemorragia', 'anafilaxia').",
			},
			"max_words": map[string]any{
				"type":        "integer",
				"description": "Cantidad maxima de palabras a retornar del articulo principal (por defecto 1000).",
			},
		},
		"required": []string{"query"},
	}
}

func (t *WikiMedTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		Query    string `json:"query"`
		MaxWords int    `json:"max_words"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", err
	}

	query := strings.TrimSpace(params.Query)
	if query == "" {
		return "", errors.New("el parametro query no puede estar vacio")
	}

	maxWords := params.MaxWords
	if maxWords <= 0 || maxWords > 3000 {
		maxWords = 1000
	}

	cliPath := t.CLIPath
	if cliPath == "" {
		if found, err := exec.LookPath("wikimed"); err == nil {
			cliPath = found
		}
	}
	if cliPath == "" {
		return "", errors.New("wikimed no esta instalado en PATH")
	}

	// 1. Intentar ejecucion via CLI local
	execCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(execCtx, cliPath, query, "--max-words", fmt.Sprintf("%d", maxWords))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err == nil && stdout.Len() > 0 {
		res := strings.TrimSpace(stdout.String())
		if len(res) > 12000 {
			res = res[:12000] + "\n\n[... Truncado por tamano maximo ...]"
		}
		return res, nil
	}

	// 2. Fallback HTTP directo a kiwix-serve
	baseURL := t.BaseURL
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8090"
	}
	return t.fallbackHTTP(ctx, baseURL, query, maxWords)
}

func (t *WikiMedTool) fallbackHTTP(ctx context.Context, baseURL, query string, maxWords int) (string, error) {
	client := &http.Client{Timeout: 6 * time.Second}
	book := "wikipedia_es_medicine_maxi_2026-10"

	// Buscar sugerencia o busqueda por contenido
	searchURL := fmt.Sprintf("%s/search?content=%s&pattern=%s", baseURL, book, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error de conexion con kiwix-serve en %s: %w", baseURL, err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	html := buf.String()

	reLink := regexp.MustCompile(fmt.Sprintf(`href="/content/%s/([^"]+)"`, book))
	matches := reLink.FindAllStringSubmatch(html, 10)
	if len(matches) == 0 {
		return fmt.Sprintf("No se encontraron articulos en WikiMed para: '%s'", query), nil
	}

	targetPath := matches[0][1]
	artURL := fmt.Sprintf("%s/content/%s/%s", baseURL, book, targetPath)
	reqArt, err := http.NewRequestWithContext(ctx, "GET", artURL, nil)
	if err != nil {
		return "", err
	}

	respArt, err := client.Do(reqArt)
	if err != nil {
		return "", fmt.Errorf("error obteniendo articulo %s: %w", targetPath, err)
	}
	defer respArt.Body.Close()

	buf.Reset()
	_, _ = buf.ReadFrom(respArt.Body)
	artHTML := buf.String()

	// Limpieza basica de HTML
	reClean := regexp.MustCompile(`(?is)<(script|style|nav).*?>.*?</\1>`)
	artHTML = reClean.ReplaceAllString(artHTML, " ")
	reTags := regexp.MustCompile(`(?is)<.*?>`)
	artText := reTags.ReplaceAllString(artHTML, " ")

	words := strings.Fields(artText)
	if len(words) > maxWords {
		words = words[:maxWords]
	}

	decodedTitle, _ := url.PathUnescape(targetPath)
	return fmt.Sprintf("=== FUENTE WIKIMED (HTTP): %s ===\n\n%s", decodedTitle, strings.Join(words, " ")), nil
}
