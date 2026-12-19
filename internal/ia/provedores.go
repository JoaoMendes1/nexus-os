// Package ia reúne a camada de IA do app: cascata gratuita (Groq, OpenRouter e Gemini) com
// fallback determinístico local, RAG híbrido sobre as notas de treino e comandos por voz/texto.
package ia

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// ErrIndisponivel sinaliza falha ou ausência de serviço externo de IA; vira HTTP 503 na API.
var ErrIndisponivel = errors.New("serviço de IA indisponível")

// Config carrega as chaves opcionais de provedores gratuitos. Todas podem ficar vazias: nesse
// caso o app continua operando com o interpretador local e busca lexical em português.
type Config struct {
	GroqAPIKey       string
	OpenRouterAPIKey string
	GeminiAPIKey     string
	// URLs opcionais para testes com httptest; vazias usam os endpoints oficiais.
	GroqBaseURL       string
	OpenRouterBaseURL string
	GeminiBaseURL     string
	ClienteHTTP       *http.Client
}

// Modelos atuais (dezembro/2026) nos planos gratuitos de cada provedor.
var (
	modelosGroqJSON       = []string{"openai/gpt-oss-120b", "llama-3.3-70b-versatile"}
	modeloGroqWhisper     = "whisper-large-v3-turbo"
	modelosOpenRouterFree = []string{
		"meta-llama/llama-3.3-70b-instruct:free",
		"qwen/qwen3-32b:free",
		"google/gemma-3-27b-it:free",
	}
	modelosGeminiJSON    = []string{"gemini-3.8-flash", "gemini-3.7-flash", "gemini-3.6-flash", "gemini-3.5-flash-lite"}
	modeloGeminiEmbed    = "gemini-embedding-001"
	dimensaoEmbedding    = 768
	limiteRespostaAPI    = int64(2 << 20)
	timeoutPadraoCliente = 25 * time.Second
)

type clienteProvedores struct {
	cfg        Config
	httpClient *http.Client
}

func novoClienteProvedores(cfg Config) *clienteProvedores {
	if cfg.GroqBaseURL == "" {
		cfg.GroqBaseURL = "https://api.groq.com/openai/v1"
	}
	if cfg.OpenRouterBaseURL == "" {
		cfg.OpenRouterBaseURL = "https://openrouter.ai/api/v1"
	}
	if cfg.GeminiBaseURL == "" {
		cfg.GeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"
	}
	hc := cfg.ClienteHTTP
	if hc == nil {
		hc = &http.Client{Timeout: timeoutPadraoCliente}
	}
	return &clienteProvedores{cfg: cfg, httpClient: hc}
}

// EstadoProvedores informa ao frontend o que está habilitado sem expor chaves.
type EstadoProvedores struct {
	Groq          bool `json:"groq"`
	OpenRouter    bool `json:"openrouter"`
	Gemini        bool `json:"gemini"`
	VozDisponivel bool `json:"voz_disponivel"`
	Embeddings    bool `json:"embeddings"`
	FallbackLocal bool `json:"fallback_local"`
}

func (c *clienteProvedores) estado() EstadoProvedores {
	g := strings.TrimSpace(c.cfg.GroqAPIKey) != ""
	o := strings.TrimSpace(c.cfg.OpenRouterAPIKey) != ""
	gm := strings.TrimSpace(c.cfg.GeminiAPIKey) != ""
	return EstadoProvedores{
		Groq:          g,
		OpenRouter:    o,
		Gemini:        gm,
		VozDisponivel: g || gm,
		Embeddings:    gm,
		FallbackLocal: true,
	}
}

// gerarJSON tenta Groq -> OpenRouter gratuito -> Gemini em cascata. Devolve o JSON bruto e o
// nome do provedor que respondeu.
func (c *clienteProvedores) gerarJSON(ctx context.Context, sistema, usuario string) (string, string, error) {
	var erros []string
	if strings.TrimSpace(c.cfg.GroqAPIKey) != "" {
		if txt, err := c.gerarJSONOpenAICompat(ctx, c.cfg.GroqBaseURL, c.cfg.GroqAPIKey, modelosGroqJSON, sistema, usuario, false); err == nil {
			return txt, "groq", nil
		} else {
			erros = append(erros, "groq: "+err.Error())
		}
	}
	if strings.TrimSpace(c.cfg.OpenRouterAPIKey) != "" {
		if txt, err := c.gerarJSONOpenAICompat(ctx, c.cfg.OpenRouterBaseURL, c.cfg.OpenRouterAPIKey, modelosOpenRouterFree, sistema, usuario, true); err == nil {
			return txt, "openrouter", nil
		} else {
			erros = append(erros, "openrouter: "+err.Error())
		}
	}
	if strings.TrimSpace(c.cfg.GeminiAPIKey) != "" {
		if txt, err := c.gerarJSONGemini(ctx, sistema, usuario, false); err == nil {
			return txt, "gemini", nil
		} else {
			erros = append(erros, "gemini: "+err.Error())
		}
	}
	if len(erros) == 0 {
		return "", "", fmt.Errorf("%w: nenhuma chave de IA configurada", ErrIndisponivel)
	}
	return "", "", fmt.Errorf("%w: %s", ErrIndisponivel, strings.Join(erros, "; "))
}

