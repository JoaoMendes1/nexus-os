package academia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Dados iniciais do ambiente local: o mesmo arquivo da importação em Ajustes, lido de uma
// pasta fora do Git (dados-piloto/). Entra uma vez só, quando a conta ainda não tem nenhum
// exercício: depois disso o que vale é o que foi editado no app, e reimportar por cima
// desfaria a edição.

// ImportarSeVazio importa o arquivo para o usuário se ele existir e a conta estiver vazia.
// Devolve o resumo, ou nil quando não havia o que fazer.
func (s *Servico) ImportarSeVazio(ctx context.Context, uid pgtype.UUID, caminho string) (*ResumoImportacao, error) {
	if caminho == "" {
		return nil, nil
	}
	conteudo, err := os.ReadFile(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	exercicios, err := s.q.ListarExercicios(ctx, uid)
	if err != nil {
		return nil, err
	}
	if len(exercicios) > 0 {
		return nil, nil
	}

	var arq arquivoImportacao
	dec := json.NewDecoder(bytes.NewReader(conteudo))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&arq); err != nil {
		return nil, fmt.Errorf("ler %s: %w", caminho, err)
	}
	if erros := validarImportacao(arq); len(erros) > 0 {
		return nil, fmt.Errorf("%s tem erros: %s", caminho, strings.Join(erros, "; "))
	}
	var resumo ResumoImportacao
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		q := s.q.WithTx(tx)
		if resumo, err = aplicarImportacao(ctx, q, uid, arq); err != nil {
			return err
		}
		resumo.XP, err = s.ContabilizarPendentes(ctx, q, uid)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &resumo, nil
}
