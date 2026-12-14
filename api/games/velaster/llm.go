package velaster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// The game master's language model, chosen from the server's environment:
//
//	GEMINI_API_KEY                             → Google Gemini (model: GEMINI_MODEL)
//	CLOUDFLARE_ACCOUNT_ID + CLOUDFLARE_AI_TOKEN → Cloudflare Workers AI (model: CLOUDFLARE_AI_MODEL)
//	neither                                    → the scripted stand-in
//
// VELASTER_MESTRE=gemini|cloudflare|reserva forces one. Keys never reach the phones.
const (
	defaultGeminiModel     = "gemini-3.5-flash-lite"
	defaultCloudflareModel = "@cf/meta/llama-3.3-70b-instruct-fp8-fast"
)

var httpClient = &http.Client{}

func narradorDoAmbiente() Narrador {
	want := os.Getenv("VELASTER_MESTRE")
	gemini := os.Getenv("GEMINI_API_KEY")
	cfAccount, cfToken := os.Getenv("CLOUDFLARE_ACCOUNT_ID"), os.Getenv("CLOUDFLARE_AI_TOKEN")
	switch {
	case want == "reserva":
		return nil
	case gemini != "" && want != "cloudflare":
		return &geminiAPI{key: gemini, model: envOr("GEMINI_MODEL", defaultGeminiModel), base: "https://generativelanguage.googleapis.com"}
	case cfAccount != "" && cfToken != "":
		return &cloudflareAPI{account: cfAccount, token: cfToken, model: envOr("CLOUDFLARE_AI_MODEL", defaultCloudflareModel), base: "https://api.cloudflare.com"}
	}
	return nil
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

var ajusteSchema = map[string]any{"type": "array", "items": map[string]any{
	"type": "object",
	"properties": map[string]any{
		"id": map[string]any{"type": "string"}, "valor": map[string]any{"type": "integer"}, "motivo": map[string]any{"type": "string"},
	},
	"required": []string{"id", "valor"},
}}

// respostaSchema is the answer's shape, for APIs that can enforce it.
var respostaSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"batidas": map[string]any{"type": "array", "items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"tipo": map[string]any{"type": "string", "enum": []string{"narracao", "fala"}},
				"quem": map[string]any{"type": "string"}, "texto": map[string]any{"type": "string"},
				"estado": map[string]any{"type": "string"}, "cenario": map[string]any{"type": "string"},
				"hora":  map[string]any{"type": "string", "enum": []string{"dia", "noite"}},
				"clima": map[string]any{"type": "string"}, "efeito": map[string]any{"type": "string"},
				"entra": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"sai":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
			"required": []string{"tipo", "texto"},
		}},
		"mudancas": map[string]any{"type": "array", "items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"tipo": map[string]any{"type": "string", "enum": []string{"vigor", "item", "afinidade"}},
				"alvo": map[string]any{"type": "string"}, "valor": map[string]any{"type": "integer"},
				"item": map[string]any{"type": "string"}, "npc": map[string]any{"type": "string"}, "motivo": map[string]any{"type": "string"},
			},
			"required": []string{"tipo", "alvo", "valor"},
		}},
		"flags":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"relogios":  ajusteSchema,
		"reputacao": ajusteSchema,
		"destinos": map[string]any{"type": "array", "items": map[string]any{
			"type":       "object",
			"properties": map[string]any{"npc": map[string]any{"type": "string"}, "destino": map[string]any{"type": "string"}},
			"required":   []string{"npc", "destino"},
		}},
		"resumo":    map[string]any{"type": "string"},
		"gancho":    map[string]any{"type": "string"},
		"sugestoes": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	},
	"required": []string{"batidas", "resumo", "gancho"},
}

func postJSON(ctx context.Context, url string, headers map[string]string, body any) ([]byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode/100 != 2 {
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(out[:min(len(out), 300)])))
	}
	return out, nil
}

// ---- Gemini (generateContent with a JSON answer) ----

type geminiAPI struct{ key, model, base string }

func (g *geminiAPI) Nome() string { return "Gemini " + g.model }

func (g *geminiAPI) Narrar(ctx context.Context, sistema, usuario string) ([]byte, error) {
	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": sistema}}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": usuario}}}},
		"generationConfig":  map[string]any{"responseMimeType": "application/json", "temperature": 0.7, "maxOutputTokens": 4096},
	}
	out, err := postJSON(ctx, fmt.Sprintf("%s/v1beta/models/%s:generateContent", g.base, g.model), map[string]string{"x-goog-api-key": g.key}, body)
	if err != nil {
		return nil, fmt.Errorf("gemini: %w", err)
	}
	var r struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, fmt.Errorf("gemini: %w", err)
	}
	var text strings.Builder
	for _, c := range r.Candidates {
		for _, p := range c.Content.Parts {
			text.WriteString(p.Text)
		}
		break
	}
	if text.Len() == 0 {
		return nil, errors.New("gemini: empty answer")
	}
	return []byte(text.String()), nil
}

// ---- Cloudflare Workers AI (chat with JSON mode) ----

type cloudflareAPI struct{ account, token, model, base string }

func (c *cloudflareAPI) Nome() string { return "Workers AI " + c.model }

func (c *cloudflareAPI) Narrar(ctx context.Context, sistema, usuario string) ([]byte, error) {
	body := map[string]any{
		"messages":        []map[string]string{{"role": "system", "content": sistema}, {"role": "user", "content": usuario}},
		"response_format": map[string]any{"type": "json_schema", "json_schema": respostaSchema},
		"max_tokens":      2048,
		"temperature":     0.8,
	}
	out, err := postJSON(ctx, fmt.Sprintf("%s/client/v4/accounts/%s/ai/run/%s", c.base, c.account, c.model), map[string]string{"Authorization": "Bearer " + c.token}, body)
	if err != nil {
		return nil, fmt.Errorf("workers ai: %w", err)
	}
	var r struct {
		Success bool `json:"success"`
		Result  struct {
			Response json.RawMessage `json:"response"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &r); err != nil || !r.Success {
		return nil, fmt.Errorf("workers ai: unexpected answer: %s", strings.TrimSpace(string(out[:min(len(out), 300)])))
	}
	// With JSON mode the answer may come as an object or as a string holding one.
	var s string
	if json.Unmarshal(r.Result.Response, &s) == nil {
		return []byte(s), nil
	}
	if len(r.Result.Response) == 0 {
		return nil, errors.New("workers ai: empty answer")
	}
	return r.Result.Response, nil
}
