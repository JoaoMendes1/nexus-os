// Package avisos manda a mensagem do dia para o celular (Web Push), mesmo com o app fechado.
//
// Cada aparelho que liga os avisos cadastra aqui um endereço do serviço de push do navegador
// dele (Google, Mozilla, Apple, Microsoft). O servidor cifra a mensagem para aquele aparelho
// e entrega a esse serviço, que acorda o app. O que dizer não é assunto daqui: vem do
// treinador (academia.AvisoDeHoje).
package avisos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

const (
	horaPadrao       = 18 * 60 // minutos desde a meia-noite; igual ao DEFAULT de push_settings
	janelaMinutos    = 180     // servidor fora no horário: ainda avisa até 3 h depois
	intervalo        = time.Minute
	validadeSegundos = 3 * 60 * 60 // celular desligado: depois disto o aviso perdeu o sentido
	maximoAparelhos  = 10
)

// Mensageiro diz o que avisar hoje. ok falso: nada a dizer (já treinou, é folga...).
type Mensageiro interface {
	AvisoDeHoje(ctx context.Context, uid pgtype.UUID, agora time.Time) (titulo, texto string, ok bool, err error)
}

type Servico struct {
	pool       *pgxpool.Pool
	q          *db.Queries
	usuario    func(context.Context) (pgtype.UUID, bool)
	mensageiro Mensageiro
	fuso       *time.Location
	chaves     db.ChavesPushRow
	contato    string // endereço do app, que o serviço de push pede para falar com o responsável
	cliente    webpush.HTTPClient
}

// Novo lê as chaves do servidor no banco, e as cria na primeira vez.
func Novo(ctx context.Context, pool *pgxpool.Pool, usuario func(context.Context) (pgtype.UUID, bool), m Mensageiro, fuso *time.Location, contato string) (*Servico, error) {
	q := db.New(pool)
	chaves, err := q.ChavesPush(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		privada, publica, e := webpush.GenerateVAPIDKeys()
		if e != nil {
			return nil, e
		}
		if e := q.GuardarChavesPush(ctx, db.GuardarChavesPushParams{PublicKey: publica, PrivateKey: privada}); e != nil {
			return nil, e
		}
		chaves, err = q.ChavesPush(ctx) // relê: outra subida pode ter gravado antes
	}
	if err != nil {
		return nil, err
	}
	return &Servico{
		pool: pool, q: q, usuario: usuario, mensageiro: m, fuso: fuso, chaves: chaves, contato: contato,
		cliente: &http.Client{
			Timeout: 10 * time.Second,
			// O endereço foi conferido no cadastro; um redirecionamento fugiria da conferência.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Rodar confere a cada minuto quem tem aviso a receber, até o contexto acabar.
func (s *Servico) Rodar(ctx context.Context) {
	relogio := time.NewTicker(intervalo)
	defer relogio.Stop()
	for {
		if err := s.enviarPendentes(ctx, time.Now()); err != nil && ctx.Err() == nil {
			slog.Error("avisos: conferir pendentes", "erro", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-relogio.C:
		}
	}
}

func (s *Servico) enviarPendentes(ctx context.Context, agora time.Time) error {
	local := agora.In(s.fuso)
	hoje := pgtype.Date{Time: time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	ids, err := s.q.UsuariosParaAvisar(ctx, db.UsuariosParaAvisarParams{
		Hoje: hoje, Minuto: int32(local.Hour()*60 + local.Minute()), Janela: janelaMinutos,
	})
	if err != nil {
		return err
	}
	var erros []error
	for _, uid := range ids {
		titulo, texto, ok, err := s.mensageiro.AvisoDeHoje(ctx, uid, agora)
		if err != nil {
			erros = append(erros, err)
			continue
		}
		if !ok {
			continue // pode passar a ter dentro da janela (ex.: desmarcou a folga)
		}
		n, err := s.enviar(ctx, uid, titulo, texto)
		if err != nil {
			erros = append(erros, err)
		}
		// Só conta como avisado se chegou a algum aparelho; senão tenta de novo no próximo minuto.
		if n > 0 {
			if err := s.q.MarcarAvisado(ctx, db.MarcarAvisadoParams{UserID: uid, LastSent: hoje}); err != nil {
				erros = append(erros, err)
			}
		}
	}
	return errors.Join(erros...)
}

type mensagem struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
}

// enviar manda para todos os aparelhos do usuário e devolve quantos aceitaram. Aparelho que
// desligou os avisos (404 ou 410) sai do cadastro.
func (s *Servico) enviar(ctx context.Context, uid pgtype.UUID, titulo, texto string) (int, error) {
	aparelhos, err := s.q.AparelhosDoUsuario(ctx, uid)
	if err != nil {
		return 0, err
	}
	corpo, err := json.Marshal(mensagem{titulo, texto})
	if err != nil {
		return 0, err
	}
	aceitos := 0
	var erros []error
	for _, a := range aparelhos {
		r, err := webpush.SendNotificationWithContext(ctx, corpo, &webpush.Subscription{
			Endpoint: a.Endpoint, Keys: webpush.Keys{P256dh: a.P256dh, Auth: a.Auth},
		}, &webpush.Options{
			HTTPClient: s.cliente, Subscriber: s.contato, TTL: validadeSegundos,
			// Avisos do mesmo tópico se substituem: celular offline não acumula mensagens.
			Topic: "treino", VAPIDPublicKey: s.chaves.PublicKey, VAPIDPrivateKey: s.chaves.PrivateKey,
		})
		if err != nil {
			erros = append(erros, fmt.Errorf("serviço de push: %w", semEndereco(err)))
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 4096))
		_ = r.Body.Close()
		switch {
		case r.StatusCode == http.StatusNotFound || r.StatusCode == http.StatusGone:
			if _, err := s.q.ApagarAparelho(ctx, db.ApagarAparelhoParams{UserID: uid, Endpoint: a.Endpoint}); err != nil {
				erros = append(erros, err)
			}
		case r.StatusCode >= 300:
			erros = append(erros, fmt.Errorf("serviço de push respondeu %d", r.StatusCode))
		default:
			aceitos++
		}
	}
	return aceitos, errors.Join(erros...)
}

// semEndereco tira a URL do erro: o endereço do aparelho funciona como senha, não vai ao log.
func semEndereco(err error) error {
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err
	}
	return err
}

// servicosDePush são os donos dos navegadores. O servidor faz POST no endereço cadastrado:
// sem esta lista, um endereço inventado o faria chamar qualquer máquina, inclusive da rede
// interna (SSRF).
var servicosDePush = []string{".googleapis.com", ".google.com", ".mozilla.com", ".push.apple.com", ".notify.windows.com"}

func enderecoValido(endereco string) bool {
	u, err := url.Parse(endereco)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || len(endereco) > 1000 {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, sufixo := range servicosDePush {
		if strings.HasSuffix(host, sufixo) {
			return true
		}
	}
	return false
}

// HTTP

// Rotas dos avisos, montadas em /api/avisos atrás do login.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.ver)
	r.Put("/", s.mudarHora)
	r.Post("/aparelhos", s.cadastrar)
	r.Post("/aparelhos/remover", s.remover)
	r.Post("/teste", s.testar)
	return r
}

type resposta struct {
	ChavePublica string `json:"chave_publica"`
	Hora         string `json:"hora"` // HH:MM, no fuso do app
	Aparelhos    int    `json:"aparelhos"`
}

func (s *Servico) quem(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	uid, ok := s.usuario(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "você não está logado")
	}
	return uid, ok
}

func (s *Servico) responder(w http.ResponseWriter, r *http.Request, uid pgtype.UUID) {
	hora, err := s.q.HoraDoAviso(r.Context(), uid)
	if errors.Is(err, pgx.ErrNoRows) {
		hora, err = horaPadrao, nil
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "hora do aviso", err)
		return
	}
	aparelhos, err := s.q.AparelhosDoUsuario(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "aparelhos", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, resposta{
		ChavePublica: s.chaves.PublicKey, Hora: fmt.Sprintf("%02d:%02d", hora/60, hora%60), Aparelhos: len(aparelhos),
	})
}

