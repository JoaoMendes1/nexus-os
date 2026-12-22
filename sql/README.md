# 🗄️ sql/ — schema versionado do NexusOS

> Todo DDL do projeto vive aqui, num arquivo numerado por ordem de aplicação. O servidor
> **não cria tabela no boot**: quem aplica os arquivos é o `cmd/migrate`, que roda antes do
> app, localmente e no deploy. Se ele falhar, o app não sobe, e o log diz qual arquivo.
>
> O motivo veio de outro projeto: `CREATE TABLE IF NOT EXISTS` no boot cria, mas nunca
> altera. Uma coluna nova nunca chegava ao banco, e o boot anunciava sucesso mesmo assim.

---

## Como usar

1. Crie o arquivo com o próximo número livre e um nome que diga o que ele faz
   (`003_cria_tabela_x.sql`).
2. Não aplique à mão: o `cmd/migrate` aplica no deploy (e no ambiente local), em ordem, e
   recusa arquivo já aplicado que tenha mudado (checksum).
3. Rode a conferência que está comentada no fim do arquivo.
4. Registre o arquivo na tabela abaixo.

## Regras

- **Arquivo aplicado nunca é editado.** Correção é arquivo novo, com o motivo no
  cabeçalho. Editar um arquivo já aplicado faz o repositório mentir sobre o banco.
- **Todo arquivo se explica no cabeçalho:** o que muda, por quê, e o que acontece se for
  revertido.
- **Todo arquivo termina com a conferência**, comentada: a consulta que prova que ele fez
  o que prometeu. Contagem não basta; confira o predicado.
- **Destrutivo vem embrulhado.** `DELETE` e `DROP` de teste vão em `BEGIN; ... ROLLBACK;`
  para serem vistos sem serem aplicados.
- **A ordem em relação ao deploy importa.** Se o arquivo remove algo que o código ainda
  usa, ele roda **depois** do deploy. Se adiciona algo que o código novo exige, roda
  **antes**. O cabeçalho diz qual é o caso.

## Arquivos

| Arquivo | O que faz | Aplicado em |
|---|---|---|
| `001_academia.sql` | Usuários e as tabelas da academia: catálogo, plano e registro | Pelo `cmd/migrate` (ainda não está no servidor) |
| `002_autenticacao.sql` | Nome do usuário, passkeys (`credentials`) e sessões | Pelo `cmd/migrate` (ainda não está no servidor) |
| `003_treino_ao_vivo.sql` | Descanso por exercício do plano; um treino aberto por usuário | Pelo `cmd/migrate` (ainda não está no servidor) |
| `004_codigos_de_recuperacao.sql` | Códigos de recuperação (só o hash) | Pelo `cmd/migrate` (ainda não está no servidor) |
| `005_xp.sql` | Eventos dos módulos (`events`) e extrato de XP (`xp_ledger`) | Pelo `cmd/migrate` (ainda não está no servidor) |
| `006_mcp.sql` | Tokens do servidor MCP (só o hash) e registro de cada ação | Pelo `cmd/migrate` (ainda não está no servidor) |
| `020_medidas_corpo.sql` | Medidas do corpo por dia (peso, altura e contornos) | Pelo `cmd/migrate` |
| `022_reposicao.sql` | Séries pedidas de um exercício reposto no treino | Pelo `cmd/migrate` |

As consultas que o Go usa ficam em `consultas/`. O `sqlc` gera o código Go delas em
`internal/db` (`docker compose run --rm sqlc`), e o CI confere se o código gerado está em dia.

Banco novo: o `cmd/migrate` aplica todos, na ordem dos números.
