// Package testebanco prepara um PostgreSQL descartável para os testes que precisam do schema.
//
// Só roda com TEST_DATABASE_URL definida; sem ela, o teste é pulado. O schema public é apagado
// e recriado a cada chamada, então os pacotes que usam o banco rodam um de cada vez
// (go test -p 1 no CI).
package testebanco

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/migracoes"
)

// Novo devolve um pool ligado a um banco zerado, com todo o sql/ aplicado.
func Novo(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatal(err)
	}
	lista, err := migracoes.Listar(dirSQL())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := migracoes.Aplicar(ctx, conn.Conn(), lista); err != nil {
		t.Fatal(err)
	}
	return pool
}

// dirSQL acha a pasta sql/ a partir deste arquivo, valha de onde o teste rodar.
func dirSQL() string {
	_, arquivo, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(arquivo), "..", "..", "sql")
}
