package academia

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
	"github.com/JoaoMendes1/nexus-os/internal/xp"
)

// Cardio (#23): bicicleta, corrida, caminhada... com tipo, duração e dia. Não é treino do
// plano: não tem séries nem grupos musculares, então não entra na recomendação. Rende um XP
// pequeno, uma vez por dia (#39), e qualquer atividade escrita (abdominal...) também vale.
// Na agenda, o dia só com cardio é "atividade" (descanso ativo), e não "faltou".

const (
	minutosMaximos   = 1440 // um dia inteiro; mais que isso é erro de digitação
	notasCardioMaxim = 200
)

// TiposDeCardio são os tipos aceitos, na ordem da tela. "outro" cobre o resto, com a
// descrição (o que o usuário escreveu) nas notas.
var TiposDeCardio = []string{"bicicleta", "corrida", "caminhada", "natacao", "eliptico", "remo", "outro"}

// apelidosDeCardio traduz o jeito de falar para o tipo guardado ("bike" -> bicicleta).
var apelidosDeCardio = map[string]string{
	"bike": "bicicleta", "bicicleta ergometrica": "bicicleta", "ergometrica": "bicicleta", "spinning": "bicicleta",
	"pedal": "bicicleta", "ciclismo": "bicicleta",
	"esteira": "corrida", "corrida na esteira": "corrida", "correr": "corrida",
	"caminhar": "caminhada", "caminhada na esteira": "caminhada",
	"nadar": "natacao", "piscina": "natacao",
	"transport": "eliptico", "eliptica": "eliptico",
	"remada": "remo", "remo ergometro": "remo",
}

// Cardio é uma atividade registrada.
type Cardio struct {
	ID      int64   `json:"id"`
	Data    string  `json:"data"` // AAAA-MM-DD
	Tipo    string  `json:"tipo"`
	Minutos int     `json:"minutos"`
	Notas   *string `json:"notas"`
	// XP que o registro rendeu: só a primeira atividade de cada dia rende (#39).
	Creditos []xp.Credito `json:"creditos,omitempty"`
}

type CardioPedido struct {
	Data    string  `json:"data"` // vazio é hoje
	Tipo    string  `json:"tipo"`
	Minutos int     `json:"minutos"`
	Notas   *string `json:"notas"`
}

// TipoDeCardio acha o tipo guardado a partir do que o usuário disse, sem ligar para
// maiúsculas e acentos. Falso se não reconhece.
func TipoDeCardio(dito string) (string, bool) {
	t := normalizarNome(dito)
	for _, tipo := range TiposDeCardio {
		if t == tipo {
			return tipo, true
		}
	}
	if tipo, ok := apelidosDeCardio[t]; ok {
		return tipo, true
	}
	return "", false
}

// tipoENotas resolve o tipo e as notas de uma atividade. Atividade que não é um dos tipos
// conhecidos ("abdominal", "futebol", "alongamento") vira "outro", com o que o usuário disse
// como descrição nas notas (#39). "outro" sem descrição não é aceito: na agenda, a descrição
// é o nome da atividade, e "Outra atividade" sozinho não diz nada.
func tipoENotas(dito string, notasDitas *string) (string, pgtype.Text, error) {
	notas, msg := textoOpcional(notasDitas, notasCardioMaxim, "descrição")
	if msg != "" {
		return "", pgtype.Text{}, invalido(msg)
	}
	tipo, ok := TipoDeCardio(dito)
	if !ok {
		d := strings.TrimSpace(dito)
		if d == "" {
			return "", pgtype.Text{}, invalido("diga qual foi a atividade")
		}
		if notas.Valid {
			d = d + " · " + notas.String
		}
		notas, msg = textoOpcional(&d, notasCardioMaxim, "descrição")
		if msg != "" {
			return "", pgtype.Text{}, invalido(msg)
		}
		tipo = "outro"
	}
	if tipo == "outro" && !notas.Valid {
		return "", pgtype.Text{}, invalido("escreva o que você fez (ex.: abdominal, alongamento)")
	}
	return tipo, notas, nil
}

