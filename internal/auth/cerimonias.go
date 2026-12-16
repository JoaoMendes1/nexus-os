package auth

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

const (
	nomeCookieCerimonia = "nexus_cerimonia"
	validadeCerimonia   = 5 * time.Minute
)

// cerimonia é o que o servidor precisa lembrar entre o "início" e o "fim" de um cadastro ou
// de uma entrada: o desafio sorteado e, no cadastro, para quem é a passkey.
type cerimonia struct {
	dados   webauthn.SessionData
	usuario *Usuario
	// primeiroAcesso marca o cadastro do primeiro usuário, que ainda não existe no banco.
	primeiroAcesso bool
	expira         time.Time
}

// cerimonias guarda as cerimônias em memória. Serve a uma instância só do servidor, que é o
// caso deste app; um restart no meio de um login só obriga a tocar na passkey de novo.
type cerimonias struct {
	mu    sync.Mutex
	itens map[string]cerimonia
	agora func() time.Time
}

func novasCerimonias() *cerimonias {
	return &cerimonias{itens: map[string]cerimonia{}, agora: time.Now}
}

// guardar registra a cerimônia e devolve a chave que vai no cookie.
func (c *cerimonias) guardar(item cerimonia) (string, error) {
	bruto := make([]byte, 24)
	if _, err := rand.Read(bruto); err != nil {
		return "", err
	}
	chave := base64.RawURLEncoding.EncodeToString(bruto)

	c.mu.Lock()
	defer c.mu.Unlock()
	agora := c.agora()
	for k, v := range c.itens {
		if agora.After(v.expira) {
			delete(c.itens, k)
		}
	}
	item.expira = agora.Add(validadeCerimonia)
	c.itens[chave] = item
	return chave, nil
}

// retirar devolve a cerimônia e a apaga: cada desafio vale uma vez só.
func (c *cerimonias) retirar(chave string) (cerimonia, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.itens[chave]
	delete(c.itens, chave)
	if !ok || c.agora().After(item.expira) {
		return cerimonia{}, false
	}
	return item, true
}

func cookieCerimonia(chave string) *http.Cookie {
	return &http.Cookie{
		Name:     nomeCookieCerimonia,
		Value:    chave,
		Path:     "/api/auth",
		MaxAge:   int(validadeCerimonia.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}