// transcreverAudio usa Groq Whisper (rápido e gratuito) e cai para Gemini multimodal se só a
// chave do Gemini estiver configurada.
func (c *clienteProvedores) transcreverAudio(ctx context.Context, audio []byte, mimeType string) (string, string, error) {
	var erros []string
	if strings.TrimSpace(c.cfg.GroqAPIKey) != "" {
		if txt, err := c.transcreverGroq(ctx, audio, mimeType); err == nil {
			return txt, "groq-whisper", nil
		} else {
			erros = append(erros, "groq: "+err.Error())
		}
	}
	if strings.TrimSpace(c.cfg.GeminiAPIKey) != "" {
		if txt, err := c.transcreverGemini(ctx, audio, mimeType); err == nil {
			return txt, "gemini-audio", nil
		} else {
			erros = append(erros, "gemini: "+err.Error())
		}
	}
	if len(erros) == 0 {
		return "", "", fmt.Errorf("%w: configure GROQ_API_KEY ou GEMINI_API_KEY para usar comando por voz", ErrIndisponivel)
	}
	return "", "", fmt.Errorf("%w: %s", ErrIndisponivel, strings.Join(erros, "; "))
}

func (c *clienteProvedores) gerarJSONOpenAICompat(ctx context.Context, baseURL, apiKey string, modelos []string, sistema, usuario string, openRouter bool) (string, error) {
	var ultimoErr error
	for _, modelo := range modelos {
		corpo := map[string]any{
			"model":       modelo,
			"temperature": 0.1,
			"messages": []map[string]string{
				{"role": "system", "content": sistema},
				{"role": "user", "content": usuario},
			},
		}
		if !openRouter {
			corpo["response_format"] = map[string]string{"type": "json_object"}
		}
		raw, _ := json.Marshal(corpo)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(raw))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")
		if openRouter {
			req.Header.Set("HTTP-Referer", "https://nexus.joaomendes.dev.br")
			req.Header.Set("X-Title", "NexusOS")
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			ultimoErr = err
			continue
		}
		dados, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaAPI))
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			ultimoErr = fmt.Errorf("status %d (%s)", resp.StatusCode, modelo)
			continue
		}
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(dados, &out); err != nil || len(out.Choices) == 0 {
			ultimoErr = fmt.Errorf("resposta inválida (%s)", modelo)
			continue
		}
		limpo := extrairBlocoJSON(out.Choices[0].Message.Content)
		if limpo == "" {
			ultimoErr = fmt.Errorf("sem JSON na resposta (%s)", modelo)
			continue
		}
		return limpo, nil
	}
	if ultimoErr == nil {
		ultimoErr = errors.New("nenhum modelo respondeu")
	}
	return "", ultimoErr
}

func (c *clienteProvedores) gerarJSONGemini(ctx context.Context, sistema, usuario string, comBuscaWeb bool) (string, error) {
	var ultimoErr error
	for _, modelo := range modelosGeminiJSON {
		genCfg := map[string]any{"temperature": 0.1}
		if !comBuscaWeb {
			genCfg["responseMimeType"] = "application/json"
		}
		corpo := map[string]any{
			"systemInstruction": map[string]any{"parts": []map[string]string{{"text": sistema}}},
			"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": usuario}}}},
			"generationConfig":  genCfg,
		}
		if comBuscaWeb {
			corpo["tools"] = []map[string]any{{"google_search": map[string]any{}}}
		}
		raw, _ := json.Marshal(corpo)
		endpoint := fmt.Sprintf("%s/models/%s:generateContent?key=%s", strings.TrimRight(c.cfg.GeminiBaseURL, "/"), modelo, c.cfg.GeminiAPIKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			ultimoErr = err
			continue
		}
		dados, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaAPI))
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			ultimoErr = fmt.Errorf("status %d (%s)", resp.StatusCode, modelo)
			continue
		}
		txt := extrairTextoGemini(dados)
		limpo := extrairBlocoJSON(txt)
		if limpo == "" {
			ultimoErr = fmt.Errorf("sem JSON (%s)", modelo)
			continue
		}
		return limpo, nil
	}
	if ultimoErr == nil {
		ultimoErr = errors.New("nenhum modelo Gemini respondeu")
	}
	return "", ultimoErr
}

