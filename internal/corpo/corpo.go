// Package corpo guarda as medidas do corpo do usuário (peso, altura e contornos) por dia. A
// tela Corpo desenha um boneco 3D com elas; o Claude lê e registra pelo servidor MCP. As duas
// portas passam pelas mesmas regras daqui.
package corpo

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

const formatoData = "2006-01-02"

// Tipo é uma medida aceita. Os limites pegam erro de digitação (38 virando 380), não julgam
// corpo. Os mesmos tipos estão no CHECK da tabela e em client/src/corpo/medidas.ts.
type Tipo struct {
	Chave    string
	Nome     string
	Unidade  string
	Min, Max float64
}

// Tipos aceitos, na ordem da tela.
var Tipos = []Tipo{
	{"peso", "peso", "kg", 25, 300},
	{"altura", "altura", "cm", 100, 230},
	{"pescoco", "pescoço", "cm", 20, 70},
	{"ombros", "ombros", "cm", 70, 190},
	{"peito", "peito", "cm", 55, 190},
	{"cintura", "cintura", "cm", 45, 200},
	{"abdomen", "abdômen", "cm", 45, 210},
	{"quadril", "quadril", "cm", 55, 210},
	{"braco_d", "braço direito", "cm", 14, 75},
	{"braco_e", "braço esquerdo", "cm", 14, 75},
	{"antebraco_d", "antebraço direito", "cm", 12, 60},
	{"antebraco_e", "antebraço esquerdo", "cm", 12, 60},
	{"coxa_d", "coxa direita", "cm", 25, 110},
	{"coxa_e", "coxa esquerda", "cm", 25, 110},
	{"panturrilha_d", "panturrilha direita", "cm", 18, 75},
	{"panturrilha_e", "panturrilha esquerda", "cm", 18, 75},
}

// Registro são as medidas tiradas num dia. Só aparece o que foi medido: nada é completado.
type Registro struct {
	Data    string             `json:"data"` // AAAA-MM-DD
	Valores map[string]float64 `json:"valores"`
}

// Servico liga as regras ao banco e às rotas.
type Servico struct {
	pool *pgxpool.Pool
	q    *db.Queries
	quem func(context.Context) (pgtype.UUID, bool)
	fuso *time.Location
}

// NovoServico recebe de quem é a requisição (quem) e o fuso do usuário, para saber que dia é hoje.
func NovoServico(pool *pgxpool.Pool, quem func(context.Context) (pgtype.UUID, bool), fuso *time.Location) *Servico {
	return &Servico{pool: pool, q: db.New(pool), quem: quem, fuso: fuso}
}

func invalido(formato string, args ...any) error {
	return &academia.Erro{Status: http.StatusBadRequest, Mensagem: fmt.Sprintf(formato, args...)}
}

// Registros devolve todas as medidas do usuário, por dia, do mais antigo ao mais novo. Uma
// linha por dia medido: anos de uso cabem numa resposta pequena.
func (s *Servico) Registros(ctx context.Context, uid pgtype.UUID) ([]Registro, error) {
	linhas, err := s.q.MedidasDoCorpo(ctx, uid)
	if err != nil {
		return nil, err
	}
	registros := []Registro{}
	for _, l := range linhas {
		data := l.Day.Time.Format(formatoData)
		if n := len(registros); n == 0 || registros[n-1].Data != data {
			registros = append(registros, Registro{Data: data, Valores: map[string]float64{}})
		}
		registros[len(registros)-1].Valores[l.Kind] = l.Value.Float64
	}
	return registros, nil
}

