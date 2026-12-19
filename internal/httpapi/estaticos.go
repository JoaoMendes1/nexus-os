package httpapi

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
)

// A imagem Alpine não traz a tabela de tipos do sistema, e o Go não conhece o manifest do PWA.
func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// estaticos serve o build do frontend (client/dist). Caminho que não é arquivo recebe o
// index.html, porque quem resolve /treino ou /ajustes é o roteador do React, no navegador.
func estaticos(dir string) http.Handler {
	arquivos := os.DirFS(dir)
	servidor := http.FileServerFS(arquivos)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Nenhuma página do app abre dentro de outro site: um site que embutisse a tela
		// "Conectar o Claude" poderia induzir o clique em "Permitir".
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		// path.Clean remove "..": o os.DirFS já recusa sair da pasta, e isto evita a tentativa.
		nome := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		if nome != "" {
			if info, err := fs.Stat(arquivos, nome); err == nil && !info.IsDir() {
				// Os arquivos de assets/ têm o hash do conteúdo no nome: podem ficar em cache
				// por um ano, porque uma versão nova sempre tem outro nome.
				if strings.HasPrefix(nome, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if nome == "sw.js" {
					w.Header().Set("Cache-Control", "no-cache")
				}
				servidor.ServeHTTP(w, r)
				return
			}
			// Arquivo com extensão que não existe é 404 de verdade, não a tela do app.
			if path.Ext(nome) != "" {
				http.NotFound(w, r)
				return
			}
		}

		// O index.html nunca fica em cache: é ele que aponta para os assets da versão nova.
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, arquivos, "index.html")
	})
}
