package xp

import "testing"

func TestNivel(t *testing.T) {
	m, err := NovoMotor()
	if err != nil {
		t.Fatal(err)
	}
	// base 300, incremento 100: nível 2 em 300, nível 3 em 300+400 = 700.
	casos := []struct {
		xp, nivel, noNivel, doNivel int64
	}{
		{0, 1, 0, 300},
		{299, 1, 299, 300},
		{300, 2, 0, 400},
		{699, 2, 399, 400},
		{700, 3, 0, 500},
	}
	for _, c := range casos {
		n := m.Nivel(c.xp)
		if n.Nivel != c.nivel || n.XPNoNivel != c.noNivel || n.XPDoNivel != c.doNivel {
			t.Errorf("xp %d: %+v", c.xp, n)
		}
	}
}

func TestRegrasInvalidas(t *testing.T) {
	for _, conteudo := range []string{`nada`, `{"fuso":"Lugar/Nenhum","nivel":{"base":300}}`, `{"fuso":"UTC","nivel":{"base":0}}`} {
		if _, err := NovoMotorCom([]byte(conteudo)); err == nil {
			t.Errorf("regras %s deveriam ser recusadas", conteudo)
		}
	}
}
