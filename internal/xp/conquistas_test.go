package xp

import "testing"

func TestAvaliarConquistas(t *testing.T) {
	itens := []ItemConquista{
		{ID: "dez", Tipo: "treinos", Meta: 10, Titulo: "Dez"},
		{ID: "meta", Tipo: "metas_semanais", Meta: 1, Titulo: "Meta"},
	}
	got := avaliarConquistas(itens, contadoresDeConquista{"treinos": 4, "metas_semanais": 3})
	if got[0].Desbloqueada || got[0].Feito != 4 || got[0].Meta != 10 {
		t.Fatalf("bloqueada com progresso: %+v", got[0])
	}
	if !got[1].Desbloqueada || got[1].Feito != 1 {
		t.Fatalf("o progresso para na meta: %+v", got[1])
	}
}

func TestRegrasRecusamConquistaDesconhecida(t *testing.T) {
	m, err := NovoMotor()
	if err != nil || len(m.regras.Conquistas) == 0 {
		t.Fatalf("regras embutidas: %v", err)
	}
	ruim := []byte(`{"fuso":"America/Sao_Paulo","nivel":{"base":300,"incremento":100},
		"patentes":[{"rank":"F","titulo":"I","nivel_minimo":1}],
		"semana":{"meta_padrao":4,"inicio_do_rodizio":"2026-01-05"},
		"liga":{"divisoes":["Bronze"],"desce_com_falta_de":2},
		"conquistas":[{"id":"x","tipo":"volume_kg","meta":1}]}`)
	if _, err := NovoMotorCom(ruim); err == nil {
		t.Fatal("conquista por volume não existe e deveria derrubar o boot")
	}
}