func (s *Servico) ver(w http.ResponseWriter, r *http.Request) {
	if uid, ok := s.quem(w, r); ok {
		s.responder(w, r, uid)
	}
}

func (s *Servico) mudarHora(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p struct {
		Hora string `json:"hora"`
	}
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	t, err := time.Parse("15:04", p.Hora)
	if err != nil {
		jsonhttp.Erro(w, http.StatusBadRequest, "hora inválida; use HH:MM")
		return
	}
	if err := s.q.SalvarHoraDoAviso(r.Context(), db.SalvarHoraDoAvisoParams{UserID: uid, SendAt: int16(t.Hour()*60 + t.Minute())}); err != nil {
		jsonhttp.ErroInterno(w, "salvar hora do aviso", err)
		return
	}
	s.responder(w, r, uid)
}

type pedidoAparelho struct {
	Endereco string `json:"endereco"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

func (s *Servico) cadastrar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoAparelho
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if !enderecoValido(p.Endereco) || p.P256dh == "" || p.Auth == "" || len(p.P256dh) > 200 || len(p.Auth) > 100 {
		jsonhttp.Erro(w, http.StatusBadRequest, "este navegador mandou um cadastro de avisos que o app não reconhece")
		return
	}
	aparelhos, err := s.q.AparelhosDoUsuario(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "aparelhos", err)
		return
	}
	if len(aparelhos) >= maximoAparelhos {
		jsonhttp.Erro(w, http.StatusConflict, "aparelhos demais com avisos ligados; desligue em algum")
		return
	}
	if err := s.q.SalvarAparelho(r.Context(), db.SalvarAparelhoParams{UserID: uid, Endpoint: p.Endereco, P256dh: p.P256dh, Auth: p.Auth}); err != nil {
		jsonhttp.ErroInterno(w, "salvar aparelho", err)
		return
	}
	s.responder(w, r, uid)
}

func (s *Servico) remover(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p pedidoAparelho
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	// Aparelho que já não estava cadastrado também é "desligado": não há erro a mostrar.
	if _, err := s.q.ApagarAparelho(r.Context(), db.ApagarAparelhoParams{UserID: uid, Endpoint: p.Endereco}); err != nil {
		jsonhttp.ErroInterno(w, "remover aparelho", err)
		return
	}
	s.responder(w, r, uid)
}

// testar manda na hora a mensagem de hoje (ou uma de exemplo), sem gastar o aviso do dia.
func (s *Servico) testar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	titulo, texto, tem, err := s.mensageiro.AvisoDeHoje(r.Context(), uid, time.Now())
	if err != nil {
		jsonhttp.ErroInterno(w, "montar aviso de teste", err)
		return
	}
	if !tem {
		titulo, texto = "Os avisos estão funcionando", "Hoje não há treino para lembrar."
	}
	n, err := s.enviar(r.Context(), uid, titulo, texto)
	if n == 0 {
		if err != nil {
			slog.Error("avisos: teste", "erro", err)
		}
		jsonhttp.Erro(w, http.StatusServiceUnavailable, "o aviso não chegou a nenhum aparelho; desligue e ligue os avisos de novo")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
