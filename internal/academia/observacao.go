package academia

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Observação de um exercício do treino aberto, com as palavras de quem treina (dor, execução,
// regulagem). Fica em session_exercises.notes; ao concluir o treino vira memória e volta como
// lembrete na próxima vez do exercício.

const observacaoMaxima = 500

// AnotarNoTreinoAberto grava a observação do exercício; texto vazio apaga.
func (s *Servico) AnotarNoTreinoAberto(ctx context.Context, uid pgtype.UUID, sessao, item int64, observacao string) error {
	o, msg := textoOpcional(&observacao, observacaoMaxima, "observação")
	if msg != "" {
		return invalido(msg)
	}
	n, err := s.q.DefinirObservacaoDoExercicio(ctx, db.DefinirObservacaoDoExercicioParams{Observacao: o, ID: item, UserID: uid, SessionID: sessao})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("exercício não encontrado neste treino")
	}
	return nil
}

type pedidoObservacao struct {
	Observacao string `json:"observacao"`
}

func (s *Servico) anotarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, sessao, ok := s.sessaoAberta(w, r)
	if !ok {
		return
	}
	item, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoObservacao
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.AnotarNoTreinoAberto(r.Context(), uid, sessao, item, p.Observacao); err != nil {
		responderErro(w, err, "anotar observação do exercício")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}
