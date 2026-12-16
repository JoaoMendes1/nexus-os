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
