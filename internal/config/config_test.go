package config

import (
	"strings"
	"testing"
)

func ambiente(valores map[string]string) func(string) string {
	return func(chave string) string { return valores[chave] }
}

func TestLoadComTudoPreenchido(t *testing.T) {
	cfg, err := Load(ambiente(map[string]string{"PORT": "9000", "DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Port != "9000" || cfg.DatabaseURL != "postgres://x" {
		t.Fatalf("configuração lida errado: %+v", cfg)
	}
}

func TestLoadUsaPortaPadrao(t *testing.T) {
	cfg, err := Load(ambiente(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("porta padrão esperada 8080, veio %q", cfg.Port)
	}
}

func TestLoadSemDatabaseURLFalhaComONome(t *testing.T) {
	_, err := Load(ambiente(map[string]string{"DATABASE_URL": "   "}))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("esperado erro citando DATABASE_URL, veio %v", err)
	}
}
