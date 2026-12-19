package academia

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Foto própria do aparelho: o navegador já comprime antes de enviar, então 1 MB sobra.
const (
	fotoMaximaBytes = 1 << 20
	// O corpo vem em base64 dentro de JSON (as rotas de escrita só aceitam JSON): 4/3 do
	// tamanho da foto, mais folga para os outros campos.
	corpoFotoMaximo = 2 << 20
	// Espera antes de indexar memórias novas, para a transação que as gravou já ter fechado.
	atrasoIndexacao = 2 * time.Second
)

var tiposDeFoto = map[string]bool{"image/webp": true, "image/jpeg": true, "image/png": true}

// EditarExercicio troca os dados de um exercício do catálogo. Nome repetido em outro exercício
// é conflito; a foto não muda por aqui (tem rota própria).
func (s *Servico) EditarExercicio(ctx context.Context, uid pgtype.UUID, id int64, p ExercicioPedido) (Exercicio, error) {
	v, msg := validarExercicio(p)
	if msg != "" {
		return Exercicio{}, invalido(msg)
	}
	existentes, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return Exercicio{}, err
	}
	temFoto, achou := false, false
	for _, e := range existentes {
		if e.ID == id {
			achou, temFoto = true, e.HasPhoto
			continue
		}
		if normalizarNome(e.Name) == normalizarNome(v.nome) {
			return Exercicio{}, conflito(fmt.Sprintf("já existe um exercício com esse nome: %q", e.Name))
		}
	}
	if !achou {
		return Exercicio{}, naoEncontrado("exercício não encontrado")
	}
	n, err := s.q.AtualizarExercicio(ctx, db.AtualizarExercicioParams{
		Name: v.nome, MuscleGroup: v.grupo, SecondaryMuscles: v.secundarios, Equipment: v.equipamento,
		LoadUnit: v.unidadeCarga, RepsUnit: v.unidadeReps, LoadStepKg: v.incremento, PerSide: v.porLado,
		VideoUrl: v.videoURL, SetupNotes: v.notasSetup, Instructions: v.instrucoes, ID: id, UserID: uid,
	})
	if violouUnico(err) {
		return Exercicio{}, conflito("já existe um exercício com esse nome")
	}
	if err != nil {
		return Exercicio{}, err
	}
	if n == 0 {
		return Exercicio{}, naoEncontrado("exercício não encontrado")
	}
	s.sincronizarMemoriaSetup(ctx, uid, id, v.nome, v.notasSetup)
	return Exercicio{
		ID: id, Nome: v.nome, Grupo: texto(v.grupo), MusculosSecundarios: v.secundarios,
		Equipamento: texto(v.equipamento), UnidadeCarga: v.unidadeCarga, UnidadeReps: v.unidadeReps,
		IncrementoKg: decimal(v.incremento), PorLado: v.porLado, VideoURL: texto(v.videoURL),
		NotasSetup: texto(v.notasSetup), Instrucoes: texto(v.instrucoes), TemFoto: temFoto,
	}, nil
}

func (s *Servico) editarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoExercicio
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	ex, err := s.EditarExercicio(r.Context(), uid, id, p)
	if err != nil {
		responderErro(w, err, "editar exercício")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"exercicio": ex})
}

// Foto própria do aparelho. Fica em disco (MEDIA_DIR), fora do Git e do banco; o banco guarda
// só o tipo. O caminho é montado com ids numéricos, nunca com texto vindo do pedido.

func (s *Servico) caminhoDaFoto(uid pgtype.UUID, id int64) string {
	return filepath.Join(s.mediaDir, fmt.Sprintf("%x", uid.Bytes), fmt.Sprintf("%d.img", id))
}

type pedidoFoto struct {
	DadosBase64 string `json:"dados_base64"`
	TipoMIME    string `json:"mime_type"`
}

