package academia

import (
	"strings"
	"testing"
	"time"
)

func TestPeriodoDoHistorico(t *testing.T) {
	fuso := time.FixedZone("BRT", -3*3600)
	agora := time.Date(2026, 12, 16, 22, 0, 0, 0, fuso) // quarta-feira
	casos := []struct{ de, ate, inicio, fim, erro string }{
		{"", "", "2026-11-17", "2026-12-16", ""},
		{"2026-12-01", "", "2026-12-01", "2026-12-16", ""},
		{"domingo", "ontem", "2026-12-13", "2026-12-15", ""},
		{"", "2026-12-10", "2026-11-11", "2026-12-10", ""},
		{"hoje", "ontem", "", "", "depois do fim"},
		{"2025-01-01", "", "", "", "um ano"},
		{"dezembro", "", "", "", "dia não entendido"},
	}
	for _, c := range casos {
		i, f, err := periodoDoHistorico(c.de, c.ate, agora, fuso)
		if c.erro != "" {
			if err == nil || !strings.Contains(err.Error(), c.erro) {
				t.Errorf("%q–%q: erro %v, queria %q", c.de, c.ate, err, c.erro)
			}
			continue
		}
		if err != nil || i.Format(formatoData) != c.inicio || f.Format(formatoData) != c.fim {
			t.Errorf("%q–%q: %s–%s %v, queria %s–%s", c.de, c.ate, i.Format(formatoData), f.Format(formatoData), err, c.inicio, c.fim)
		}
	}
}
