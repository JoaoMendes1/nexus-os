package httpapi

import (
	"mime"
	"net/http"

	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// somenteJSON recusa, nas rotas da API, todo POST, PUT ou PATCH que não se declare JSON.
//
// Por quê: um formulário HTML de outro site só consegue mandar texto, formulário ou arquivo.
// Para mandar application/json, o navegador primeiro pergunta ao servidor (CORS), e este
// servidor não autoriza ninguém. O cookie SameSite=Lax já barra outros sites, mas não barra
// outro subdomínio do mesmo domínio (ex.: outro app no mesmo domínio); esta regra barra.
func somenteJSON(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			tipo, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || tipo != "application/json" {
				jsonhttp.Erro(w, http.StatusUnsupportedMediaType, "o pedido precisa ser JSON")
				return
			}
		}
		proximo.ServeHTTP(w, r)
	})
}