// SalvarFotoExercicio grava a foto do aparelho. O tipo é conferido pelos bytes do arquivo,
// não pelo que o navegador declarou.
func (s *Servico) SalvarFotoExercicio(ctx context.Context, uid pgtype.UUID, id int64, dados []byte) error {
	if len(dados) == 0 {
		return invalido("foto vazia")
	}
	if len(dados) > fotoMaximaBytes {
		return invalido("foto acima de 1 MB; reduza a imagem e tente de novo")
	}
	tipo := http.DetectContentType(dados)
	if !tiposDeFoto[tipo] {
		return invalido("formato de foto não aceito; use JPEG, PNG ou WebP")
	}
	existe, err := s.q.ExercicioExiste(ctx, db.ExercicioExisteParams{ID: id, UserID: uid})
	if err != nil {
		return err
	}
	if !existe {
		return naoEncontrado("exercício não encontrado")
	}
	caminho := s.caminhoDaFoto(uid, id)
	if err := os.MkdirAll(filepath.Dir(caminho), 0o750); err != nil {
		return err
	}
	// Grava num temporário e renomeia: uma falha no meio nunca deixa foto pela metade.
	tmp := caminho + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o640); err != nil {
		return err
	}
	if err := os.Rename(tmp, caminho); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_, err = s.q.DefinirFotoDoExercicio(ctx, db.DefinirFotoDoExercicioParams{
		PhotoMime: pgtype.Text{String: tipo, Valid: true}, ID: id, UserID: uid,
	})
	return err
}

// ApagarFotoExercicio remove a foto do aparelho; sem foto, não faz nada.
func (s *Servico) ApagarFotoExercicio(ctx context.Context, uid pgtype.UUID, id int64) error {
	n, err := s.q.DefinirFotoDoExercicio(ctx, db.DefinirFotoDoExercicioParams{ID: id, UserID: uid})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("exercício não encontrado")
	}
	if err := os.Remove(s.caminhoDaFoto(uid, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *Servico) salvarFotoExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoFoto
	if !jsonhttp.LerAte(w, r, &p, corpoFotoMaximo) {
		return
	}
	dados, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.DadosBase64))
	if err != nil {
		jsonhttp.Erro(w, http.StatusBadRequest, "foto em base64 inválida")
		return
	}
	if err := s.SalvarFotoExercicio(r.Context(), uid, id, dados); err != nil {
		responderErro(w, err, "salvar foto do exercício")
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, map[string]any{"tem_foto": true})
}

func (s *Servico) lerFotoExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	tipo, err := s.q.FotoDoExercicio(r.Context(), db.FotoDoExercicioParams{ID: id, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !tipo.Valid) {
		jsonhttp.Erro(w, http.StatusNotFound, "foto não encontrada")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "ler foto do exercício", err)
		return
	}
	dados, err := os.ReadFile(s.caminhoDaFoto(uid, id))
	if errors.Is(err, os.ErrNotExist) {
		jsonhttp.Erro(w, http.StatusNotFound, "foto não encontrada")
		return
	}
	if err != nil {
		jsonhttp.ErroInterno(w, "ler foto do exercício", err)
		return
	}
	w.Header().Set("Content-Type", tipo.String)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Foto pessoal: o navegador pode guardar, proxies não.
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(dados)
}

