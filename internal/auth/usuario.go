// Package auth cuida do login com passkey e das sessões.
package auth

import (
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Usuario adapta o usuário do banco ao que a biblioteca go-webauthn espera.
type Usuario struct {
	ID          pgtype.UUID
	Nome        string
	Credenciais []webauthn.Credential
}

// WebAuthnID é o "user handle" da passkey: os 16 bytes do UUID do usuário. É por ele que a
// entrada sem digitar usuário descobre de quem é a passkey.
func (u *Usuario) WebAuthnID() []byte { return u.ID.Bytes[:] }

func (u *Usuario) WebAuthnName() string                       { return u.Nome }
func (u *Usuario) WebAuthnDisplayName() string                { return u.Nome }
func (u *Usuario) WebAuthnCredentials() []webauthn.Credential { return u.Credenciais }

// descritores lista as passkeys do usuário no formato que a biblioteca usa para recusar
// cadastrar de novo uma passkey que ele já tem.
func (u *Usuario) descritores() []protocolDescriptor {
	lista := make([]protocolDescriptor, 0, len(u.Credenciais))
	for _, c := range u.Credenciais {
		lista = append(lista, c.Descriptor())
	}
	return lista
}
