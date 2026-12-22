package academia

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Pular um exercício do treino aberto, com o motivo (a academia vai fechar, dor, aparelho
// ocupado). O item continua no treino, sem inventar série: o histórico mostra que ele foi
// pulado e por quê. Com séries já feitas também vale (parou no meio), e elas ficam. Registrar
// uma série depois desfaz o pulo, porque o exercício acabou sendo feito.

const motivoDePularMaximo = 200

// PularNoTreinoAberto marca o exercício como pulado; repetir troca o motivo.
func (s *Servico) PularNoTreinoAberto(ctx context.Context, uid pgtype.UUID, sessao, item int64, motivo string) error {
	m, msg := textoOpcional(&motivo, motivoDePularMaximo, "motivo")
	if msg != "" {
		return invalido(msg)
	}
	if !m.Valid {
		return invalido("diga o motivo para pular o exercício")
	}
	return s.definirMotivoDePular(ctx, uid, sessao, item, m)
}

// DesfazerPulo volta o exercício para a lista do que falta fazer.
func (s *Servico) DesfazerPulo(ctx context.Context, uid pgtype.UUID, sessao, item int64) error {
	return s.definirMotivoDePular(ctx, uid, sessao, item, pgtype.Text{})
}

func (s *Servico) definirMotivoDePular(ctx context.Context, uid pgtype.UUID, sessao, item int64, motivo pgtype.Text) error {
	n, err := s.q.DefinirMotivoDePular(ctx, db.DefinirMotivoDePularParams{Motivo: motivo, ID: item, UserID: uid, SessionID: sessao})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("exercício não encontrado neste treino")
	}
	return nil
}

type pedidoPular struct {
	Motivo string `json:"motivo"`
}

func (s *Servico) pularExercicio(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	item, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoPular
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.PularNoTreinoAberto(r.Context(), uid, sessao, item, p.Motivo); err != nil {
		responderErro(w, err, "pular exercício")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}

func (s *Servico) desfazerPulo(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	item, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	if err := s.DesfazerPulo(r.Context(), uid, sessao, item); err != nil {
		responderErro(w, err, "desfazer pulo do exercício")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}
