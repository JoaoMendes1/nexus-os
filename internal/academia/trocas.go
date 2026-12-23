package academia

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
)

// Trocas aprovadas: para os exercícios que dependem de aparelho, banco ou polia, quais
// substitutos servem e por quê. A lista é escrita à mão em trocas.json, não calculada: mesmo
// grupo muscular não basta para um exercício fazer o papel do outro. Quem não está nela abre o
// catálogo inteiro, como sempre.

//go:embed trocas.json
var trocasJSON []byte

type trocaAprovada struct {
	Nome   string `json:"nome"`
	Motivo string `json:"motivo"`
}

type listaDeTrocas struct {
	exercicios map[string]pedidoExercicio // cadastro de cada substituto, para quando ele ainda não existe
	por        map[string][]trocaAprovada // nome normalizado do que sai
}

// O arquivo vai dentro do binário e o teste o confere, então um erro aqui é de programação.
var trocasAprovadas = func() listaDeTrocas {
	l, err := lerTrocas(trocasJSON)
	if err != nil {
		panic(err)
	}
	return l
}()

func lerTrocas(conteudo []byte) (listaDeTrocas, error) {
	var arq struct {
		Exercicios []pedidoExercicio `json:"exercicios"`
		Trocas     []struct {
			De  string          `json:"de"`
			Por []trocaAprovada `json:"por"`
		} `json:"trocas"`
	}
	l := listaDeTrocas{exercicios: map[string]pedidoExercicio{}, por: map[string][]trocaAprovada{}}
	if err := json.Unmarshal(conteudo, &arq); err != nil {
		return l, fmt.Errorf("trocas.json inválido: %w", err)
	}
	for _, e := range arq.Exercicios {
		if _, msg := validarExercicio(e); msg != "" {
			return l, fmt.Errorf("trocas.json: %q: %s", e.Nome, msg)
		}
		if e.Grupo == nil {
			return l, fmt.Errorf("trocas.json: %q sem grupo", e.Nome)
		}
		l.exercicios[normalizarNome(e.Nome)] = e
	}
	for _, t := range arq.Trocas {
		for _, p := range t.Por {
			if _, ok := l.exercicios[normalizarNome(p.Nome)]; !ok {
				return l, fmt.Errorf("trocas.json: %q não está em exercicios", p.Nome)
			}
		}
		l.por[normalizarNome(t.De)] = t.Por
	}
	return l, nil
}

// Troca é uma opção no lugar de um exercício do treino aberto.
type Troca struct {
	// ExercicioID é nil quando o substituto ainda não está no catálogo: escolher cadastra.
	ExercicioID *int64 `json:"exercicio_id"`
	Nome        string `json:"nome"`
	Motivo      string `json:"motivo"`
}

// noCatalogo acha um exercício pelo nome de hoje ou por um que foi juntado a ele.
func noCatalogo(catalogo []db.ListarExerciciosRow, nome string) *db.ListarExerciciosRow {
	for i := range catalogo {
		if MesmoNome(catalogo[i].Name, nome) {
			return &catalogo[i]
		}
	}
	for i := range catalogo {
		if slices.ContainsFunc(catalogo[i].MergedNames, func(n string) bool { return MesmoNome(n, nome) }) {
			return &catalogo[i]
		}
	}
	return nil
}

// trocasDe monta as opções para um item do treino. Quem já foi trocado parte do exercício
// original, que volta a ser a primeira opção. Fica fora o que já está no treino e o que evitar
// recusa (dor em andamento).
func trocasDe(it ExercicioDaSessao, catalogo []db.ListarExerciciosRow, noTreino map[int64]bool, evitar func(nome, grupo string) bool) []Troca {
	origem := Referencia{ID: it.Exercicio.ID, Nome: it.Exercicio.Nome}
	opcoes := []Troca{}
	if it.Substituiu != nil {
		origem = *it.Substituiu
		if !noTreino[origem.ID] {
			opcoes = append(opcoes, Troca{ExercicioID: &origem.ID, Nome: origem.Nome, Motivo: "Era o do treino: desfaz a troca."})
		}
	}
	aprovadas := trocasAprovadas.por[normalizarNome(origem.Nome)]
	if aprovadas == nil {
		// Cadastro que recebeu outro na junção: a lista pode estar no nome antigo.
		for _, l := range catalogo {
			if l.ID != origem.ID {
				continue
			}
			for _, n := range l.MergedNames {
				if aprovadas == nil {
					aprovadas = trocasAprovadas.por[normalizarNome(n)]
				}
			}
		}
	}
	for _, a := range aprovadas {
		cadastro := trocasAprovadas.exercicios[normalizarNome(a.Nome)]
		t := Troca{Nome: a.Nome, Motivo: a.Motivo}
		if l := noCatalogo(catalogo, a.Nome); l != nil {
			if noTreino[l.ID] || l.ID == origem.ID {
				continue
			}
			t.ExercicioID, t.Nome = &l.ID, l.Name
		}
		if !evitar(a.Nome, *cadastro.Grupo) {
			opcoes = append(opcoes, t)
		}
	}
	return opcoes
}

// porTrocas põe as opções nos itens que ainda podem ser trocados: os sem série.
func (s *Servico) porTrocas(ctx context.Context, uid pgtype.UUID, itens []ExercicioDaSessao) error {
	catalogo, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return err
	}
	f := fatos{hoje: diaLocal(time.Now(), s.emissor.Fuso())}
	pausas, err := s.q.PausasEmVigor(ctx, db.PausasEmVigorParams{UserID: uid, Hoje: dataDoBanco(f.hoje)})
	if err != nil {
		return err
	}
	aplicarPausas(&f, pausas)
	noTreino := map[int64]bool{}
	for _, it := range itens {
		noTreino[it.Exercicio.ID] = true
	}
	for i := range itens {
		if len(itens[i].Series) == 0 {
			itens[i].Trocas = trocasDe(itens[i], catalogo, noTreino, func(nome, grupo string) bool { return foraPorDor(f, nome, grupo) })
		}
	}
	return nil
}

// ExercicioAprovado devolve o id de um substituto da lista, cadastrando-o se ainda não existir.
// O segundo retorno é false quando o nome não está na lista.
func (s *Servico) ExercicioAprovado(ctx context.Context, uid pgtype.UUID, nome string) (Referencia, bool, error) {
	cadastro, ok := trocasAprovadas.exercicios[normalizarNome(nome)]
	if !ok {
		return Referencia{}, false, nil
	}
	catalogo, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return Referencia{}, true, err
	}
	if l := noCatalogo(catalogo, nome); l != nil {
		return Referencia{ID: l.ID, Nome: l.Name}, true, nil
	}
	ex, err := s.CriarExercicio(ctx, uid, cadastro)
	return Referencia{ID: ex.ID, Nome: ex.Nome}, true, err
}