func (c *clienteProvedores) transcreverGroq(ctx context.Context, audio []byte, mimeType string) (string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	ext := extensaoAudio(mimeType)
	part, err := mw.CreateFormFile("file", "comando."+ext)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audio); err != nil {
		return "", err
	}
	_ = mw.WriteField("model", modeloGroqWhisper)
	_ = mw.WriteField("language", "pt")
	_ = mw.WriteField("response_format", "json")
	if err := mw.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.GroqBaseURL, "/")+"/audio/transcriptions", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.GroqAPIKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaAPI))
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(dados, &out); err != nil || strings.TrimSpace(out.Text) == "" {
		return "", errors.New("transcrição vazia")
	}
	return strings.TrimSpace(out.Text), nil
}

func (c *clienteProvedores) transcreverGemini(ctx context.Context, audio []byte, mimeType string) (string, error) {
	if mimeType == "" {
		mimeType = "audio/webm"
	}
	b64 := base64.StdEncoding.EncodeToString(audio)
	var ultimoErr error
	for _, modelo := range modelosGeminiJSON {
		corpo := map[string]any{
			"contents": []map[string]any{{
				"role": "user",
				"parts": []map[string]any{
					{"text": "Transcreva fielmente em português do Brasil o áudio de comando de treino a seguir. Devolva apenas o texto falado, sem comentários."},
					{"inlineData": map[string]string{"mimeType": mimeType, "data": b64}},
				},
			}},
			"generationConfig": map[string]any{"temperature": 0},
		}
		raw, _ := json.Marshal(corpo)
		endpoint := fmt.Sprintf("%s/models/%s:generateContent?key=%s", strings.TrimRight(c.cfg.GeminiBaseURL, "/"), modelo, c.cfg.GeminiAPIKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			ultimoErr = err
			continue
		}
		dados, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaAPI))
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			ultimoErr = fmt.Errorf("status %d (%s)", resp.StatusCode, modelo)
			continue
		}
		if txt := strings.TrimSpace(extrairTextoGemini(dados)); txt != "" {
			return txt, nil
		}
	}
	if ultimoErr == nil {
		ultimoErr = errors.New("transcrição vazia no Gemini")
	}
	return "", ultimoErr
}

// gerarEmbedding devolve um vetor de 768 floats via gemini-embedding-001.
func (c *clienteProvedores) gerarEmbedding(ctx context.Context, texto string) ([]float32, error) {
	if strings.TrimSpace(c.cfg.GeminiAPIKey) == "" {
		return nil, fmt.Errorf("%w: GEMINI_API_KEY ausente para embeddings", ErrIndisponivel)
	}
	corpo := map[string]any{
		"model":                "models/" + modeloGeminiEmbed,
		"content":              map[string]any{"parts": []map[string]string{{"text": texto}}},
		"outputDimensionality": dimensaoEmbedding,
	}
	raw, _ := json.Marshal(corpo)
	endpoint := fmt.Sprintf("%s/models/%s:embedContent?key=%s", strings.TrimRight(c.cfg.GeminiBaseURL, "/"), modeloGeminiEmbed, c.cfg.GeminiAPIKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrIndisponivel, err)
	}
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaAPI))
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: embedding status %d", ErrIndisponivel, resp.StatusCode)
	}
	var out struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.Unmarshal(dados, &out); err != nil || len(out.Embedding.Values) == 0 {
		return nil, fmt.Errorf("%w: embedding vazio", ErrIndisponivel)
	}
	return out.Embedding.Values, nil
}

func extrairTextoGemini(dados []byte) string {
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(dados, &out); err != nil || len(out.Candidates) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, p := range out.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	return sb.String()
}

// extrairBlocoJSON limpa cercas markdown (```json ... ```) quando um modelo gratuito envolve a
// resposta em bloco de código.
func extrairBlocoJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			return strings.TrimSpace(s[i : j+1])
		}
	}
	return ""
}

func extensaoAudio(mimeType string) string {
	m := strings.ToLower(strings.Split(mimeType, ";")[0])
	switch strings.TrimSpace(m) {
	case "audio/mp4", "audio/m4a", "audio/aac":
		return "m4a"
	case "audio/mpeg", "audio/mp3":
		return "mp3"
	case "audio/ogg":
		return "ogg"
	case "audio/wav":
		return "wav"
	default:
		return "webm"
	}
}
