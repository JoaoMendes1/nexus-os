package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func escrever(t *testing.T, dir, nome, conteudo string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, nome), []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestListarOrdenaPorNumero(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "002_b.sql", "SELECT 2;\n")
	escrever(t, dir, "001_a.sql", "SELECT 1;\n")
	escrever(t, dir, "LEIAME.md", "ignorado")

	lista, err := listar(dir)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(lista) != 2 || lista[0].Nome != "001_a.sql" || lista[1].Nome != "002_b.sql" {
		t.Fatalf("ordem errada: %+v", lista)
	}
}

func TestListarRecusa(t *testing.T) {
	casos := map[string]map[string]string{
		"número repetido":     {"001_a.sql": "SELECT 1;\n", "001_b.sql": "SELECT 1;\n"},
		"nome fora do padrão": {"1_a.sql": "SELECT 1;\n"},
		"arquivo vazio":       {"001_a.sql": "  \n"},
		"CRLF":                {"001_a.sql": "SELECT 1;\r\n"},
		"COMMIT no arquivo":   {"001_a.sql": "SELECT 1;\nCOMMIT;\n"},
	}
	for nome, arquivos := range casos {
		t.Run(nome, func(t *testing.T) {
			dir := t.TempDir()
			for arquivo, conteudo := range arquivos {
				escrever(t, dir, arquivo, conteudo)
			}
			if _, err := listar(dir); err == nil {
				t.Fatal("esperado erro, veio nil")
			}
		})
	}
}

func TestExecutarSemDatabaseURL(t *testing.T) {
	err := executar(func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("esperado erro citando DATABASE_URL, veio %v", err)
	}
}

// bancoLimpo conecta e zera o schema public, antes e depois do teste.
func bancoLimpo(t *testing.T, dbURL string) *pgx.Conn {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	limpar := func() {
		if _, err := conn.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
			t.Fatal(err)
		}
	}
	limpar()
	// t.Cleanup roda na ordem inversa: primeiro limpa, depois fecha a conexão.
	t.Cleanup(func() { conn.Close(ctx) })
	t.Cleanup(limpar)
	return conn
}

// TestAplicarNoBancoDeVerdade roda só com TEST_DATABASE_URL apontando para um banco
// descartável: ele cria e apaga tabelas.
func TestAplicarNoBancoDeVerdade(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	conn := bancoLimpo(t, dbURL)

	migrations, err := listar("../../sql")
	if err != nil {
		t.Fatalf("sql/ inválida: %v", err)
	}

	if n, err := aplicar(ctx, conn, migrations); err != nil || n != len(migrations) {
		t.Fatalf("primeira aplicação: n=%d err=%v", n, err)
	}
	if n, err := aplicar(ctx, conn, migrations); err != nil || n != 0 {
		t.Fatalf("segunda aplicação deveria não fazer nada: n=%d err=%v", n, err)
	}

	editada := append([]migration(nil), migrations...)
	editada[0].Checksum = "outro"
	if _, err := aplicar(ctx, conn, editada); err == nil || !strings.Contains(err.Error(), "nunca é editado") {
		t.Fatalf("arquivo editado deveria ser recusado, veio %v", err)
	}

	quebrada := append(append([]migration(nil), migrations...), migration{
		Numero: 999, Nome: "999_quebrada.sql", Conteudo: "CREATE TABLE ok_parcial (id int); SELECT * FROM nao_existe;", Checksum: "x",
	})
	if _, err := aplicar(ctx, conn, quebrada); err == nil {
		t.Fatal("migration com erro deveria falhar")
	}
	var existe bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('ok_parcial') IS NOT NULL").Scan(&existe); err != nil {
		t.Fatal(err)
	}
	if existe {
		t.Fatal("migration com erro deixou metade aplicada; a transação deveria desfazer tudo")
	}
}

// TestSchemaRecusaVinculoEntreUsuarios confere a chave estrangeira composta do sql/001.
func TestSchemaRecusaVinculoEntreUsuarios(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	conn := bancoLimpo(t, dbURL)

	migrations, err := listar("../../sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := aplicar(ctx, conn, migrations); err != nil {
		t.Fatal(err)
	}

	var dono, outro string
	var plano int64
	if err := conn.QueryRow(ctx, "INSERT INTO users DEFAULT VALUES RETURNING id").Scan(&dono); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, "INSERT INTO users DEFAULT VALUES RETURNING id").Scan(&outro); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx,
		"INSERT INTO workout_plans (user_id, name, active) VALUES ($1, 'PPL', true) RETURNING id", dono).Scan(&plano); err != nil {
		t.Fatal(err)
	}

	if _, err := conn.Exec(ctx,
		"INSERT INTO plan_workouts (user_id, plan_id, name, sequence) VALUES ($1, $2, 'Push A', 1)", dono, plano); err != nil {
		t.Fatalf("o dono deveria conseguir: %v", err)
	}
	if _, err := conn.Exec(ctx,
		"INSERT INTO plan_workouts (user_id, plan_id, name, sequence) VALUES ($1, $2, 'Intruso', 2)", outro, plano); err == nil {
		t.Fatal("outro usuário não deveria conseguir pendurar um treino no plano do dono")
	}
}
