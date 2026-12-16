package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"strings"

	"github.com/JoaoMendes1/nexus-os/internal/jsonhttp"
)

// Códigos de recuperação: a reserva para quando as passkeys se perdem (celular roubado,
// troca de aparelho sem sincronizar). Cada código vale uma entrada; depois de entrar, o
// caminho é cadastrar uma passkey nova em Ajustes.
//
// Formato: 16 caracteres em 4 grupos (ABCD-EFGH-JKMN-PQRS), de um alfabeto sem letras e
// números que se confundem (0/O, 1/I/L, U/V). São cerca de 78 bits aleatórios: adivinhar
// é inviável, mesmo sem limite de tentativas.

const (
	alfabetoCodigo    = "ABCDEFGHJKMNPQRSTVWXYZ23456789"
	tamanhoCodigo     = 16
	quantidadeCodigos = 10
)

func novoCodigo() (string, error) {
	// Rejeição de bytes acima do maior múltiplo do alfabeto: sem isso, as primeiras letras
	// sairiam um pouco mais que as outras.
	limite := byte(256 - 256%len(alfabetoCodigo))
	var b strings.Builder
	buf := make([]byte, 1)
	for b.Len() < tamanhoCodigo+3 {
		if b.Len() > 0 && (b.Len()+1)%5 == 0 {
			b.WriteByte('-')
			continue
		}
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		if buf[0] >= limite {
			continue
		}
		b.WriteByte(alfabetoCodigo[int(buf[0])%len(alfabetoCodigo)])
	}
	return b.String(), nil
}

// normalizarCodigo aceita o código digitado com minúsculas, espaços ou sem os hífens.
func normalizarCodigo(texto string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(texto) {
		if strings.ContainsRune(alfabetoCodigo, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hashCodigo(normalizado string) []byte {
	h := sha256.Sum256([]byte("recuperacao:" + normalizado))
	return h[:]
}

// gerarCodigos (logado) cria 10 códigos novos e invalida os anteriores. Os códigos só
// aparecem nesta resposta: o banco guarda o hash.
func (s *Servico) gerarCodigos(w http.ResponseWriter, r *http.Request) {
	id, ok := s.usuarioDaSessao(w, r)
	if !ok {
		return
	}
	codigos := make([]string, 0, quantidadeCodigos)
	hashes := make([][]byte, 0, quantidadeCodigos)
	for range quantidadeCodigos {
		c, err := novoCodigo()
		if err != nil {
			erroInterno(w, "sorteio do código", err)
			return
		}
		codigos = append(codigos, c)
		hashes = append(hashes, hashCodigo(normalizarCodigo(c)))
	}
	if err := s.repo.SubstituirCodigos(r.Context(), id, hashes); err != nil {
		erroInterno(w, "gravação dos códigos", err)
		return
	}
	escreverJSON(w, http.StatusCreated, map[string]any{"codigos": codigos})
}

// estadoCodigos (logado) diz quantos códigos ainda valem, para a tela avisar quando acabam.
func (s *Servico) estadoCodigos(w http.ResponseWriter, r *http.Request) {
	id, ok := s.usuarioDaSessao(w, r)
	if !ok {
		return
	}
	restantes, total, err := s.repo.ContarCodigos(r.Context(), id)
	if err != nil {
		erroInterno(w, "contagem dos códigos", err)
		return
	}
	escreverJSON(w, http.StatusOK, map[string]int64{"restantes": restantes, "total": total})
}

// entrarComCodigo (sem sessão) gasta um código e abre a sessão do dono dele.
func (s *Servico) entrarComCodigo(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Codigo string `json:"codigo"`
	}
	if !jsonhttp.Ler(w, r, &pedido) {
		return
	}
	codigo := normalizarCodigo(pedido.Codigo)
	if len(codigo) != tamanhoCodigo {
		escreverErro(w, http.StatusUnauthorized, "código de recuperação inválido ou já usado")
		return
	}
	id, err := s.repo.UsarCodigo(r.Context(), hashCodigo(codigo))
	if err == errNaoEncontrado {
		// Mesma mensagem para inexistente e já usado: não diz qual dos dois.
		escreverErro(w, http.StatusUnauthorized, "código de recuperação inválido ou já usado")
		return
	}
	if err != nil {
		erroInterno(w, "uso do código", err)
		return
	}
	u, err := s.repo.BuscarUsuario(r.Context(), id)
	if err != nil {
		erroInterno(w, "busca do usuário", err)
		return
	}
	if !s.abrirSessao(w, r, id) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]string{"nome": u.Nome})
}
