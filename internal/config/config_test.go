package config

import (
	"strings"
	"testing"
)

func ambiente(valores map[string]string) func(string) string {
	return func(chave string) string { return valores[chave] }
}

// completo devolve um ambiente válido, com as chaves extras por cima.
func completo(extras map[string]string) map[string]string {
	base := map[string]string{
		"DATABASE_URL":     "postgres://x",
		"WEBAUTHN_RP_ID":   "localhost",
		"WEBAUTHN_ORIGINS": "http://localhost:8080, http://localhost:5173 ,",
	}
	for k, v := range extras {
		base[k] = v
	}
	return base
}

func TestLoadComTudoPreenchido(t *testing.T) {
	cfg, err := Load(ambiente(completo(map[string]string{"PORT": "9000"})))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Port != "9000" || cfg.DatabaseURL != "postgres://x" {
		t.Fatalf("configuração lida errado: %+v", cfg)
	}
}

func TestLoadUsaPortaPadrao(t *testing.T) {
	cfg, err := Load(ambiente(completo(nil)))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("porta padrão esperada 8080, veio %q", cfg.Port)
	}
}

func TestLoadSemDatabaseURLFalhaComONome(t *testing.T) {
	_, err := Load(ambiente(completo(map[string]string{"DATABASE_URL": "   "})))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("esperado erro citando DATABASE_URL, veio %v", err)
	}
}

func TestLoadLeOrigensSeparadasPorVirgula(t *testing.T) {
	cfg, err := Load(ambiente(completo(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.WebAuthnOrigens) != 2 || cfg.WebAuthnOrigens[1] != "http://localhost:5173" {
		t.Fatalf("origens lidas errado: %q", cfg.WebAuthnOrigens)
	}
}

func TestLoadSemWebAuthnFalhaComOsNomes(t *testing.T) {
	_, err := Load(ambiente(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err == nil || !strings.Contains(err.Error(), "WEBAUTHN_RP_ID") || !strings.Contains(err.Error(), "WEBAUTHN_ORIGINS") {
		t.Fatalf("esperado erro citando as duas variáveis, veio %v", err)
	}
}

func TestURLPublicaVemDaPrimeiraOrigem(t *testing.T) {
	cfg, err := Load(ambiente(completo(nil)))
	if err != nil || cfg.URLPublica != "http://localhost:8080" {
		t.Fatalf("sem URL_PUBLICA: %q %v", cfg.URLPublica, err)
	}
	cfg, _ = Load(ambiente(completo(map[string]string{"URL_PUBLICA": " https://app.exemplo.com/ "})))
	if cfg.URLPublica != "https://app.exemplo.com" {
		t.Fatalf("com URL_PUBLICA: %q", cfg.URLPublica)
	}
}
