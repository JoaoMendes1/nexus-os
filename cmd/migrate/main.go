// Comando migrate aplica os arquivos de sql/ que ainda não rodaram no banco, em ordem.
//
// Cada arquivo roda numa transação própria: ou entra inteiro, ou não entra nada. O
// checksum SHA-256 de cada arquivo aplicado fica em schema_migrations; se um arquivo já
// aplicado for editado, o migrate recusa e o deploy para, porque o repositório deixaria de
// descrever o banco.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// idTrava é um número fixo qualquer: dois migrates ao mesmo tempo disputam a mesma trava
	// no Postgres, e o segundo espera o primeiro terminar.
	idTrava = int64(5_310_270_041)
	// diretorioPadrao é onde o Dockerfile copia a pasta sql/.
	diretorioPadrao = "/app/sql"
	tempoMaximo     = 5 * time.Minute
)

var (
	padraoNome = regexp.MustCompile(`^([0-9]{3})_[a-z0-9_]+\.sql$`)
	// padraoTransacao acha BEGIN/COMMIT/ROLLBACK no início de uma linha: o migrate já
	// envolve o arquivo numa transação, e um COMMIT dentro dele a quebraria no meio.
	padraoTransacao = regexp.MustCompile(`(?im)^\s*(BEGIN|COMMIT|ROLLBACK|START\s+TRANSACTION)\b`)
)

type migration struct {
	Numero   int
	Nome     string
	Conteudo string
	Checksum string
}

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

	migrations, err := listar(dir)
	if err != nil {
		return err
	}
	if len(migrations) == 0 {
		return fmt.Errorf("nenhuma migration encontrada em %s", dir)
	}

	ctx, cancelar := context.WithTimeout(context.Background(), tempoMaximo)
	defer cancelar()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("conexão com o banco: %w", err)
	}
	defer conn.Close(context.Background())

	aplicadas, err := aplicar(ctx, conn, migrations)
	if err != nil {
		return err
	}
	fmt.Printf("migrate: banco sincronizado (%d aplicada(s) agora)\n", aplicadas)
	return nil
}

// listar lê os arquivos NNN_nome.sql do diretório, em ordem de número, e valida cada um.
func listar(dir string) ([]migration, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("leitura de %s: %w", dir, err)
	}

	var lista []migration
	porNumero := map[int]string{}
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		m := padraoNome.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("%s: nome fora do padrão NNN_nome_em_minusculas.sql", e.Name())
		}
		numero, _ := strconv.Atoi(m[1])
		if outro, repetido := porNumero[numero]; repetido {
			return nil, fmt.Errorf("número %03d repetido em %s e %s", numero, outro, e.Name())
		}
		porNumero[numero] = e.Name()

		bruto, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("leitura de %s: %w", e.Name(), err)
		}
		if err := validar(e.Name(), string(bruto)); err != nil {
			return nil, err
		}
		soma := sha256.Sum256(bruto)
		lista = append(lista, migration{
			Numero:   numero,
			Nome:     e.Name(),
			Conteudo: string(bruto),
			Checksum: hex.EncodeToString(soma[:]),
		})
	}

	sort.Slice(lista, func(i, j int) bool { return lista[i].Numero < lista[j].Numero })
	return lista, nil
}

func validar(nome, conteudo string) error {
	if strings.TrimSpace(conteudo) == "" {
		return fmt.Errorf("%s: arquivo vazio", nome)
	}
	if strings.Contains(conteudo, "\r") {
		return fmt.Errorf("%s: fim de linha CRLF; use LF", nome)
	}
	if padraoTransacao.MatchString(conteudo) {
		return fmt.Errorf("%s: não use BEGIN/COMMIT/ROLLBACK no arquivo; o migrate já abre a transação", nome)
	}
	return nil
}

// aplicar roda, sob a trava, cada migration que ainda não está em schema_migrations e
// devolve quantas aplicou.
func aplicar(ctx context.Context, conn *pgx.Conn, migrations []migration) (int, error) {
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", idTrava); err != nil {
		return 0, fmt.Errorf("trava do migrate: %w", err)
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", idTrava) //nolint:errcheck

	// Única tabela criada com IF NOT EXISTS: ela é o registro do próprio migrate, e precisa
	// existir antes de qualquer arquivo de sql/.
	const criarRegistro = `CREATE TABLE IF NOT EXISTS schema_migrations (
		arquivo     text PRIMARY KEY,
		checksum    text NOT NULL,
		aplicado_em timestamptz NOT NULL DEFAULT now()
	)`
	if _, err := conn.Exec(ctx, criarRegistro); err != nil {
		return 0, fmt.Errorf("criação de schema_migrations: %w", err)
	}

	jaAplicadas, err := carregarAplicadas(ctx, conn)
	if err != nil {
		return 0, err
	}

	aplicadasAgora := 0
	for _, m := range migrations {
		if checksum, ok := jaAplicadas[m.Nome]; ok {
			if checksum != m.Checksum {
				return aplicadasAgora, fmt.Errorf(
					"%s já foi aplicada e o arquivo mudou (checksum no banco %s, no arquivo %s); arquivo aplicado nunca é editado, crie um novo",
					m.Nome, checksum, m.Checksum)
			}
			continue
		}

		fmt.Printf("migrate: aplicando %s\n", m.Nome)
		if err := aplicarUma(ctx, conn, m); err != nil {
			return aplicadasAgora, fmt.Errorf("%s: %w", m.Nome, err)
		}
		aplicadasAgora++
	}
	return aplicadasAgora, nil
}

func carregarAplicadas(ctx context.Context, conn *pgx.Conn) (map[string]string, error) {
	linhas, err := conn.Query(ctx, "SELECT arquivo, checksum FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("leitura de schema_migrations: %w", err)
	}
	aplicadas := map[string]string{}
	for linhas.Next() {
		var arquivo, checksum string
		if err := linhas.Scan(&arquivo, &checksum); err != nil {
			return nil, err
		}
		aplicadas[arquivo] = checksum
	}
	return aplicadas, linhas.Err()
}

// aplicarUma roda o arquivo e o registra na mesma transação: se qualquer um dos dois
// falhar, nenhum fica gravado.
func aplicarUma(ctx context.Context, conn *pgx.Conn, m migration) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, m.Conteudo); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			"INSERT INTO schema_migrations (arquivo, checksum) VALUES ($1, $2)", m.Nome, m.Checksum)
		return err
	})
}