func (s *Servico) apagarFotoExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	if err := s.ApagarFotoExercicio(r.Context(), uid, id); err != nil {
		responderErro(w, err, "apagar foto do exercício")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Memória de treino: as notas do treino, de cada exercício e da regulagem do aparelho viram
// linhas de training_memories, a base do RAG. A nota original continua onde estava.

// gravarMemoriaSessaoTx espelha as notas de um treino concluído (geral e por exercício) na
// mesma transação do registro: as memórias nunca ficam à frente nem atrás do que foi gravado.
func (s *Servico) gravarMemoriaSessaoTx(ctx context.Context, q *db.Queries, uid pgtype.UUID, sessao int64, notas pgtype.Text, quando time.Time) error {
	quandoTS := pgtype.Timestamptz{Time: quando, Valid: true}
	sessaoID := pgtype.Int8{Int64: sessao, Valid: true}
	dia := quando.In(s.emissor.Fuso()).Format("02/01/2006")
	manter := []string{}

	if t := strings.TrimSpace(notas.String); notas.Valid && t != "" {
		chave := fmt.Sprintf("sessao:%d", sessao)
		if err := q.SalvarMemoriaTreino(ctx, db.SalvarMemoriaTreinoParams{
			UserID: uid, SourceKey: chave, Kind: "sessao", Title: "Notas do treino de " + dia,
			Content: t, SessionID: sessaoID, OccurredAt: quandoTS,
		}); err != nil {
			return err
		}
		manter = append(manter, chave)
	}
	itens, err := q.NotasDosItensDaSessao(ctx, db.NotasDosItensDaSessaoParams{UserID: uid, SessionID: sessao})
	if err != nil {
		return err
	}
	for _, it := range itens {
		chave := fmt.Sprintf("item_sessao:%d", it.ID)
		if err := q.SalvarMemoriaTreino(ctx, db.SalvarMemoriaTreinoParams{
			UserID: uid, SourceKey: chave, Kind: "exercicio", Title: it.Exercicio + " em " + dia,
			Content: strings.TrimSpace(it.Notes.String), ExerciseID: pgtype.Int8{Int64: it.ExerciseID, Valid: true},
			SessionID: sessaoID, OccurredAt: quandoTS,
		}); err != nil {
			return err
		}
		manter = append(manter, chave)
	}
	// Nota apagada ou exercício removido na edição: a memória correspondente sai também.
	if err := q.ApagarMemoriasDaSessaoExceto(ctx, db.ApagarMemoriasDaSessaoExcetoParams{
		UserID: uid, SessionID: sessaoID, Manter: manter,
	}); err != nil {
		return err
	}
	if len(manter) > 0 {
		s.agendarIndexacao(uid)
	}
	return nil
}

// sincronizarMemoriaSetup espelha a regulagem do aparelho ("banco no furo 4"). Falha aqui não
// desfaz a edição do catálogo: a memória é derivada e o boot repõe o que faltar.
func (s *Servico) sincronizarMemoriaSetup(ctx context.Context, uid pgtype.UUID, exercicioID int64, nome string, notasSetup pgtype.Text) {
	chave := fmt.Sprintf("regulagem:%d", exercicioID)
	t := strings.TrimSpace(notasSetup.String)
	var err error
	if !notasSetup.Valid || t == "" {
		err = s.q.ApagarMemoriaTreino(ctx, db.ApagarMemoriaTreinoParams{UserID: uid, SourceKey: chave})
	} else {
		err = s.q.SalvarMemoriaTreino(ctx, db.SalvarMemoriaTreinoParams{
			UserID: uid, SourceKey: chave, Kind: "regulagem", Title: "Regulagem: " + nome, Content: t,
			ExerciseID: pgtype.Int8{Int64: exercicioID, Valid: true},
			OccurredAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		})
		if err == nil {
			s.agendarIndexacao(uid)
		}
	}
	if err != nil {
		slog.Warn("sincronizar memória de regulagem", "erro", err)
	}
}

// agendarIndexacao calcula os vetores pendentes em segundo plano, sem segurar a requisição.
func (s *Servico) agendarIndexacao(uid pgtype.UUID) {
	if s.indexador == nil {
		return
	}
	fn := s.indexador
	time.AfterFunc(atrasoIndexacao, func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		fn(ctx, uid)
	})
}

// SincronizarMemoriasPendentes repõe, no boot, as memórias de notas gravadas antes do índice
// existir (histórico importado, treinos antigos, regulagens).
func (s *Servico) SincronizarMemoriasPendentes(ctx context.Context) error {
	sessoes, err := s.q.SessoesComNotasSemMemoria(ctx)
	if err != nil {
		return err
	}
	for _, se := range sessoes {
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			return s.gravarMemoriaSessaoTx(ctx, s.q.WithTx(tx), se.UserID, se.ID, se.Notes, se.StartedAt.Time)
		})
		if err != nil {
			return err
		}
	}
	regulagens, err := s.q.ExerciciosComRegulagemSemMemoria(ctx)
	if err != nil {
		return err
	}
	for _, e := range regulagens {
		s.sincronizarMemoriaSetup(ctx, e.UserID, e.ID, e.Name, e.SetupNotes)
	}
	return nil
}