// Salvar grava as medidas de um dia, de hoje para trás. O que não vem no pedido fica como
// está; valor nulo apaga aquela medida do dia. Tudo entra junto, ou nada entra.
func (s *Servico) Salvar(ctx context.Context, uid pgtype.UUID, data string, valores map[string]*float64, agora time.Time) error {
	dia, err := s.dia(data, agora)
	if err != nil {
		return err
	}
	if len(valores) == 0 {
		return invalido("nenhuma medida informada")
	}
	for chave, v := range valores {
		if err := conferir(chave, v); err != nil {
			return err
		}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for chave, v := range valores {
			if v == nil {
				if _, err := q.ApagarMedida(ctx, db.ApagarMedidaParams{UserID: uid, Day: dia, Kind: chave}); err != nil {
					return err
				}
				continue
			}
			if err := q.SalvarMedida(ctx, db.SalvarMedidaParams{
				UserID: uid, Day: dia, Kind: chave, Value: pgtype.Float8{Float64: *v, Valid: true},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// ApagarDia apaga todas as medidas de um dia. Sem nenhuma, 404.
func (s *Servico) ApagarDia(ctx context.Context, uid pgtype.UUID, data string, agora time.Time) error {
	dia, err := s.dia(data, agora)
	if err != nil {
		return err
	}
	n, err := s.q.ApagarMedidasDoDia(ctx, db.ApagarMedidasDoDiaParams{UserID: uid, Day: dia})
	if err != nil {
		return err
	}
	if n == 0 {
		return &academia.Erro{Status: http.StatusNotFound, Mensagem: "não há medidas nesse dia"}
	}
	return nil
}

func (s *Servico) dia(data string, agora time.Time) (pgtype.Date, error) {
	d, err := time.Parse(formatoData, data)
	if err != nil || d.Year() < 1950 {
		return pgtype.Date{}, invalido("data inválida; use AAAA-MM-DD")
	}
	if data > agora.In(s.fuso).Format(formatoData) {
		return pgtype.Date{}, invalido("a data não pode ser no futuro")
	}
	return pgtype.Date{Time: d, Valid: true}, nil
}

func conferir(chave string, v *float64) error {
	i := slices.IndexFunc(Tipos, func(t Tipo) bool { return t.Chave == chave })
	if i < 0 {
		chaves := make([]string, len(Tipos))
		for i, t := range Tipos {
			chaves[i] = t.Chave
		}
		return invalido("medida desconhecida: %q (aceitas: %s)", chave, strings.Join(chaves, ", "))
	}
	t := Tipos[i]
	// NaN não é maior nem menor que nada: sem o IsNaN, passaria pelos limites.
	if v != nil && (math.IsNaN(*v) || *v < t.Min || *v > t.Max) {
		return invalido("%s fora do intervalo (%g a %g %s)", t.Nome, t.Min, t.Max, t.Unidade)
	}
	return nil
}

// HTTP

// Rotas monta /api/corpo. Toda resposta de escrita devolve a lista inteira: a tela nunca fica
// com meia informação.
func (s *Servico) Rotas() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.listar)
	r.Put("/{dia}", s.salvar)
	r.Delete("/{dia}", s.apagar)
	return r
}

type respostaLista struct {
	Registros []Registro `json:"registros"`
}

func (s *Servico) listar(w http.ResponseWriter, r *http.Request) {
	if uid, ok := s.usuario(w, r); ok {
		s.responderLista(w, r, uid)
	}
}

func (s *Servico) salvar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.usuario(w, r)
	if !ok {
		return
	}
	var p struct {
		Valores map[string]*float64 `json:"valores"`
	}
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if err := s.Salvar(r.Context(), uid, chi.URLParam(r, "dia"), p.Valores, time.Now()); err != nil {
		responderErro(w, err, "salvar medidas do corpo")
		return
	}
	s.responderLista(w, r, uid)
}

func (s *Servico) apagar(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.usuario(w, r)
	if !ok {
		return
	}
	if err := s.ApagarDia(r.Context(), uid, chi.URLParam(r, "dia"), time.Now()); err != nil {
		responderErro(w, err, "apagar medidas do corpo")
		return
	}
	s.responderLista(w, r, uid)
}

func (s *Servico) usuario(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	uid, ok := s.quem(r.Context())
	if !ok {
		jsonhttp.Erro(w, http.StatusUnauthorized, "sessão necessária")
	}
	return uid, ok
}

func (s *Servico) responderLista(w http.ResponseWriter, r *http.Request, uid pgtype.UUID) {
	registros, err := s.Registros(r.Context(), uid)
	if err != nil {
		jsonhttp.ErroInterno(w, "listar medidas do corpo", err)
		return
	}
	jsonhttp.Escrever(w, http.StatusOK, respostaLista{Registros: registros})
}

func responderErro(w http.ResponseWriter, err error, operacao string) {
	var e *academia.Erro
	if errors.As(err, &e) {
		jsonhttp.Erro(w, e.Status, e.Mensagem)
		return
	}
	jsonhttp.ErroInterno(w, operacao, err)
}
