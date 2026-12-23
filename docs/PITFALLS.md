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

## Atalho para um `#` da mesma tela que não faz nada

- **Resolvida em 17/12/2026**, no commit da issue #26.
- **Incidente (17/12/2026):** com Ajustes aberto, clicar em "Falar com o Claude" no menu
  (`/ajustes#claude`) não fazia nada: nem rolava até o cartão do Claude.
- **Causa:** a rolagem até o `#` rodava num `useEffect` com `[]`. Trocar só o hash não
  remonta a tela no React Router, então o efeito não roda de novo.
- **O que torna isso silencioso:** vindo de outra tela, funciona; o teste e a conferência
  sempre partiam de outra tela.
- **Pergunta obrigatória:** o efeito que lê a URL depende de `useLocation()` (hash, busca)
  ou só da montagem?
- **Conferência:** `grep -rn "window.location.hash" client/src` não acha nada; o hash vem de
  `useLocation()`.

## Claude afirma que um dado não existe quando só não o vê

- **Resolvida em 17/12/2026**, com a ferramenta `historico`, a `agenda` e o
  `tudo_registrado` no `treino_do_dia` (issue #28).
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

## Meta do plano que parece peso já feito

- **Resolvida em 21/12/2026**, na issue #60.
- **Incidente (21/12/2026):** no treino ao vivo, a remada aparecia com 36 kg preenchidos e sem
  última vez. Quem treina tinha feito uma remada no treino anterior e concluiu que o registro
  sumiu e que o peso estava errado.
- **Causa:** o treino importado usou outro cadastro ("articulada", não "unilateral"). Sem
  histórico no cadastro do plano, a tela usava a carga alvo sem dizer de onde ela vinha.
- **O que torna isso silencioso:** nenhum dado se perdeu e nenhum erro aparece: cada parte
  responde certo sobre o próprio cadastro.
- **Pergunta obrigatória:** todo número preenchido pelo app diz se veio do plano ou do que foi feito?
- **Conferência:** `go test -p 1 ./internal/academia/ -run Parecido` e `npm test -- Treino`.

## Texto só para leitor de tela que alarga a página no celular

- **Resolvida em 23/12/2026**, no commit da issue #79.
- **Incidente (23/12/2026):** com um exercício pulado no fim do treino, a página ficava com 751 px num
  celular de 390 px, e a barra de navegação saía da tela.
- **Causa:** `sr-only` usa `position: absolute`. Dentro de uma faixa com rolagem sem `relative`, o texto
  escapa do corte da faixa e conta na largura da página.
- **O que torna isso silencioso:** o texto é invisível, e sem exercício pulado a tela fica certa.
- **Pergunta obrigatória:** a faixa com `overflow-x-auto` que recebe um `sr-only` tem `relative`?
- **Conferência:** no celular, `document.documentElement.scrollWidth` igual à largura da tela.

## Duas telas que calculam o próximo treino com datas diferentes

**Resolvida em 23/12/2026** (#89).

- **Incidente (23/12/2026):** depois de concluir o treino, a tela Treino oferecia o Pull A "para
  hoje", enquanto a Agenda e a reposição diziam Pull B amanhã.
- **Causa:** a recomendação usava sempre a data de hoje; a Agenda simula o dia do treino. Um dia
  a mais de descanso muda a nota dos treinos e, com ela, o escolhido.
- **O que torna isso silencioso:** cada tela, sozinha, está certa e tem teste. O erro só aparece
  ao comparar as duas.
- **Pergunta obrigatória:** a tela nova que fala de um treino futuro usa o dia que a Agenda prevê?
- **Conferência:** `go test ./internal/academia -run TestDepoisDeTreinarRecomendaOProximoDia`
