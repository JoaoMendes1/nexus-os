package academia

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoaoMendes1/nexus-os/internal/db"
	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Juntar dois cadastros do mesmo aparelho ("Dorsal na máquina" e "Dorsal voador"). As séries não
// são regravadas: o item de cada treino só passa a apontar para o exercício que fica, então
// séries, notas e datas continuam como foram registradas. O nome que sai vira um nome antigo
// do que fica (merged_names): a conversa e a importação ainda o reconhecem.
//
// O XP não muda: recordes já creditados ficam, e nenhum treino é contado de novo.

// ExerciciosJuntados é o resultado da junção.
type ExerciciosJuntados struct {
	Ficou   string `json:"ficou"`
	Saiu    string `json:"saiu"`
	Treinos int32  `json:"treinos"` // treinos que mudaram de exercício
	Series  int32  `json:"series"`  // séries que vieram junto, intactas
	// PorLadoDiferente: um anotava a carga por lado e o outro no total. O banco guarda sempre o
	// total, então nada se perde, mas a tela passa a mostrar do jeito do que ficou.
	PorLadoDiferente bool `json:"por_lado_diferente"`
}

// JuntarExercicios passa tudo do exercício sai para o fica e apaga o sai. Ou tudo muda, ou nada.
func (s *Servico) JuntarExercicios(ctx context.Context, uid pgtype.UUID, sai, fica int64) (ExerciciosJuntados, error) {
	var r ExerciciosJuntados
	if sai == fica {
		return r, invalido("escolha dois exercícios diferentes")
	}
	var notasSetup pgtype.Text
	fotoSobrou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		linhas, err := q.TravarExerciciosParaJuntar(ctx, db.TravarExerciciosParaJuntarParams{UserID: uid, Ids: []int64{sai, fica}})
		if err != nil {
			return err
		}
		if len(linhas) != 2 {
			return naoEncontrado("exercício não encontrado")
		}
		a, b := linhas[0], linhas[1] // a sai, b fica
		if a.ID != sai {
			a, b = b, a
		}
		if a.LoadUnit != b.LoadUnit || a.RepsUnit != b.RepsUnit {
			return conflito(fmt.Sprintf("%s e %s contam de jeitos diferentes (kg ou peso do corpo, repetições ou segundos), então não são o mesmo exercício", a.Name, b.Name))
		}
		treinos, err := q.TreinosDoPlanoComOsDois(ctx, db.TreinosDoPlanoComOsDoisParams{Fica: fica, UserID: uid, Sai: sai})
		if err != nil {
			return err
		}
		if len(treinos) > 0 {
			return conflito(fmt.Sprintf("os dois estão no mesmo treino do plano (%s); tire um deles do plano antes de juntar", strings.Join(treinos, ", ")))
		}
		v, msg := completarCom(b, a)
		if msg != "" {
			return conflito(msg)
		}
		v.ID, v.UserID = fica, uid

		conta, err := q.ContarTreinosDoExercicio(ctx, db.ContarTreinosDoExercicioParams{UserID: uid, ExerciseID: sai})
		if err != nil {
			return err
		}
		r = ExerciciosJuntados{Ficou: b.Name, Saiu: a.Name, Treinos: conta.Treinos, Series: conta.Series, PorLadoDiferente: a.PerSide != b.PerSide}

		if err := q.PassarPlanoParaOutroExercicio(ctx, db.PassarPlanoParaOutroExercicioParams{Fica: fica, UserID: uid, Sai: sai}); err != nil {
			return err
		}
		if err := q.PassarSessoesParaOutroExercicio(ctx, db.PassarSessoesParaOutroExercicioParams{Sai: sai, Fica: fica, UserID: uid}); err != nil {
			return err
		}
		// A regulagem tem memória própria, refeita no fim com o texto dos dois.
		if err := q.ApagarMemoriaTreino(ctx, db.ApagarMemoriaTreinoParams{UserID: uid, SourceKey: fmt.Sprintf("regulagem:%d", sai)}); err != nil {
			return err
		}
		if err := q.PassarMemoriasParaOutroExercicio(ctx, db.PassarMemoriasParaOutroExercicioParams{
			Fica: pgtype.Int8{Int64: fica, Valid: true}, NomeSai: a.Name, NomeFica: b.Name,
			UserID: uid, Sai: pgtype.Int8{Int64: sai, Valid: true},
		}); err != nil {
			return err
		}
		// A foto é copiada antes do commit: se algo falhar, sobra um arquivo sem uso, nunca uma
		// foto perdida.
		if a.PhotoMime.Valid && !b.PhotoMime.Valid {
			switch err := copiarArquivo(s.caminhoDaFoto(uid, sai), s.caminhoDaFoto(uid, fica)); {
			case errors.Is(err, fs.ErrNotExist): // o arquivo já não existia: fica sem foto
				v.PhotoMime = pgtype.Text{}
			case err != nil:
				return err
			}
		}
		fotoSobrou = a.PhotoMime.Valid
		if err := q.CompletarExercicioJuntado(ctx, v); err != nil {
			return err
		}
		notasSetup = v.SetupNotes
		_, err = q.ApagarExercicio(ctx, db.ApagarExercicioParams{ID: sai, UserID: uid})
		return err
	})
	if err != nil {
		return ExerciciosJuntados{}, err
	}
	s.sincronizarMemoriaSetup(ctx, uid, fica, r.Ficou, notasSetup)
	s.agendarIndexacao(uid)
	if fotoSobrou {
		if err := os.Remove(s.caminhoDaFoto(uid, sai)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("apagar foto do exercício juntado", "erro", err)
		}
	}
	return r, nil
}