// RegistrarCardio grava uma atividade num dia de hoje para trás.
func (s *Servico) RegistrarCardio(ctx context.Context, uid pgtype.UUID, p CardioPedido, agora time.Time) (Cardio, error) {
	quando, data, err := horaDoTreino(p.Data, agora, s.emissor.Fuso())
	if err != nil {
		return Cardio{}, err
	}
	tipo, notas, err := tipoENotas(p.Tipo, p.Notas)
	if err != nil {
		return Cardio{}, err
	}
	if p.Minutos < 1 || p.Minutos > minutosMaximos {
		return Cardio{}, invalido("duração fora do intervalo (1 a 1440 minutos)")
	}
	dia, _ := time.Parse(formatoData, data)
	var c Cardio
	// A atividade e o XP dela entram juntos, ou nenhum dos dois.
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		l, err := q.RegistrarCardio(ctx, db.RegistrarCardioParams{
			UserID: uid, Day: pgtype.Date{Time: dia, Valid: true}, Kind: tipo, Minutes: int32(p.Minutos), Notes: notas,
		})
		if err != nil {
			return err
		}
		c = cardioDaLinha(l.ID, l.Day, l.Kind, l.Minutes, l.Notes)
		c.Creditos, err = s.emissor.Emitir(ctx, q, uid, xp.AtividadeRegistrada, "dia:"+data, quando, map[string]any{"cardio_id": l.ID, "tipo": tipo})
		return err
	})
	return c, err
}

// ApagarCardio apaga uma atividade do usuário. Sem ela, 404.
func (s *Servico) ApagarCardio(ctx context.Context, uid pgtype.UUID, id int64) error {
	n, err := s.q.ApagarCardio(ctx, db.ApagarCardioParams{UserID: uid, ID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return naoEncontrado("atividade não encontrada")
	}
	return nil
}

func cardioDaLinha(id int64, dia pgtype.Date, tipo string, minutos int32, notas pgtype.Text) Cardio {
	return Cardio{ID: id, Data: dia.Time.Format(formatoData), Tipo: tipo, Minutos: int(minutos), Notas: texto(notas)}
}

// HTTP

func (s *Servico) registrarCardio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	var p CardioPedido
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	c, err := s.RegistrarCardio(r.Context(), uid, p, time.Now())
	if err != nil {
		responderErro(w, err, "registrar cardio")
		return
	}
	jsonhttp.Escrever(w, http.StatusCreated, c)
}

func (s *Servico) apagarCardio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "cardio"), 10, 64)
	if err != nil {
		jsonhttp.Erro(w, http.StatusBadRequest, "atividade inválida")
		return
	}
	if err := s.ApagarCardio(r.Context(), uid, id); err != nil {
		responderErro(w, err, "apagar cardio")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var diasDaSemana = map[string]time.Weekday{
	"domingo": time.Sunday, "segunda": time.Monday, "segunda-feira": time.Monday, "terca": time.Tuesday,
	"terca-feira": time.Tuesday, "quarta": time.Wednesday, "quarta-feira": time.Wednesday, "quinta": time.Thursday,
	"quinta-feira": time.Thursday, "sexta": time.Friday, "sexta-feira": time.Friday, "sabado": time.Saturday,
}

// DiaDito traduz o dia como o usuário fala para AAAA-MM-DD no fuso dele: vazio e "hoje",
// "ontem", "anteontem", o nome de um dia da semana (o mais recente, hoje incluído:
// "domingo", dito numa quarta, é o domingo que passou) ou a própria data AAAA-MM-DD. Assim o
// Claude não precisa saber que dia é hoje para registrar "domingo fiz bicicleta".
func DiaDito(dito string, agora time.Time, fuso *time.Location) (string, error) {
	hoje := diaLocal(agora, fuso)
	t := normalizarNome(dito)
	t = strings.TrimPrefix(t, "no ")
	t = strings.TrimPrefix(t, "na ")
	t = strings.TrimSuffix(t, " passado")
	t = strings.TrimSuffix(t, " passada")
	switch t {
	case "", "hoje":
		return hoje.Format(formatoData), nil
	case "ontem":
		return hoje.AddDate(0, 0, -1).Format(formatoData), nil
	case "anteontem":
		return hoje.AddDate(0, 0, -2).Format(formatoData), nil
	}
	if d, ok := diasDaSemana[t]; ok {
		volta := (int(hoje.Weekday()) - int(d) + 7) % 7
		return hoje.AddDate(0, 0, -volta).Format(formatoData), nil
	}
	if _, err := time.Parse(formatoData, t); err == nil {
		return t, nil
	}
	return "", invalido("dia não entendido; use AAAA-MM-DD, hoje, ontem ou o nome do dia da semana")
}

// Fuso é o fuso do usuário, para quem precisa traduzir "hoje".
func (s *Servico) Fuso() *time.Location { return s.emissor.Fuso() }
