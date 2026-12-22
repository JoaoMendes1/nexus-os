// Comando server sobe a API HTTP do app.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/auth"
	"github.com/JoaoMendes1/nexus-os/internal/avisos"
	"github.com/JoaoMendes1/nexus-os/internal/config"
	"github.com/JoaoMendes1/nexus-os/internal/corpo"
	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/httpapi"
	"github.com/JoaoMendes1/nexus-os/internal/ia"
	"github.com/JoaoMendes1/nexus-os/internal/servidormcp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

func main() {
	if err := executar(); err != nil {
		slog.Error("server: encerrado com erro", "erro", err)
		os.Exit(1)
	}
}

func executar() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	// O contexto é cancelado no SIGTERM (docker stop) ou no Ctrl+C, para desligar com calma.
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	// pgxpool.New não conecta na hora: banco fora no boot não derruba o app, só o /health
	// passa a responder 503 até ele voltar.
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.BootstrapToken == "" {
		slog.Info("server: BOOTSTRAP_TOKEN vazio; o primeiro acesso está desligado")
	}
	servicoAuth, err := auth.NovoServico(auth.Config{
		RPID:                 cfg.WebAuthnRPID,
		Origens:              cfg.WebAuthnOrigens,
		CodigoPrimeiroAcesso: cfg.BootstrapToken,
	}, auth.NovoRepositorio(pool))
	if err != nil {
		return err
	}

	motorXP, err := xp.NovoMotor()
	if err != nil {
		return err
	}
	// O mesmo serviço atende o app e o MCP: as regras do treino são uma só.
	servicoAcademia := academia.NovoServico(pool, auth.UsuarioDoContexto, motorXP)
	servicoAcademia.DefinirMediaDir(cfg.MediaDir)
	if cfg.DadosIniciais != "" {
		importarDadosIniciais(ctx, pool, servicoAcademia, servicoAuth, cfg.DadosIniciais)
	}
	// Treinos que ainda não renderam XP (o histórico importado antes de render) rendem agora.
	// Falhar aqui não derruba o app: a próxima subida tenta de novo.
	if err := servicoAcademia.ContabilizarTodosPendentes(ctx); err != nil {
		slog.Error("server: XP dos treinos pendentes", "erro", err)
	}

	oauth := servidormcp.NovoOAuth(pool, auth.UsuarioDoContexto, cfg.URLPublica)
	servicoXP := xp.NovoServico(pool, motorXP, auth.UsuarioDoContexto)
	servicoCorpo := corpo.NovoServico(pool, auth.UsuarioDoContexto, motorXP.Fuso())
	servicoIA := ia.NovoServico(pool, servicoAcademia, servicoXP, auth.UsuarioDoContexto, ia.Config{
		GroqAPIKey:       cfg.GroqAPIKey,
		OpenRouterAPIKey: cfg.OpenRouterAPIKey,
		GeminiAPIKey:     cfg.GeminiAPIKey,
	})
	servicoAcademia.DefinirIndexadorMemoria(servicoIA.IndexarPendentes)
	if err := servicoAcademia.SincronizarMemoriasPendentes(ctx); err != nil {
		slog.Error("server: sincronizar memórias pendentes", "erro", err)
	}
	go func() {
		bg, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		servicoIA.IndexarTodosPendentes(bg)
	}()

	deps := httpapi.Deps{
		Banco:       pool,
		Auth:        servicoAuth,
		Academia:    servicoAcademia,
		XP:          servicoXP,
		IA:          servicoIA,
		Corpo:       servicoCorpo,
		TokensMCP:   servidormcp.NovosTokens(pool, auth.UsuarioDoContexto),
		MCP:         servidormcp.Novo(pool, servicoAcademia, servicoXP, servicoCorpo, oauth, servicoIA),
		OAuth:       oauth,
		DirEstatico: cfg.StaticDir,
	}
	// Sem os avisos o app continua útil: falhar aqui só os desliga até a próxima subida.
	servicoAvisos, err := avisos.Novo(ctx, pool, auth.UsuarioDoContexto, servicoAcademia, motorXP.Fuso(), cfg.URLPublica)
	if err != nil {
		slog.Error("server: avisos no celular desligados", "erro", err)
	} else {
		deps.Avisos = servicoAvisos
		go servicoAvisos.Rodar(ctx)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouter(deps),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	erroServidor := make(chan error, 1)
	go func() {
		slog.Info("server: ouvindo", "porta", cfg.Port)
		erroServidor <- srv.ListenAndServe()
	}()

	select {
	case err := <-erroServidor:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		slog.Info("server: desligando")
		desligar, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		return srv.Shutdown(desligar)
	}
}

// importarDadosIniciais põe o arquivo de DADOS_INICIAIS nas contas ainda vazias: agora, para
// quem já existe, e no primeiro acesso, para a conta que nascer. Ambiente local apenas. Falhar
// aqui não derruba o app: o arquivo ainda pode ser importado à mão em Ajustes.
func importarDadosIniciais(ctx context.Context, pool *pgxpool.Pool, ac *academia.Servico, sa *auth.Servico, caminho string) {
	importar := func(ctx context.Context, uid pgtype.UUID) {
		resumo, err := ac.ImportarSeVazio(ctx, uid, caminho)
		switch {
		case err != nil:
			slog.Error("server: dados iniciais não importados", "arquivo", caminho, "erro", err)
		case resumo != nil:
			slog.Info("server: dados iniciais importados", "arquivo", caminho,
				"exercicios", resumo.Exercicios, "treinos", resumo.Sessoes, "series", resumo.Series)
		}
	}
	sa.AoCriarPrimeiroUsuario(importar)
	ids, err := db.New(pool).ListarIDsDeUsuarios(ctx)
	if err != nil {
		slog.Error("server: listar contas para os dados iniciais", "erro", err)
		return
	}
	for _, id := range ids {
		importar(ctx, id)
	}
}
