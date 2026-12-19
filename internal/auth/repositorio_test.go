package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/JoaoMendes1/nexus-os/internal/testebanco"
)

// Roda só com TEST_DATABASE_URL (ver internal/testebanco).
func repoDeTeste(t *testing.T) Repositorio {
	t.Helper()
	return NovoRepositorio(testebanco.Novo(t))
}

func TestRepositorioPrimeiroUsuarioSoUmaVez(t *testing.T) {
	repo := repoDeTeste(t)
	ctx := context.Background()

	id, _ := novoUUID()
	cred := &webauthn.Credential{ID: []byte("cred-1"), PublicKey: []byte("chave")}
	if err := repo.CriarPrimeiroUsuario(ctx, &Usuario{ID: id, Nome: "João"}, cred); err != nil {
		t.Fatal(err)
	}

	outro, _ := novoUUID()
	err := repo.CriarPrimeiroUsuario(ctx, &Usuario{ID: outro, Nome: "Intruso"}, &webauthn.Credential{ID: []byte("cred-2")})
	if !errors.Is(err, errJaExisteUsuario) {
		t.Fatalf("segundo primeiro acesso deveria ser recusado, veio %v", err)
	}

	u, err := repo.BuscarUsuario(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if u.Nome != "João" || len(u.Credenciais) != 1 || string(u.Credenciais[0].PublicKey) != "chave" {
		t.Fatalf("usuário lido errado: %+v", u)
	}
}

func TestRepositorioSessaoVenceERevoga(t *testing.T) {
	repo := repoDeTeste(t)
	ctx := context.Background()

	id, _ := novoUUID()
	if err := repo.CriarPrimeiroUsuario(ctx, &Usuario{ID: id, Nome: "João"}, &webauthn.Credential{ID: []byte("c")}); err != nil {
		t.Fatal(err)
	}

	_, valida, _ := novoToken()
	if err := repo.CriarSessao(ctx, valida, id, time.Now().Add(time.Hour), "teste"); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.BuscarSessao(ctx, valida); err != nil || got != id {
		t.Fatalf("sessão válida: %v %v", got, err)
	}

	if err := repo.ApagarSessao(ctx, valida); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.BuscarSessao(ctx, valida); !errors.Is(err, errNaoEncontrado) {
		t.Fatalf("sessão revogada ainda vale: %v", err)
	}

	_, vencida, _ := novoToken()
	if err := repo.CriarSessao(ctx, vencida, id, time.Now().Add(80*time.Millisecond), "teste"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	if _, err := repo.BuscarSessao(ctx, vencida); !errors.Is(err, errNaoEncontrado) {
		t.Fatalf("sessão vencida ainda vale: %v", err)
	}
}
