package servidormcp

import (
	"context"
	"time"

	"github.com/JoaoMendes1/nexus-os/internal/academia"
)

// Medidas do corpo pela conversa: ler e registrar, com as regras de internal/corpo.

type entradaMedidas struct {
	Dia     string              `json:"dia,omitempty" jsonschema:"AAAA-MM-DD, hoje, ontem ou nome do dia da semana; vazio é hoje"`
	Valores map[string]*float64 `json:"valores" jsonschema:"medida -> valor. Chaves: peso (kg); em cm: altura, pescoco, ombros, peito, cintura, abdomen, quadril, braco_d, braco_e, antebraco_d, antebraco_e, coxa_d, coxa_e, panturrilha_d, panturrilha_e (_d direito, _e esquerdo). null apaga a medida daquele dia"`
}

func (s *Servidor) registrarFerramentasDoCorpo() {
	ferramenta(s, "medidas_corpo", EscopoLer,
		"Todas as medidas do corpo do usuário, por dia, do mais antigo ao mais novo: peso (kg), altura e contornos (cm). "+
			"Cada dia traz só o que foi medido nele: uma medida ausente não foi tirada naquele dia, então o valor atual é o "+
			"último dia que a tem. Use para ver evolução ou antes de comparar medidas.",
		func(ctx context.Context, c chamador, _ semEntrada) (string, error) {
			registros, err := s.corpo.Registros(ctx, c.uid)
			if err != nil {
				return "", err
			}
			return emJSON(map[string]any{"registros": registros})
		})
	ferramenta(s, "registrar_medidas", EscopoRegistrar,
		"Registra medidas do corpo num dia (\"hoje meu braço direito deu 37 e a cintura 82\"). Mande só o que o usuário "+
			"mediu: o que não vier fica como está, e medir de novo no mesmo dia corrige. Se ele não disser o lado de braço, "+
			"antebraço, coxa ou panturrilha, pergunte. Antes de chamar, mostre o que vai gravar e peça confirmação.",
		func(ctx context.Context, c chamador, in entradaMedidas) (string, error) {
			agora := time.Now()
			dia, err := academia.DiaDito(in.Dia, agora, s.academia.Fuso())
			if err != nil {
				return "", err
			}
			if err := s.corpo.Salvar(ctx, c.uid, dia, in.Valores, agora); err != nil {
				return "", err
			}
			return emJSON(map[string]any{"registrado": in.Valores, "dia": dia})
		})
}