// completarCom monta o cadastro final: vale o que o que fica já tem, e o que sai preenche só os
// campos vazios. As regulagens dos dois se somam, porque são anotações do usuário.
func completarCom(fica, sai db.TravarExerciciosParaJuntarRow) (db.CompletarExercicioJuntadoParams, string) {
	ou := func(a, b pgtype.Text) pgtype.Text {
		if a.Valid {
			return a
		}
		return b
	}
	v := db.CompletarExercicioJuntadoParams{
		MuscleGroup: ou(fica.MuscleGroup, sai.MuscleGroup), Equipment: ou(fica.Equipment, sai.Equipment),
		VideoUrl: ou(fica.VideoUrl, sai.VideoUrl), Instructions: ou(fica.Instructions, sai.Instructions),
		SetupNotes: ou(fica.SetupNotes, sai.SetupNotes), PhotoMime: ou(fica.PhotoMime, sai.PhotoMime),
		SecondaryMuscles: fica.SecondaryMuscles, LoadStepKg: fica.LoadStepKg,
	}
	if len(v.SecondaryMuscles) == 0 {
		v.SecondaryMuscles = sai.SecondaryMuscles
	}
	// O incremento é por lado quando a carga é por lado: só serve se os dois anotam igual.
	if !v.LoadStepKg.Valid && fica.PerSide == sai.PerSide {
		v.LoadStepKg = sai.LoadStepKg
	}
	if fica.SetupNotes.Valid && sai.SetupNotes.Valid && fica.SetupNotes.String != sai.SetupNotes.String {
		v.SetupNotes.String = fica.SetupNotes.String + "\n" + sai.SetupNotes.String
		if utf8.RuneCountInString(v.SetupNotes.String) > setupMaximo {
			return v, "as notas de regulagem dos dois juntas passam do limite; encurte uma delas antes de juntar"
		}
	}
	v.MergedNames = slices.Concat(fica.MergedNames, []string{sai.Name}, sai.MergedNames)
	return v, ""
}

func copiarArquivo(de, para string) error {
	dados, err := os.ReadFile(de)
	if err != nil {
		return err
	}
	return os.WriteFile(para, dados, 0o640)
}

type pedidoJuntar struct {
	// FicaID é o exercício que continua; o da URL é o que sai.
	FicaID int64 `json:"fica_id"`
}

func (s *Servico) juntarExercicio(w http.ResponseWriter, r *http.Request) {
	uid, ok := s.quem(w, r)
	if !ok {
		return
	}
	sai, ok := idDaURL(w, r, "exercicio")
	if !ok {
		return
	}
	var p pedidoJuntar
	if !jsonhttp.Ler(w, r, &p) {
		return
	}
	if _, err := s.JuntarExercicios(r.Context(), uid, sai, p.FicaID); err != nil {
		responderErro(w, err, "juntar exercícios")
		return
	}
	s.responderEstado(w, r, uid, http.StatusOK)
}
