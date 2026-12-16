package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	nomeCookieSessao = "nexus_sessao"
	// duracaoSessao é a validade máxima de um login. Entrar de novo é um toque na passkey,
	// então a sessão pode ser curta sem incomodar.
	duracaoSessao = 7 * 24 * time.Hour
)

// novoToken sorteia 32 bytes. O token vai para o cookie; o banco guarda só o hash dele.
func novoToken() (token string, hash []byte, err error) {
	bruto := make([]byte, 32)
	if _, err := rand.Read(bruto); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(bruto)
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}

// cookieSessao monta o cookie: HttpOnly (o JavaScript não lê), Secure (só HTTPS; os
// navegadores aceitam em http://localhost) e SameSite=Lax (outro site não manda POST com ele).
func cookieSessao(token string, expira time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     nomeCookieSessao,
		Value:    token,
		Path:     "/",
		Expires:  expira,
		MaxAge:   int(time.Until(expira).Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func cookieSessaoApagado() *http.Cookie {
	return &http.Cookie{
		Name:     nomeCookieSessao,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}
