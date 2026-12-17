# ⚠️ PITFALLS.md — armadilhas do NexusOS

> Falhas silenciosas que já aconteceram neste projeto: o que não quebrou, só entregou errado
> ou passou despercebido. Erro que quebra com mensagem clara não entra, nem falha de processo
> (pressa, desatenção na revisão). Armadilha corrigida é marcada como resolvida, não apagada.
>
> As lições que vieram de outros projetos estão no [`AGENTS.md`](../AGENTS.md).

## Formato de cada item

- **Título:** descreve a armadilha, não a correção.
- **Incidente (dd/mm/aaaa):** o que se viu, exatamente como apareceu.
- **Causa:** por que acontecia.
- **O que torna isso silencioso:** por que passou despercebido.
- **Pergunta obrigatória:** o que responder antes de mexer na área.
- **Conferência:** o comando que prova que a armadilha não está armada.
- Quando resolvida, logo abaixo do título: **Resolvida em dd/mm/aaaa**, com o commit.

---

## Imagem que constrói, passa nos testes e não sobe

- **Incidente (15/12/2026):** `docker compose up --build` na staging com o CI verde, e o app
  saiu no boot com `xp: fuso "America/Sao_Paulo": unknown time zone America/Sao_Paulo`.
- **Causa:** o motor de XP carrega o fuso com `time.LoadLocation`, que lê a base de fusos do
  sistema. A imagem final (Alpine) não tem essa base; a máquina dos testes tem.
- **O que torna isso silencioso:** os testes rodam fora da imagem, e o CI só construía a
  imagem, sem subir. Tudo verde até alguém rodar o container.
- **Pergunta obrigatória:** o código novo depende de algo do sistema operacional (arquivo,
  fuso, certificado, programa) que a imagem final talvez não tenha?
- **Conferência:** o job `imagem` do CI sobe o `docker-compose.yml` e espera o `/health`.
  Localmente: `docker compose up --build` e `curl http://localhost:8080/health`.

## Claude afirma que um dado não existe quando só não o vê

- **Incidente (16/12/2026):** no app do Claude, no meio do treino, o Claude disse que o
  histórico só tinha 14 e 15/12, que o cardio de domingo não estava lá e ofereceu lançar de
  novo os treinos antigos. A Agenda do app mostrava tudo.
- **Causa:** o `treino_do_dia` trazia `semana` (só desde segunda) e nenhuma ferramenta lia dias
  anteriores ou o cardio. "Última vez" nula (exercício nunca feito) e carga nula (registro
  ambíguo, explicado nas notas, que não vinham) pareciam dado perdido.
- **O que torna isso silencioso:** nenhum erro: a ferramenta responde certo, só que pouco, e o
  modelo preenche a lacuna com uma conclusão segura demais. Os testes conferem o que vem, não
  o que falta.
- **Pergunta obrigatória:** ao criar ou mudar uma ferramenta do MCP, o Claude consegue saber
  pelo retorno o que ficou de fora (período, limite, campo nulo) e qual ferramenta consultar
  para ver o resto?
- **Conferência:** `go test -p 1 ./internal/servidormcp/ -run Historico` com
  `TEST_DATABASE_URL` definida.
- **Resolvida em 17/12/2026**, com a ferramenta `historico`, a `agenda` e o
  `tudo_registrado` no `treino_do_dia` (issue #28).
