package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildFalso(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	arquivos := map[string]string{
		"index.html":           "<html>app</html>",
		"assets/app-abc123.js": "console.log(1)",
		"manifest.webmanifest": "{}",
	}
	for nome, conteudo := range arquivos {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte(conteudo), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func get(t *testing.T, h http.Handler, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, caminho, nil))
	return rec
}

func TestEstaticos(t *testing.T) {
	h := NewRouter(Deps{Banco: pingerFalso{}, DirEstatico: buildFalso(t)})

	casos := []struct {
		caminho, corpo, cache string
		status                int
	}{
		{"/", "<html>app</html>", "no-cache", http.StatusOK},
		{"/treino", "<html>app</html>", "no-cache", http.StatusOK},
		{"/assets/app-abc123.js", "console.log(1)", "immutable", http.StatusOK},
		{"/assets/nao-existe.js", "", "", http.StatusNotFound},
		// Tentativa de sair da pasta: recusada (400), sem servir nada de fora.
		{"/../../etc/passwd", "", "", http.StatusBadRequest},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			rec := get(t, h, c.caminho)
			if rec.Code != c.status {
				t.Fatalf("status %d, esperado %d", rec.Code, c.status)
			}
			if c.corpo != "" && !strings.Contains(rec.Body.String(), c.corpo) {
				t.Fatalf("corpo %q não contém %q", rec.Body.String(), c.corpo)
			}
			if !strings.Contains(rec.Header().Get("Cache-Control"), c.cache) {
				t.Fatalf("Cache-Control %q, esperado conter %q", rec.Header().Get("Cache-Control"), c.cache)
			}
		})
	}
}

func TestApiInexistenteNaoCaiNoApp(t *testing.T) {
	rec := get(t, NewRouter(Deps{Banco: pingerFalso{}, DirEstatico: buildFalso(t)}), "/api/nao-existe")
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "<html>") {
		t.Fatalf("esperado 404 em JSON, veio %d %q", rec.Code, rec.Body.String())
	}
}

func TestManifestComTipoCerto(t *testing.T) {
	rec := get(t, NewRouter(Deps{Banco: pingerFalso{}, DirEstatico: buildFalso(t)}), "/manifest.webmanifest")
	if tipo := rec.Header().Get("Content-Type"); tipo != "application/manifest+json" {
		t.Fatalf("Content-Type %q, esperado application/manifest+json", tipo)
	}
}

func TestHealthContinuaComEstaticos(t *testing.T) {
	rec := get(t, NewRouter(Deps{Banco: pingerFalso{}, DirEstatico: buildFalso(t)}), "/health")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("o /health não pode cair no index.html: %d %q", rec.Code, rec.Body.String())
	}
}
