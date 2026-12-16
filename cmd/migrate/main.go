// Comando migrate aplica os arquivos de sql/ que ainda não rodaram no banco, em ordem.
// A regra está em internal/migracoes.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JoaoMendes1/nexus-os/internal/migracoes"
)

const (
	// diretorioPadrao é onde o Dockerfile copia a pasta sql/.
	diretorioPadrao = "/app/sql"
	tempoMaximo     = 5 * time.Minute
)

func main() {
	if err := executar(os.Getenv); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: erro: %v\n", err)
		os.Exit(1)
	}
}

func executar(getenv func(string) string) error {
	dbURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if dbURL == "" {
		return errors.New("variável obrigatória DATABASE_URL ausente")
	}
	dir := strings.TrimSpace(getenv("MIGRATIONS_DIR"))
	if dir == "" {
		dir = diretorioPadrao
	}

	lista, err := migracoes.Listar(dir)
	if err != nil {
		return err
	}
	if len(lista) == 0 {
		return fmt.Errorf("nenhuma migration encontrada em %s", dir)
	}

	ctx, cancelar := context.WithTimeout(context.Background(), tempoMaximo)
	defer cancelar()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("conexão com o banco: %w", err)
	}
	defer conn.Close(context.Background())

	aplicadas, err := migracoes.Aplicar(ctx, conn, lista)
	if err != nil {
		return err
	}
	fmt.Printf("migrate: banco sincronizado (%d aplicada(s) agora)\n", aplicadas)
	return nil
}
