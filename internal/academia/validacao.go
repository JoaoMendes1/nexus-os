package academia

import (
	"math"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Limites dos campos. Servem para pegar erro de digitação ("800" em vez de "80"), não para
// julgar o treino de ninguém.
const (
	cargaMaximaKg     = 9999.99 // cabe no numeric(6,2) do banco
	repsMaximas       = 3600    // reps, ou segundos de prancha
	rirMaximo         = 20
	incrementoMaxKg   = 100
	nomeMaximo        = 80
	textoCurtoMax     = 60
	urlMaxima         = 500
	setupMaximo       = 500
	instrucoesMaximas = 2000
	notasMaximas      = 2000
)

// kg valida uma carga opcional: entre 0 e o máximo, com no máximo duas casas (2,3 kg do pino
// da polia, 5,7 kg de halter). Devolve a mensagem de erro, ou "" se estiver certo.
func kg(v *float64, maximo float64, nome string) (pgtype.Float8, string) {
	if v == nil {
		return pgtype.Float8{}, ""
	}
	x := *v
	if math.IsNaN(x) || math.IsInf(x, 0) || x < 0 || x > maximo {
		return pgtype.Float8{}, nome + " fora do intervalo"
	}
	centavos := x * 100
	if math.Abs(centavos-math.Round(centavos)) > 1e-6 {
		return pgtype.Float8{}, nome + " com mais de duas casas decimais"
	}
	return pgtype.Float8{Float64: math.Round(centavos) / 100, Valid: true}, ""
}

func inteiroOpcional(v *int32, maximo int32, nome string) (pgtype.Int4, string) {
	if v == nil {
		return pgtype.Int4{}, ""
	}
	if *v < 0 || *v > maximo {
		return pgtype.Int4{}, nome + " fora do intervalo"
	}
	return pgtype.Int4{Int32: *v, Valid: true}, ""
}

// textoOpcional limpa espaços; vazio vira "não informado".
func textoOpcional(v *string, maximo int, nome string) (pgtype.Text, string) {
	if v == nil {
		return pgtype.Text{}, ""
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return pgtype.Text{}, ""
	}
	if utf8.RuneCountInString(t) > maximo {
		return pgtype.Text{}, nome + " longo demais"
	}
	return pgtype.Text{String: t, Valid: true}, ""
}

// valoresDaSerie valida carga, reps e RIR de uma série. Pelo menos carga ou reps precisa vir:
// série sem nada não é registro.
func valoresDaSerie(p pedidoSerie) (carga pgtype.Float8, reps, rir pgtype.Int4, erro string) {
	if p.CargaKg == nil && p.Reps == nil {
		return carga, reps, rir, "informe a carga ou as repetições"
	}
	if carga, erro = kg(p.CargaKg, cargaMaximaKg, "carga"); erro != "" {
		return
	}
	if reps, erro = inteiroOpcional(p.Reps, repsMaximas, "repetições"); erro != "" {
		return
	}
	rir, erro = inteiroOpcional(p.RIR, rirMaximo, "reps em reserva")
	return
}

type exercicioValidado struct {
	nome                      string
	grupo, equipamento        pgtype.Text
	secundarios               []string
	unidadeCarga, unidadeReps string
	incremento                pgtype.Float8
	porLado                   bool
	videoURL                  pgtype.Text
	notasSetup                pgtype.Text
	instrucoes                pgtype.Text
}

// validarExercicio confere um exercício novo ou editado, vindo da tela ou da importação.
func validarExercicio(p pedidoExercicio) (v exercicioValidado, msg string) {
	nome, msg := textoOpcional(&p.Nome, nomeMaximo, "nome")
	if msg != "" {
		return v, msg
	}
	if !nome.Valid {
		return v, "dê um nome ao exercício"
	}
	v.nome = nome.String
	v.unidadeCarga, v.unidadeReps = p.UnidadeCarga, p.UnidadeReps
	if v.unidadeCarga == "" {
		v.unidadeCarga = "kg"
	}
	if v.unidadeReps == "" {
		v.unidadeReps = "reps"
	}
	if v.unidadeCarga != "kg" && v.unidadeCarga != "peso_corporal" {
		return v, "unidade de carga inválida"
	}
	if v.unidadeReps != "reps" && v.unidadeReps != "segundos" {
		return v, "unidade de repetição inválida"
	}
	if v.grupo, msg = textoOpcional(p.Grupo, textoCurtoMax, "grupo muscular"); msg != "" {
		return v, msg
	}
	if v.equipamento, msg = textoOpcional(p.Equipamento, textoCurtoMax, "equipamento"); msg != "" {
		return v, msg
	}
	v.secundarios = []string{}
	vistos := map[string]bool{}
	for _, s := range p.MusculosSecundarios {
		limpo := strings.TrimSpace(s)
		if limpo == "" {
			continue
		}
		if utf8.RuneCountInString(limpo) > textoCurtoMax {
			return v, "músculo secundário longo demais"
		}
		chave := normalizarNome(limpo)
		if !vistos[chave] {
			vistos[chave] = true
			v.secundarios = append(v.secundarios, limpo)
		}
	}
	if len(v.secundarios) > 8 {
		return v, "no máximo 8 músculos secundários"
	}
	if v.incremento, msg = kg(p.IncrementoKg, incrementoMaxKg, "incremento"); msg != "" {
		return v, msg
	}
	if v.incremento.Valid && v.incremento.Float64 == 0 {
		return v, "o incremento precisa ser maior que zero"
	}
	if v.videoURL, msg = textoOpcional(p.VideoURL, urlMaxima, "link de vídeo"); msg != "" {
		return v, msg
	}
	if v.videoURL.Valid {
		u, err := url.Parse(v.videoURL.String)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return v, "o link de vídeo precisa começar com https://"
		}
	}
	if v.notasSetup, msg = textoOpcional(p.NotasSetup, setupMaximo, "notas de regulagem"); msg != "" {
		return v, msg
	}
	if v.instrucoes, msg = textoOpcional(p.Instrucoes, instrucoesMaximas, "instruções"); msg != "" {
		return v, msg
	}
	v.porLado = p.PorLado
	return v, ""
}
