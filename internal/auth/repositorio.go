package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

var (
	errNaoEncontrado    = errors.New("não encontrado")
	errJaExisteUsuario  = errors.New("o primeiro acesso já foi feito")
	idTravaPrimeiroUser = int64(5_310_270_042)
)

// Repositorio é o que o login precisa do banco. A interface permite testar os handlers
// sem banco; a implementação de verdade é a repoPostgres.
type Repositorio interface {
	ContarUsuarios(ctx context.Context) (int64, error)
	BuscarUsuario(ctx context.Context, id pgtype.UUID) (*Usuario, error)
	CriarPrimeiroUsuario(ctx context.Context, u *Usuario, cred *webauthn.Credential) error
	AdicionarCredencial(ctx context.Context, userID pgtype.UUID, cred *webauthn.Credential) error
	AtualizarCredencial(ctx context.Context, userID pgtype.UUID, cred *webauthn.Credential) error
	CriarSessao(ctx context.Context, hash []byte, userID pgtype.UUID, expira time.Time, userAgent string) error
	BuscarSessao(ctx context.Context, hash []byte) (pgtype.UUID, error)
	ApagarSessao(ctx context.Context, hash []byte) error
	// Códigos de recuperação: só os hashes passam por aqui.
	SubstituirCodigos(ctx context.Context, userID pgtype.UUID, hashes [][]byte) error
	UsarCodigo(ctx context.Context, hash []byte) (pgtype.UUID, error)
	ContarCodigos(ctx context.Context, userID pgtype.UUID) (restantes, total int64, err error)
}

type repoPostgres struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

// NovoRepositorio devolve o repositório que fala com o PostgreSQL.
func NovoRepositorio(pool *pgxpool.Pool) Repositorio {
	return &repoPostgres{pool: pool, q: db.New(pool)}
}

func (r *repoPostgres) ContarUsuarios(ctx context.Context) (int64, error) {
	return r.q.ContarUsuarios(ctx)
}

func (r *repoPostgres) BuscarUsuario(ctx context.Context, id pgtype.UUID) (*Usuario, error) {
	linha, err := r.q.BuscarUsuario(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNaoEncontrado
	}
	if err != nil {
		return nil, err
	}
	creds, err := r.q.ListarCredenciaisDoUsuario(ctx, id)
	if err != nil {
		return nil, err
	}
	u := &Usuario{ID: linha.ID, Nome: linha.DisplayName}
	for _, c := range creds {
		var cred webauthn.Credential
		if err := json.Unmarshal(c.Data, &cred); err != nil {
			return nil, fmt.Errorf("credencial %x ilegível: %w", c.ID, err)
		}
		u.Credenciais = append(u.Credenciais, cred)
	}
	return u, nil
}

// CriarPrimeiroUsuario grava o usuário e a passkey juntos, e só se ainda não houver
// usuário: a trava faz dois cadastros simultâneos virarem um só.
func (r *repoPostgres) CriarPrimeiroUsuario(ctx context.Context, u *Usuario, cred *webauthn.Credential) error {
	dados, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", idTravaPrimeiroUser); err != nil {
			return err
		}
		q := r.q.WithTx(tx)
		total, err := q.ContarUsuarios(ctx)
		if err != nil {
			return err
		}
		if total > 0 {
			return errJaExisteUsuario
		}
		if _, err := q.CriarUsuario(ctx, db.CriarUsuarioParams{ID: u.ID, DisplayName: u.Nome}); err != nil {
			return err
		}
		return q.CriarCredencial(ctx, db.CriarCredencialParams{ID: cred.ID, UserID: u.ID, Data: dados})
	})
}

func (r *repoPostgres) AdicionarCredencial(ctx context.Context, userID pgtype.UUID, cred *webauthn.Credential) error {
	dados, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	return r.q.CriarCredencial(ctx, db.CriarCredencialParams{ID: cred.ID, UserID: userID, Data: dados})
}

func (r *repoPostgres) AtualizarCredencial(ctx context.Context, userID pgtype.UUID, cred *webauthn.Credential) error {
	dados, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	return r.q.AtualizarCredencialUsada(ctx, db.AtualizarCredencialUsadaParams{ID: cred.ID, Data: dados, UserID: userID})
}

func (r *repoPostgres) CriarSessao(ctx context.Context, hash []byte, userID pgtype.UUID, expira time.Time, userAgent string) error {
	// Aproveita o login para limpar as sessões vencidas: elas já não valem, só ocupam espaço.
	if err := r.q.ApagarSessoesVencidas(ctx); err != nil {
		return err
	}
	return r.q.CriarSessao(ctx, db.CriarSessaoParams{
		TokenHash: hash,
		UserID:    userID,
		ExpiresAt: pgtype.Timestamptz{Time: expira, Valid: true},
		UserAgent: pgtype.Text{String: userAgent, Valid: userAgent != ""},
	})
}

func (r *repoPostgres) BuscarSessao(ctx context.Context, hash []byte) (pgtype.UUID, error) {
	linha, err := r.q.BuscarSessaoValida(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, errNaoEncontrado
	}
	if err != nil {
		return pgtype.UUID{}, err
	}
	if err := r.q.MarcarSessaoVista(ctx, hash); err != nil {
		return pgtype.UUID{}, err
	}
	return linha.UserID, nil
}

func (r *repoPostgres) ApagarSessao(ctx context.Context, hash []byte) error {
	return r.q.ApagarSessao(ctx, hash)
}

// SubstituirCodigos apaga os códigos antigos e grava os novos numa transação: nunca fica
// um meio-termo com códigos velhos ainda valendo.
func (r *repoPostgres) SubstituirCodigos(ctx context.Context, userID pgtype.UUID, hashes [][]byte) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if err := q.ApagarCodigosDeRecuperacao(ctx, userID); err != nil {
			return err
		}
		for _, h := range hashes {
			if err := q.CriarCodigoDeRecuperacao(ctx, db.CriarCodigoDeRecuperacaoParams{CodeHash: h, UserID: userID}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repoPostgres) UsarCodigo(ctx context.Context, hash []byte) (pgtype.UUID, error) {
	id, err := r.q.UsarCodigoDeRecuperacao(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, errNaoEncontrado
	}
	return id, err
}

func (r *repoPostgres) ContarCodigos(ctx context.Context, userID pgtype.UUID) (int64, int64, error) {
	c, err := r.q.ContarCodigosDeRecuperacao(ctx, userID)
	return c.Restantes, c.Total, err
}
