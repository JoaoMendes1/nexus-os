// Package jsonhttp tem o básico de uma API JSON: ler o pedido, escrever a resposta e
// responder erros sempre no mesmo formato ({"erro": "..."}).
package jsonhttp

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

// LimitePadrao é o maior corpo de pedido aceito. Nenhuma rota do app precisa de mais.
const LimitePadrao = 16 << 10

// Escrever responde corpo em JSON. no-store: resposta com dado pessoal não fica em cache.
func Escrever(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("falha ao escrever resposta JSON", "erro", err)
	}
}

// Erro responde {"erro": mensagem}. A mensagem aparece para o usuário: escrever em português,
// dizendo o que fazer.
func Erro(w http.ResponseWriter, status int, mensagem string) {
	Escrever(w, status, map[string]string{"erro": mensagem})
}

// ErroInterno registra o detalhe no log e devolve ao navegador só uma mensagem genérica: o
// erro do banco pode conter dado que não deve sair do servidor.
func ErroInterno(w http.ResponseWriter, onde string, err error) {
	slog.Error("erro interno", "onde", onde, "erro", err)
	Erro(w, http.StatusInternalServerError, "erro inesperado no servidor")
}

// Ler decodifica o corpo em destino. Campo desconhecido é recusado: um erro de digitação no
// cliente ("carga" em vez de "carga_kg") vira 400, em vez de gravar "não informado" calado.
// Em caso de erro, já respondeu 400 e devolve false.
func Ler(w http.ResponseWriter, r *http.Request, destino any) bool {
	return LerAte(w, r, destino, LimitePadrao)
}

// LerAte é o Ler com outro limite de tamanho, para a rota que recebe arquivo (importação).
func LerAte(w http.ResponseWriter, r *http.Request, destino any, limite int64) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limite))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		msg := "pedido mal preenchido"
		var grande *http.MaxBytesError
		switch {
		case errors.Is(err, io.EOF):
			msg = "pedido vazio"
		case errors.As(err, &grande):
			msg = "pedido grande demais"
		default:
			// Diz onde está o erro (campo desconhecido, tipo errado): ajuda a consertar o arquivo.
			msg += ": " + err.Error()
		}
		Erro(w, http.StatusBadRequest, msg)
		return false
	}
	return true
}
