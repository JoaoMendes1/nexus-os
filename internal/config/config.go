// Package config lê a configuração do ambiente e recusa subir sem o que é obrigatório.
package config

import (
	"fmt"
	"strings"
)

// Config reúne o que o servidor precisa para subir.
type Config struct {
	Port        string
	DatabaseURL string
	// StaticDir é a pasta do build do frontend. Opcional: vazia, o servidor serve só a API.
	StaticDir string

	// WebAuthnRPID é o domínio ao qual as passkeys ficam presas (ex.: localhost).
	WebAuthnRPID string
	// WebAuthnOrigens são os endereços de onde o app é aberto (ex.: http://localhost:8080).
	WebAuthnOrigens []string
	// BootstrapToken libera o cadastro da primeira passkey. Opcional: vazio, desliga.
	BootstrapToken string
	// DadosIniciais é um arquivo de importação (fora do Git) que entra sozinho numa conta
	// ainda vazia. Só para o ambiente local; vazio, desliga.
	DadosIniciais string
}

// Load lê a configuração por getenv (os.Getenv em produção; um mapa nos testes).
// Variável obrigatória ausente vira erro com o nome dela, para o boot falhar com a causa no log.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:        strings.TrimSpace(getenv("PORT")),
		DatabaseURL: strings.TrimSpace(getenv("DATABASE_URL")),
		StaticDir:   strings.TrimSpace(getenv("STATIC_DIR")),

		WebAuthnRPID:   strings.TrimSpace(getenv("WEBAUTHN_RP_ID")),
		BootstrapToken: strings.TrimSpace(getenv("BOOTSTRAP_TOKEN")),
		DadosIniciais:  strings.TrimSpace(getenv("DADOS_INICIAIS")),
	}
	for _, origem := range strings.Split(getenv("WEBAUTHN_ORIGINS"), ",") {
		if origem = strings.TrimSpace(origem); origem != "" {
			cfg.WebAuthnOrigens = append(cfg.WebAuthnOrigens, origem)
		}
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	var faltando []string
	if cfg.DatabaseURL == "" {
		faltando = append(faltando, "DATABASE_URL")
	}
	if cfg.WebAuthnRPID == "" {
		faltando = append(faltando, "WEBAUTHN_RP_ID")
	}
	if len(cfg.WebAuthnOrigens) == 0 {
		faltando = append(faltando, "WEBAUTHN_ORIGINS")
	}
	if len(faltando) > 0 {
		return Config{}, fmt.Errorf("variáveis obrigatórias ausentes: %s", strings.Join(faltando, ", "))
	}
	return cfg, nil
}
