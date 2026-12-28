# 🏗️ ARQUITETURA.md — como o NexusOS funciona

> Como o sistema funciona **hoje**, por dentro. Mudou o funcionamento, muda este arquivo no
> mesmo commit. O porquê de cada escolha está no [`DECISIONS.md`](DECISIONS.md).

## Visão geral

```
celular ou navegador ──> proxy (HTTPS) ──rede interna──> nexus-os:8080 ──> PostgreSQL + MEDIA_DIR
Claude ──MCP (OAuth / Bearer)──> servidor MCP (mesmo binário, mesmas regras) ──> PostgreSQL
```

- **Monolito modular:** cada área da vida é um módulo do mesmo app (academia, depois
  tarefas, finanças...). Os módulos gravam eventos; o motor de gamificação transforma os
  eventos em XP ([`GAMIFICACAO.md`](GAMIFICACAO.md)).
- **Um binário Go** serve a API, o servidor MCP e os arquivos do PWA (incluindo `sw.js` com
  `Cache-Control: no-cache` para uso offline na academia).

| Pasta | O que guarda |
|---|---|
| `cmd/server/` | O servidor HTTP: lê a configuração, abre o pool do banco, sincroniza pendências de XP/memória e desliga com calma no `SIGTERM` |
| `cmd/migrate/` | Aplica os arquivos de `sql/` que faltam, um por transação, com checksum e trava |
| `internal/academia/` | Módulo de treino: catálogo, fotos próprias (`MEDIA_DIR`), planos, treino ao vivo, agenda com compensação semanal, cardio, progresso e análise geral |
| `internal/xp/` | Motor de eventos, XP, níveis, patentes, missões semanais, liga pessoal e conquistas |
| `internal/corpo/` | Medidas do corpo por dia (peso, altura, contornos): ler, salvar, apagar. Mesmas regras para a tela e o MCP |
| `internal/ia/` | Cascata gratuita de IA (`Groq` → `OpenRouter` → `Gemini`) + parser local, comandos por voz/texto, RAG híbrido (RRF), revisão semanal em cache e AI Evals |
| `internal/avisos/` | Web Push: aparelhos cadastrados, hora do aviso e a goroutine que manda no máximo um por dia |
| `internal/servidormcp/` | Servidor MCP (35 ferramentas, 3 Resources, 2 Prompts), tokens e servidor OAuth do app do Claude |
| `internal/auth/` | Login com passkey, sessões e o middleware que exige sessão |
| `internal/db/` | Código gerado pelo `sqlc` a partir de `sql/consultas/`. Não se edita à mão |
| `internal/migracoes/` | Regra das migrations, usada pelo `cmd/migrate` e pelos testes |
| `internal/testebanco/` | Banco de teste zerado e com o schema aplicado |
| `internal/config/` | Lê as variáveis de ambiente; obrigatória faltando derruba o boot com o nome dela |
| `internal/httpapi/` | Rotas, middlewares (`somenteJSON`), `/health` e estáticos |
| `internal/jsonhttp/` | Ler pedido e escrever resposta JSON, erros no formato `{"erro": "..."}` |
| `sql/` | Schema versionado (`001` a `025`, com lacuna de `015` a `019`) e consultas do `sqlc` |
| `scripts/corpo/` | Gera o modelo 3D da tela Corpo (`client/src/corpo/modelo/corpo.bin`). Roda só quando o modelo muda, não no deploy |
| `client/` | Frontend: React 19, Vite, Tailwind 4, PWA com `sw.js` e fila offline de séries |

**Frontend no servidor:** o build (`client/dist`) vai para a imagem, e o Go o serve quando
`STATIC_DIR` está preenchida. Caminho que não é arquivo recebe o `index.html`, porque quem
resolve `/treino` é o roteador do React; arquivo com extensão que não existe é `404`. Os
arquivos de `assets/` têm hash no nome e ficam em cache por um ano; o `index.html`, nunca.

**Login no frontend:** o `ProvedorSessao` pergunta `/api/eu`. Com `401`, mostra a tela de
entrada (ou o primeiro acesso); com sessão, o app. A passkey usa `@simplewebauthn/browser`.

**Frontend em desenvolvimento:** `npm run dev` no `client/` (Vite, com recarga na hora), que
repassa `/api` e `/health` para o Go em `localhost:8080`.
- **Tarefas em segundo plano** rodam em goroutines do próprio servidor (avisos no celular,
  indexação de memória). Se um dia pesarem, viram worker: mesma imagem, outro comando.

## Autenticação

**Passkey** (biblioteca `go-webauthn`): o aparelho guarda uma chave privada e assina um
desafio sorteado pelo servidor, com biometria ou PIN (`UserVerification: required`). O
servidor guarda só a chave pública, em `credentials`.

- **Primeiro acesso:** enquanto não há usuário, o cadastro da primeira passkey exige o código
  de `BOOTSTRAP_TOKEN` (comparado em tempo constante). O usuário e a passkey são gravados
  juntos, sob uma trava: dois cadastros simultâneos viram um só.
- **Entrada:** passkey descobrível, sem digitar usuário. A passkey traz o `user handle` (o
  UUID do usuário), e o servidor confere a assinatura com a chave pública daquele usuário.
  Contador de uso que volta para trás é recusado (indício de passkey copiada).
- **Mais aparelhos:** logado, o usuário cadastra outra passkey em Ajustes.
- **Cerimônia:** o desafio de cada cadastro ou entrada fica na memória do servidor por 5
  minutos e vale uma vez, ligado ao navegador por um cookie `nexus_cerimonia`. Serve a uma
  instância só, que é o caso; um restart no meio só obriga a tentar de novo.
- **Sessão:** token de 32 bytes sorteados no cookie `nexus_sessao` (`HttpOnly`, `Secure`,
  `SameSite=Lax`), válido por 7 dias. O banco guarda só o SHA-256 dele em `sessions`: quem
  lê o banco não consegue se passar pelo usuário. Sair apaga a linha, e a sessão morre na
  hora. O login limpa as sessões vencidas.
- **CSRF:** o `SameSite=Lax` impede outro site de mandar o cookie num POST, e toda chamada
  com corpo é JSON, que um formulário de outro site não consegue imitar.
- **`user_id`** sai sempre da sessão, pelo middleware `ExigirSessao`; nunca do corpo ou da URL.
- **Domínio:** `WEBAUTHN_RP_ID` e `WEBAUTHN_ORIGINS`. Em `localhost` já funciona; o domínio
  definitivo é `nexus.joaomendes.dev.br`, e o RP ID é o próprio subdomínio (`DECISIONS.md`).
- **Códigos de recuperação:** a reserva para quando as passkeys se perdem. Em Ajustes, o
  usuário gera 10 códigos (16 caracteres de um alfabeto sem letras parecidas, cerca de 78
  bits cada); eles aparecem uma vez só, e o banco guarda o SHA-256 em `recovery_codes`.
  Cada código abre uma sessão uma vez (o `UPDATE ... WHERE used_at IS NULL` impede dois
  usos ao mesmo tempo). Gerar de novo invalida os anteriores. Código inexistente e código já
  usado têm a mesma resposta.

O servidor MCP vai usar um token próprio, com escopo limitado aos módulos liberados, e
registrar cada ação.

## Corpo em 3D

A tela Corpo (`client/src/corpo/`) desenha um boneco que toma a forma das medidas.

- **Modelo** (`corpo.bin`, 360 KB): malha do MakeHuman (domínio público, CC0), já em pose, com a
  cabeça e os pés trocados por capacete e tênis, mais
  variações: músculo, gordura e uma por medida, que engrossa só aquela faixa do corpo. Guarda
  também os pontos por onde a fita passa em cada medida.
- **Músculos** (`relevo.webp`, 94 KB): desenhados um a um em `scripts/corpo/musculos.py` e
  assados numa imagem de alturas, que o shader usa para inclinar a luz e escurecer os sulcos.
  Não mudam a forma, então não mexem na medida da fita. A força do relevo vem da cintura em
  relação à altura. Sem a imagem, o corpo fica liso e o resto funciona.
- **Ajuste** (`modelo.ts`, sem nada de tela): primeiro acha o músculo e a gordura que mais se
  aproximam de todas as medidas (o peso entra pelo volume do corpo); depois engrossa ou afina
  cada parte até a fita dar o número medido. O teste confere isso em três corpos diferentes.
  O que não foi medido é estimado para o desenho e nunca aparece como número.
- **Cena** (`cena.ts`, three.js, sem React): corpo, fitas com traços de 1 cm em escala real,
  luz, câmera e gestos. Respirar e balançar somam na placa de vídeo. Para de desenhar fora da
  tela e, com "reduzir movimento", só desenha quando algo muda.
  Em celular que não acompanha, baixa sozinha a nitidez e desliga duas sombras.
- **Etiquetas** (`Palco.tsx`): HTML por cima da cena, com a posição escrita direto no elemento.
- O three.js e o modelo são baixados só por quem abre a tela. Sem WebGL, a tela segue com a
  lista, os gráficos e o formulário.

**Regerar o modelo:** o comando está no topo de `scripts/corpo/gerar.py`.

## Banco

O plano (o que se pretende fazer) fica separado do registro (o que foi feito). Mudar o plano
nunca altera o histórico.

| Grupo | Tabelas | Para quê |
|---|---|---|
| Catálogo | `exercises` | Exercícios, com equipamento, incremento de carga e `per_side` |
| Plano | `workout_plans`, `plan_workouts`, `plan_exercises` | O que se pretende fazer, com a ordem da sequência |
| Registro | `workout_sessions`, `session_exercises`, `set_logs` | O que foi feito, série por série. `set_logs` é a fonte da verdade |
| Corpo | `body_measurements` | Uma linha por medida e dia; medir de novo no mesmo dia corrige |
| Gamificação | `events`, `xp_ledger`, `achievements`, `user_achievements` | Compartilhadas por todos os módulos |

- **Toda tabela de dado de usuário tem `user_id`,** inclusive as filhas. A chave
  estrangeira das filhas usa o par `(id, user_id)` do pai: o banco recusa ligar um registro
  a um pai de outro usuário, mesmo que o código erre.
- **`NULL` quer dizer "não informado".** Nada é completado com zero.
- **Carga sempre em kg, no total,** com duas casas. `per_side` marca aparelho com carga por
  lado; `load_unit` e `reps_unit` cobrem peso do corpo e exercício por tempo.
- **`workout_sessions.imported`** marca a sessão vinda da importação do histórico. Ela rende
  XP como um treino registrado depois, no dia em que foi feita.
- **Acesso ao banco:** `pgx` (driver) e `sqlc`, que gera o Go a partir do SQL escrito à mão
  em `sql/consultas/`. Carga (`numeric`) chega ao Go como `pgtype.Float8`: número com
  "não informado".
- **Gamificação** (`events`, `xp_ledger`, `achievements`) entra num arquivo próprio, junto
  com o motor.

## Treino ao vivo

- **Um treino aberto por usuário,** garantido por índice único no banco. "Começar" com um
  treino do plano copia os exercícios dele, na ordem; daqui em diante a sessão não depende
  mais do plano.
- **Treino do dia (recomendação):** cada treino do plano ativo ganha uma nota pelos grupos
  musculares dele, pesados pelas séries do plano: dias que esses grupos estão sem treino (até
  14), bônus pelos grupos prioritários do plano (`priority_groups`), bônus pelos dias sem o
  exercício principal (`foco.go`: o primeiro do grupo com mais séries; substituto conta) e
  desconto pelos grupos treinados hoje ou ontem, com meio desconto se o grupo do foco foi
  anteontem. Quase empate (notas a até 2 pontos da melhor) vai para o treino
  feito há mais tempo, com "nunca feito" primeiro, para o ciclo A/B se completar; depois a
  nota, depois a ordem do plano. A regra fica em `internal/academia/recomendacao.go`, testada sem banco; a
  resposta traz o motivo em uma ou duas frases e os exercícios com meta, última vez e
  sugestão de carga, antes de o treino começar. O usuário sempre pode escolher outro.
- **Depois do treino de hoje:** a recomendação passa a ser a do próximo dia que a Agenda prevê
  como treino (`data`), calculada com os fatos daquele dia, e o estado traz `feito`: o resumo
  de hoje, lido do banco (`feitohoje.go`), igual ao fechar e abrir o app.
- **Cada série guarda a sua carga e as suas reps.** O número da série é calculado no banco.
  Corrigir vale para qualquer série do treino aberto; apagar, só a última de cada exercício
  (apagar uma do meio deixaria um buraco na numeração).
- **Trocar por substituto** só antes da primeira série; depois, o substituto entra como
  exercício novo. A carga alvo e a nota do plano somem no substituto (eram do original); séries e
  reps ficam.
- **Trocas aprovadas** (`trocas.go`, lista em `trocas.json`): cada exercício sem série traz em `trocas`
  até 3 substitutos com o motivo, fora o que já está no treino e o que uma dor em andamento manda
  evitar. Só tem lista quem depende de aparelho, banco ou polia; os outros abrem o catálogo. O
  substituto é achado pelo nome (ou pelo nome juntado) e cadastrado no toque se não existir. Depois da
  troca, a primeira opção desfaz.
- **"Última vez":** as séries do mesmo exercício no treino concluído mais recente em que ele
  teve série, importado ou não.
- **Sem peso no histórico,** a carga alvo aparece como "meta do plano", não como peso já feito, e
  a resposta traz `parecido` (`parecido.go`): o exercício do mesmo grupo cujo nome começa com as
  mesmas palavras, fora os que já estão no treino. É só referência: não preenche a carga nem entra
  na progressão, porque o peso muda de um aparelho para outro. A tela oferece trocar por ele.
- **Pular com motivo** (`pular.go`): o motivo fica em `session_exercises.skip_reason` e aparece na
  agenda e no `historico`. O item continua no treino, sem série inventada, então não conta como
  treino do grupo muscular nem completa o treino do plano. Vale também para quem parou no meio: as
  séries feitas ficam. Registrar uma série desfaz o pulo. A edição do treino concluído não mostra o
  pulado sem séries, mas o mantém.
- **Observação do exercício** (`observacao.go`): fica em `session_exercises.notes`, gravada na hora, só com
  o treino aberto. Ao concluir vira memória (`training_memories`) e volta como lembrete na próxima vez do
  exercício; a agenda também mostra. Nota de treino importado não vira lembrete: ela explica a
  transcrição. Texto ainda não salvo fica no aparelho e entra antes de o treino ser concluído.
- **Repor o que faltou** (`reposicao.go`): compara o que cada treino concluído da semana pedia com o que
  foi feito, partindo do plano (a versão curta também conta). Para cada grupo, meta da semana menos
  feitas menos previstas nos dias que a meta ainda usa (os mesmos do treinador). Cada exercício ganha um
  destino: `repor` (dia e séries), `coberto`, `passar` ou `dor`. Nada é gravado: o plano é refeito a cada
  leitura, então faltar ou treinar muda o resto sozinho. Só ao começar o treino do dia o exercício entra na
  sessão, com as séries em `session_exercises.makeup_sets`; `sem_reposicao` o deixa de fora.
- **Tirar o que passa do ponto** (`excesso.go`): soma as séries por músculo (1 no principal, meia em quem
  ajuda) e, acima de 11 no treino ou de 30 na semana, tira um exercício do treino de hoje, primeiro o que
  repete um movimento. Ele entra na sessão como pulado, com o motivo, e `session_exercises.trim_choice`
  guarda a decisão (`tirado` ou `mantido`). Treino concluído com `mantido` vale por 28 dias: o app avisa,
  mas não tira. Prioridade do plano só recebe aviso, treino leve não corta, reposição que passaria do
  ponto vira `passar`, e exercício tirado não conta como falta. `sem_enxugar` começa com tudo.
- **A meta do exercício na sessão** é achada pelo exercício no treino do plano, não pela posição, que
  muda quando a versão curta ou uma pausa tira alguém da lista.
- **Juntar dois cadastros do mesmo aparelho** (`juntar.go`): treinos, plano, treino aberto e memórias
  passam a apontar para o exercício que fica; nenhuma série é regravada, então séries e notas não
  mudam. O nome que sai vai para `exercises.merged_names`: a conversa ainda o entende e a importação
  não o recria. Recusa quando a unidade é diferente ou quando os dois estão no mesmo treino do plano.
  Não tem volta: a tela pede para segurar o botão, e o MCP exige o nome exato.
- **Descartar** só vale para treino sem série. Com série, o caminho é concluir. Treino sem
  série tem atalho "Cancelar treino" no topo, e começar outro treino descarta o vazio sozinho
  (inclusive pelo MCP), em vez de travar com "já existe um treino em andamento".
- **Toda rota devolve o estado inteiro do treino,** e a tela só troca o que tem pelo que
  chegou.
- **Carga por lado:** a tela recebe o lado (como se pensa na academia) e manda o total.
- **Timer de descanso:** só no navegador. Guarda o horário de término no `localStorage`, então
  sobrevive a tela bloqueada e recarga. Usa o descanso do plano (`rest_seconds`) ou 90 s.
- **Progressão dupla** (`progressao.go`), calculada no servidor para o app e o MCP usarem a
  mesma regra. Olha a última vez do exercício:
  - carga de trabalho é a usada em mais séries (no empate, a maior);
  - se o número de séries do plano chegou ao topo da faixa com ela, sugere subir o
    incremento do exercício (por lado, quando o aparelho é por lado) e voltar ao começo da
    faixa; sem incremento cadastrado, diz para subir sem inventar o
    peso, e o formulário parte da carga da última vez;
  - senão, manter a carga e buscar o topo da faixa.
  - Desligada por exercício do plano (`suggest_progression`), com substituto, sem histórico
    ou em exercício de peso do corpo. A carga sugerida preenche a primeira série.

## XP

- `internal/xp` é o motor. As regras vêm de `regras.json`, embutido no binário.
- Concluir um treino roda, numa transação só: fechar a sessão, calcular recordes, gravar o
  evento em `events` e os créditos em `xp_ledger`. Se algo falha, nada fica pela metade.
- O motor recebe o evento e decide o XP; o módulo da academia não sabe valores. Assim, os
  próximos módulos (tarefas, finanças) só precisam emitir eventos.
- O nível não é guardado: sai da soma do `xp_ledger`, então mudar a curva não exige migração.
- O evento do treino leva os fatos que as missões olham (grupos, exercícios melhorados,
  treino do plano completo). Ao gravá-lo, o motor confere a semana e grava os eventos
  `week.goal_met` e `mission.completed`, cada um com chave única: nunca credita duas vezes.
- Patente, missões da semana e liga são calculadas na leitura (`GET /api/xp`), a partir dos
  eventos e de `weekly_goals` (a meta de dias, com a semana em que passou a valer). Nada de
  divisão da liga fica guardado: ela sai das semanas fechadas.
- Na subida do servidor, os treinos concluídos sem evento (o histórico importado antes de
  render XP) passam pelo motor, do mais antigo ao mais novo.
- Detalhes das regras: `docs/GAMIFICACAO.md`.

## Progresso

- Só entra treino concluído e série com reps: o treino aberto ainda pode mudar.
- O recorde de cada treino usa a mesma função do XP (`recordes.go`), para a tela e o XP
  nunca discordarem.
- O quadro de recordes mostra, para cada número de reps, a maior carga, mas só as marcas
  que nenhuma outra supera nas duas coisas (mais carga e mais reps). Sobra uma escada.
- O gráfico é SVG feito à mão (`client/src/progresso/`), sem biblioteca: é uma linha só, e
  uma biblioteca de gráficos pesaria mais que a tela inteira.
- A evolução (`evolucao.go`) junta peso e reps num número só: a melhor série do treino por
  carga x (1 + reps/30), em % sobre o primeiro treino medido. Sem carga, contam as reps.
  Treino sem a carga anotada, em exercício com carga, não vira ponto.
- A evolução geral é a média simples dos exercícios com ao menos dois treinos medidos. Todos
  contam desde o início, com 0% até o segundo treino: exercício novo não derruba a média.

## Agenda

- Um mês em semanas de segunda a domingo (`internal/academia/agenda.go`). Cada dia é
  `feito`, `faltou`, `descanso`, `previsto` ou `vazio`; a regra é uma função pura
  (`montarAgenda`), testada sem banco.
- Faltou só conta a partir do primeiro treino registrado. Treino feito vence um descanso
  marcado no mesmo dia.
- Folgas da semana: sete dias menos a meta daquela semana. De segunda a domingo, cada dia
  passado sem musculação (vazio, descanso ou só cardio) gasta uma. Dia vazio com folga
  sobrando é `descanso` (`da_semana`); só o excedente é `faltou`. O treinador lê a mesma
  agenda, então só pergunta o motivo do que passou das folgas.
- Descanso marcado fica em `rest_days` (dia local + motivo). Descanso automático: depois de
  tantos dias seguidos de treino (feitos ou previstos) quantos treinos o plano ativo tem.
- Previsto: a partir de hoje, a recomendação do dia (`recomendacao.go`) roda dia a dia sobre
  uma cópia dos fatos, como se o usuário treinasse todo dia que não é descanso. Para 92 dias
  à frente; depois, `vazio`. Hoje sem treino sempre traz o previsto, mesmo em dia de descanso.

## Plano

- A tela cria, renomeia e apaga planos e treinos, além de editar os exercícios de cada treino
  (alvo, descanso, notas e progressão; adicionar, remover e reordenar por setas ou arrastar e
  soltar no desktop). Importação continua disponível para trazer plano e histórico em lote.
- Mudar o plano nunca altera o registro: a sessão guarda os próprios exercícios e séries. Só
  o alvo de um treino aberto acompanha a mudança, porque ele é lido do plano na hora.
- A posição é única por treino e o Postgres confere linha a linha, então reordenar e fechar
  o buraco de uma remoção passam por uma posição temporária alta, numa transação.

## Importação

Traz catálogo, plano e histórico de um arquivo JSON, enviado em **Ajustes** (formato em
[`exemplos/importacao.exemplo.json`](exemplos/importacao.exemplo.json), com dados
inventados). O arquivo real tem dado pessoal e fica fora do Git (`dados-piloto/`).

- **No ambiente local, sem clique:** com `DADOS_INICIAIS` apontando para o arquivo (o
  `docker-compose.yml` aponta para `dados-piloto/ppl-piloto.json`), o servidor importa numa
  conta sem nenhum exercício: no boot, para as contas que já existem, e logo depois do
  primeiro acesso. Conta com dados nunca é reimportada, para não desfazer edição feita no
  app. No servidor, a variável não é definida.
- **Tudo ou nada:** o arquivo é conferido inteiro antes de tocar no banco, e a resposta
  lista cada erro com o lugar (`historico[2].exercicios[0].series[1]: ...`).
- **Reimportar não duplica:** exercício e plano são atualizados pelo nome; sessão importada
  com a mesma data e hora é pulada.
- **O plano importado vira o ativo.** Os exercícios de cada treino são substituídos; treino
  que saiu do plano é apagado, e as sessões feitas com ele ficam, só sem o vínculo.
- **Histórico entra concluído e com `imported = true`:** conta para "última vez", para a
  recomendação do treino do dia e rende XP com as mesmas regras, no dia em que foi feito.
- **Série sem carga e sem reps é recusada.** O que não se sabe (série que não foi anotada,
  carga em unidade incerta) vai nas notas do exercício ou da sessão, não vira número.
- Data só com o dia (`2026-12-14`) vira meio-dia UTC, para não mudar de dia no fuso do
  Brasil.

## Rotas

| Método | Rota | Autenticação | O que faz |
|---|---|---|---|
| GET | `/api/auth/estado` | Nenhuma | `{"primeiroAcesso": true}` enquanto não há usuário |
| POST | `/api/auth/cadastro/inicio` | Código (primeiro acesso) ou sessão | Opções da passkey: `200`; código errado ou desligado: `403`; já existe usuário e sem sessão: `401` |
| POST | `/api/auth/cadastro/fim` | Cerimônia | Grava a passkey: `201`; no primeiro acesso, já abre a sessão; outro primeiro acesso ganhou antes: `409` |
| POST | `/api/auth/entrada/inicio` | Nenhuma | Opções da entrada com passkey |
| POST | `/api/auth/entrada/fim` | Cerimônia | Confere a passkey e abre a sessão: `200`; não reconhecida: `401` |
| GET | `/api/auth/recuperacao` | Sessão | `{restantes, total}` dos códigos de recuperação |
| POST | `/api/auth/recuperacao/gerar` | Sessão | 10 códigos novos, mostrados uma vez: `201`; os anteriores deixam de valer |
| POST | `/api/auth/recuperacao/entrar` | Nenhuma | Gasta um código e abre a sessão: `200`; inválido ou já usado: `401` |
| POST | `/api/auth/sair` | Opcional | Apaga a sessão e o cookie: `204` |
| GET | `/api/eu` | Sessão | `{id, nome}` de quem está logado; sem sessão: `401` |
| GET | `/api/academia/exercicios` | Sessão | Catálogo do usuário |
| POST | `/api/academia/exercicios` | Sessão | Cria exercício: `201`; nome repetido: `409` |
| PUT | `/api/academia/exercicios/{id}` | Sessão | Edita exercício (grupo, secundários, equipamento, incremento, vídeo, regulagem, instruções) |
| GET / PUT / DELETE | `/api/academia/exercicios/{id}/foto` | Sessão | Lê, salva ou apaga a foto própria do aparelho em `MEDIA_DIR` |
| POST | `/api/academia/exercicios/{id}/juntar` | Sessão | Junta outro cadastro do mesmo aparelho neste exercício, migrando histórico e plano |
| POST | `/api/academia/importacao` | Sessão | Importa o arquivo JSON (até 1 MB): `200` com o resumo; com erro: `400` com a lista `erros` e nada gravado |
| GET | `/api/academia/progresso` | Sessão | Exercícios já feitos, com nº de treinos, última vez, melhor série e evolução em %; em `geral`, a média de todos por dia |
| GET | `/api/academia/progresso/{id}` | Sessão | Histórico do exercício, recorde de cada treino e quadro de recordes; de outra pessoa: `404` |
| GET | `/api/academia/analise` | Sessão | Análise geral: volume semanal por músculo vs plano, platôs com RIR, excessos e mapa anual de 52 semanas |
| GET / POST | `/api/academia/planos` | Sessão | Lista planos ou cria plano novo (`201`) |
| PUT / DELETE | `/api/academia/planos/{id}` | Sessão | Renomeia ou apaga plano |
| POST | `/api/academia/planos/{id}/ativar` | Sessão | Torna o plano o ativo |
| PUT | `/api/academia/planos/{id}/prioridades` | Sessão | `{"grupos": [...]}`: grupos musculares prioritários; grupo que não existe nos exercícios: `400` |
| POST | `/api/academia/planos/{id}/treinos` | Sessão | Adiciona treino ao plano (`201`) |
| PUT / DELETE | `/api/academia/plano-treinos/{id}` | Sessão | Renomeia ou apaga treino do plano |
| POST | `/api/academia/plano-treinos/{id}/reordenar` | Sessão | Reordena todos os exercícios do treino numa transação (arrastar e soltar) |
| POST | `/api/academia/plano-treinos/{id}/exercicios` | Sessão | Adiciona exercício no fim do treino: `201` |
| PUT | `/api/academia/plano-exercicios/{id}` | Sessão | Edita séries, faixa, carga, descanso, notas e progressão |
| DELETE | `/api/academia/plano-exercicios/{id}` | Sessão | Remove e fecha o buraco nas posições |
| POST | `/api/academia/plano-exercicios/{id}/mover` | Sessão | `{"direcao": "cima"\|"baixo"}`; na ponta, não muda nada |
| GET | `/api/academia/treinador` | Sessão | Estado do treinador ativo: faltas sem motivo, pausas por dor/lesão, semana, prontidão e esportes |
| POST | `/api/academia/treinador/resposta` | Sessão | Responde motivo de falta (descanso, dor ou outro) |
| PUT / POST | `/api/academia/treinador/pausas`, `/retomar` | Sessão | Pausa ou retoma grupo muscular/região por dor ou lesão |
| PUT | `/api/academia/semana` | Sessão | Define quantos treinos cabem numa semana específica (semana adaptada) |
| PUT | `/api/academia/checkin` | Sessão | Registra sono e disposição do dia |
| POST / DELETE | `/api/academia/atividades-marcadas`, `/{id}` | Sessão | Marca ou apaga esporte planejado (único ou semanal) |
| POST | `/api/academia/atividades-marcadas/{id}/resposta` | Sessão | Confirma ou descarta esporte marcado no dia seguinte |
| GET | `/api/academia/agenda?mes=AAAA-MM` | Sessão | Agenda do mês (sem `mes`, o atual): dias do grid com estado, treinos feitos (exercícios, séries, minutos), previsto e descanso, e o resumo do mês; mês inválido: `400` |
| PUT | `/api/academia/descansos/{AAAA-MM-DD}` | Sessão | `{motivo}` opcional (até 80 letras): marca ou troca o motivo do descanso: `204` |
| DELETE | `/api/academia/descansos/{AAAA-MM-DD}` | Sessão | Tira a marcação: `204`; dia sem marcação: `404` |
| POST / DELETE | `/api/academia/cardio`, `/{id}` | Sessão | Registra ou apaga atividade de cardio/esporte fora do plano |
| GET | `/api/academia/treino-atual` | Sessão | Estado: treino aberto (ou `null`), recomendação do dia ou do próximo dia de treino (sem treino aberto), resumo do treino de hoje, treinos da semana e treinos do plano ativo |
| POST | `/api/academia/sessoes` | Sessão | Começa treino (`treino_id` do plano, ou `null` para livre): `201`; já há um aberto: `409` |
| POST | `/api/academia/sessoes/{id}/exercicios` | Sessão | Adiciona exercício no fim |
| POST | `/api/academia/sessoes/{id}/exercicios/{item}/trocar` | Sessão | Troca por substituto (`exercicio_id`, ou `aprovado` com o nome de um da lista, que cadastra se faltar); com série: `409`; nome fora da lista: `404` |
| PUT / DELETE | `/api/academia/sessoes/{id}/exercicios/{item}/pulo` | Sessão | Pula exercício com motivo ou desfaz o pulo |
| PUT | `/api/academia/sessoes/{id}/exercicios/{item}/excesso` | Sessão | `{"tirar": true}` tira de hoje por excesso; `false` mantém |
| PUT | `/api/academia/sessoes/{id}/exercicios/{item}/observacao` | Sessão | Anota a observação do exercício (até 500 letras); vazia apaga |
| POST | `/api/academia/sessoes/{id}/series` | Sessão | Registra série: `201` |
| PUT | `/api/academia/series/{id}` | Sessão | Corrige série do treino aberto |
| DELETE | `/api/academia/series/{id}` | Sessão | Apaga a última série do exercício; outra: `409` |
| POST | `/api/academia/sessoes/{id}/concluir` | Sessão | Conclui, com notas opcionais; a resposta traz `concluido` com o XP e os recordes |
| DELETE | `/api/academia/sessoes/{id}` | Sessão | Descarta treino sem série; com série: `409` |
| GET | `/api/academia/treinos-feitos/modelo?treino={id}` | Sessão | Exercícios do treino do plano com a meta, a última vez e a progressão, para preencher a tela de registro |
| POST | `/api/academia/treinos-feitos` | Sessão | Treino já feito, contado depois: `{treino_id, data, notas, exercicios: [{exercicio_id, series}]}`. Nasce concluído (hoje: agora; outro dia: meio-dia dele, no fuso do usuário), numa transação só, com recordes e XP no dia do treino: `201`. Data futura: `400`. Pode coexistir com um treino aberto |
| GET | `/api/academia/treinos-feitos/{id}` | Sessão | Treino concluído (ao vivo, contado depois ou importado) pronto para editar: dia, treino do plano, notas e exercícios com as séries. Aberto ou de outro usuário: `404` |
| PUT | `/api/academia/treinos-feitos/{id}` | Sessão | Edita um treino concluído com o mesmo corpo do POST: o treino inteiro passa a ser o que veio, numa transação só. Exercício que continua mantém as notas e a marca de substituição; o que saiu some com as séries; as séries são regravadas na ordem. `data` vazia mantém o dia. O XP não muda (o evento `sessao:N` já existe); recordes, progresso e última vez saem do `set_logs` e se corrigem sozinhos |
| GET / PUT | `/api/academia/treinos-feitos/{id}/sobras/{exercicio}` | Sessão | Lê ou anota a sobra de repetições (RIR) por série de um exercício já feito |
| GET / PUT / DELETE | `/api/corpo`, `/api/corpo/{AAAA-MM-DD}` | Sessão | Lista, salva ou apaga medidas corporais do dia |
| GET / PUT | `/api/avisos` | Sessão | Lê configuração de avisos (chave pública VAPID, aparelhos, hora) ou altera a hora |
| POST | `/api/avisos/aparelhos`, `/remover`, `/teste` | Sessão | Cadastra ou remove inscrição Web Push e envia aviso de teste |
| GET | `/api/ia/estado` | Sessão | Quais provedores de IA estão configurados (sem expor chaves) |
| POST | `/api/ia/comando`, `/executar` | Sessão | Interpreta comando por voz/texto em ação estruturada e executa após confirmação |
| POST | `/api/ia/memoria/buscar`, `/analise-semanal`, `/referencia-exercicio` | Sessão | Busca híbrida nas notas (RAG), revisão semanal em cache e busca de referência de exercício |
| GET | `/api/mcp` | Sessão | Tokens válidos do MCP e as últimas 20 ações |
| POST | `/api/mcp/tokens` | Sessão | `{nome, escopos}`: `201` com o token, mostrado só nessa resposta |
| DELETE | `/api/mcp/tokens/{id}` | Sessão | Revoga: `204`; de outra pessoa ou já revogado: `404` |
| POST | `/mcp` | Token do MCP ou do OAuth (`Authorization: Bearer`) | Servidor MCP; sem token válido: `401` com o endereço dos metadados do OAuth |
| GET | `/.well-known/oauth-protected-resource`, `/.well-known/oauth-authorization-server` | Nenhuma | Metadados do OAuth (RFC 9728 e 8414) |
| POST | `/oauth/registrar` | Nenhuma | Registro dinâmico do cliente (RFC 7591); só aceita o retorno do Claude |
| GET | `/oauth/autorizar` | Nenhuma | Confere o pedido e manda para a tela `/conectar` |
| POST | `/oauth/token` | Nenhuma (PKCE) | Troca código ou renovação por tokens; erro no formato do RFC 6749 |
| GET | `/api/oauth/pedido` | Sessão | Quem pede e para onde volta, para a tela de consentimento |
| POST | `/api/oauth/consentir` | Sessão | Permite (código) ou recusa (`access_denied`) e devolve o endereço de volta |
| GET | `/api/xp` | Sessão | Nível geral, os 5 atributos, patente, missões, liga, conquistas e os últimos 20 créditos |
| PUT | `/api/xp/meta` | Sessão | Altera a meta semanal de dias de treino (1 a 7), valendo a partir da semana atual |
| GET | `/api/*` inexistente | — | `404` em JSON, nunca a página do app |
| GET | `/*` | Nenhuma | Build do frontend (só com `STATIC_DIR`); a tela pede login antes de qualquer dado |
| POST/PUT/PATCH | `/api/*` sem `Content-Type: application/json` | — | `415`: barra formulário de outro site (CSRF) |
| GET | `/health` | Nenhuma | `200` com o banco no ar; `503` (dependência fora), com o motivo, quando ele não responde em 2 s |

## Servidor MCP

- `internal/servidormcp`, com o SDK oficial em Go. Rota `/mcp` (fora de `/api`: o cliente é
  o Claude, não o navegador), Streamable HTTP sem estado.
- **Mesmas regras do app:** as ferramentas chamam as funções do pacote `academia`
  (`dominio.go`, `planodominio.go`) e do `xp` (`Resumo`, `MudarMeta`), as mesmas que a API
  usa. Nenhuma regra de treino mora no MCP.
- **Ferramentas (35 ao todo):**
  - Núcleo (`ferramentas.go`): `treino_do_dia`, `historico`, `agenda`, `ultima_vez` e
    `listar_exercicios` (escopo `ler`); `comecar_treino`, `registrar_serie`,
    `registrar_treino_feito`, `corrigir_treino` e `registrar_cardio` (escopo `registrar`).
    `corrigir_treino` usa a regra do `PUT /api/academia/treinos-feitos/{id}`, com o `sessao_id`
    que o `historico` devolve.
  - Resto do app (`ferramentasapp.go`): `ver_plano` e `meu_xp` (escopo `ler`);
    `responder_treinador`, `pausar_grupo`, `como_estou`, `adaptar_semana`, `marcar_esporte`,
    `editar_treino_do_plano`, `cadastrar_exercicio`, `concluir_treino`, `descartar_treino`,
    `corrigir_serie`, `apagar_ultima_serie`, `trocar_exercicio`, `pular_exercicio`,
    `anotar_observacao`, `juntar_exercicios`, `marcar_descanso`, `desmarcar_descanso`,
    `apagar_cardio` e `mudar_meta_semanal` (escopo `registrar`).
    `editar_treino_do_plano` recebe o treino inteiro como deve ficar e troca a lista numa
    transação; para exercício que já estava, campo vazio mantém o valor atual, e exercício novo
    no treino exige séries e repetições. `corrigir_serie` também mantém o que não veio.
  - Corpo (`ferramentascorpo.go`): `medidas_corpo` (escopo `ler`) e `registrar_medidas`
    (escopo `registrar`).
  - Análise, memória, Resources e Prompts (`recursos.go`): ferramentas `analise_semanal` e
    `buscar_memoria_treino` (escopo `ler`); 3 Resources (`nexus://plano/ativo`,
    `nexus://analise/semana`, `nexus://memoria/notas`); 2 Prompts (`revisar-semana`,
    `analisar-plato`).
- **Cada ferramenta vê uma parte:** `treino_do_dia` traz a semana atual (`semana`) e a contagem
  de tudo o que existe (`tudo_registrado`); `historico` traz um período (30 dias por padrão)
  série por série, com as notas, o cardio e os descansos marcados; `agenda` é a tela Agenda de
  um mês. As instruções do servidor mandam o Claude consultar o período certo antes de dizer
  que algo não foi registrado (ver `docs/PITFALLS.md`).
  `registrar_treino_feito` grava o treino inteiro contado depois, pela mesma regra da rota
  `POST /api/academia/treinos-feitos`; a descrição manda o Claude mostrar as séries e pedir
  confirmação antes, e nunca inventar carga ou reps. Toda ferramenta que grava pede o mesmo:
  mostrar o que vai ficar e confirmar.
- **Nome em vez de id:** o Claude diz "supino"; o servidor acha o exercício sem ligar para
  maiúsculas e acentos, e nome parcial vale quando só um combina. Ambíguo volta como erro com
  a lista, para o Claude perguntar. Exercício fora do treino entra no fim, como no app.
- **Token:** criado em Ajustes, mostrado uma vez, com o comando do Claude Code pronto. O banco
  guarda o SHA-256 (`mcp_tokens`). Revogado ou desconhecido: `401`. O `user_id` sai do token,
  nunca dos argumentos.
- **Registro:** toda chamada vai para `mcp_actions` (ferramenta, argumentos, ok ou erro), e
  Ajustes mostra as últimas.
- **Alcance:** o Claude Code usa o token de Ajustes; o app do Claude (celular, claude.ai,
  Desktop) conecta pelo login OAuth abaixo.

## Login do app do Claude (OAuth)

O app do Claude não aceita colar token: ele conecta por OAuth 2.1, a partir da nuvem da
Anthropic. O NexusOS é o próprio servidor de autorização (`internal/servidormcp/oauth.go`),
e o login continua sendo a passkey.

1. `POST /mcp` sem token responde `401` com `WWW-Authenticate: Bearer resource_metadata=...`.
2. O Claude lê `/.well-known/oauth-protected-resource` (o recurso é `<URL_PUBLICA>/mcp`) e
   `/.well-known/oauth-authorization-server`.
3. Registra-se sozinho em `POST /oauth/registrar` (RFC 7591). Só são aceitos os endereços de
   retorno do Claude: `https://claude.ai/api/mcp/auth_callback` e o loopback do Claude Code
   (`http://localhost/callback` e `http://127.0.0.1/callback`, porta livre). Outro endereço
   deixaria qualquer site pedir o consentimento do usuário em nome próprio. Cliente de mais
   de um dia que nunca conectou é apagado; o teto é 100.
4. `GET /oauth/autorizar` confere cliente, retorno, PKCE (só `S256`) e recurso, e manda o
   navegador para a tela `/conectar` do app (pede a passkey se preciso). Cliente ou retorno
   inválidos não redirecionam para lugar nenhum.
5. Na tela, Permitir chama `POST /api/oauth/consentir`, que cria um código de uso único
   (5 min, SHA-256 em `oauth_codes`) e devolve o endereço de volta ao Claude.
6. `POST /oauth/token` (formulário): troca o código, com o `code_verifier`, por um token de
   acesso (`nxa_`, 1 hora) e um de renovação (`nxr_`, 60 dias, trocado a cada uso). Código
   apagado ao ler: reuso é `invalid_grant`.

- **Conexão = linha de `mcp_tokens`**, com `oauth_client_id` e sem `token_hash`: aparece em
  Ajustes, revoga-se ali, e as ações ficam no mesmo registro. Revogada, os tokens dela param
  na hora (a conferência exige a conexão ativa).
- **Escopos:** `ler` sempre; `registrar` quando pedido (o Claude pede os dois).
- **Páginas do app não abrem dentro de outro site** (`X-Frame-Options: DENY`): um site que
  embutisse a tela de consentimento poderia induzir o clique em Permitir.

## Integrações externas

Todas opcionais — o app funciona integralmente sem nenhuma chave configurada (parser local +
busca lexical em português no PostgreSQL):

- **Groq (plano gratuito, `GROQ_API_KEY`):** transcrição de voz (`whisper-large-v3-turbo`) e
  interpretação JSON rápida (`openai/gpt-oss-120b` / `llama-3.3-70b-versatile`).
- **OpenRouter (modelos `:free`, `OPENROUTER_API_KEY`):** fallback gratuito para geração JSON.
- **Google Gemini (plano gratuito, `GEMINI_API_KEY`):** cascata `gemini-3.8-flash`..`3.5-flash-lite`,
  fallback multimodal de áudio, Google Search Grounding para referências de exercícios e
  embeddings (`gemini-embedding-001`, 768 dimensões) para o RAG híbrido.
- Falha ou indisponibilidade de qualquer provedor externo responde `503` (nunca `500`), com
  o motivo no corpo.

## Variáveis de ambiente

Os nomes estão no [`.env.example`](../.env.example). Variável obrigatória faltando derruba o
boot, com o nome dela no log.

## Onde o projeto roda

| | Local | Servidor |
|---|---|---|
| **Para quê** | Desenvolver | Uso diário |
| **Compose** | O `docker-compose.yml` deste repositório | O mesmo, em `~/nexus-os`, com um `docker-compose.override.yml` só do servidor |
| **Containers** | `db` (PostgreSQL 18), `migrate` (roda e sai) e `app` | Os mesmos |
| **Portas** | Só o app publica, em `127.0.0.1:8080` | Nenhuma para a internet: o proxy do servidor alcança o app |
| **Variáveis** | Valores de desenvolvimento no compose | O `.env` e o override do servidor, fora do Git |

**Deploy:** push na `main` roda o `.github/workflows/deploy.yml`, igual ao AniDeck: entra na
VPS por SSH (segredos `VPS_HOST`, `VPS_USER` e `VPS_SSH_KEY`), põe `~/nexus-os` na `main`,
roda `docker compose up -d --build` (o `migrate` antes do `app`) e confere o `/health`.
Migration com erro para o deploy com o app antigo no ar. Sem os segredos, o workflow falha
dizendo quais faltam.

## Treinador e avisos

`internal/academia/treinador.go` monta o que o cartão "Seu treinador" mostra. A regra é pura
(`montarTreinador`) e lê a própria agenda, então as duas telas nunca discordam.

- **Faltas:** os dias "faltou" depois do último treino, em até duas semanas. Sem motivo em
  `absence_reasons`, ele pergunta. "Descanso" marca os dias em `rest_days`; "dor" grava o
  grupo em `muscle_pauses`.
- **Grupo em pausa:** sai da nota da recomendação, e os exercícios que o usam (principal ou
  secundário) não entram no treino do dia nem na sessão. O plano não muda.
- **Lesão e dor** (`corpododia.go`): a pausa tem tipo (`dor_muscular`, `dor`, `lesao_leve`, `lesao`), cada um com
  o próprio prazo. `muscle_group` também aceita uma região (Joelho, Lombar...), que o Go traduz em grupos e
  em exercícios que a forçam. Lesão tem volta aos poucos (`easy_until`): menos séries e carga segura. Com sinal
  de alerta o app não promete data e manda procurar atendimento; ele nunca diagnostica.
- **Esporte cansa músculo** (`cansaco.go`): minutos x esforço (leve 3, médio 5, forte 8) x quanto o esporte
  usa cada grupo dá os dias em que o grupo conta como treinado ontem (até três). Voltar depois de 21 dias
  pesa um dia a mais. Na véspera de um esporte marcado (`planned_activities`), o grupo leva meio desconto.
  O esporte marcado nunca vira registro sozinho: no dia seguinte o treinador pergunta.
- **Normal, leve ou descanso** (`avaliarProntidao`): soma pontos da carga da véspera (série vale 15), dos
  dias seguidos, da parte do treino em músculo cansado e do sono e disposição do dia (`daily_checkins`).
  A versão leve faz dois terços das séries, com a carga da última vez; a meta fica em
  `session_exercises.target_sets`, então a reposição não cobra a diferença.
- **Calorias** (`kcalEstimada`): MET x peso x tempo, só com peso registrado. Aparecem, mas nenhuma regra usa.
- **Semana:** os treinos que faltam para a meta vão nos primeiros dias possíveis, e a folga
  sobra no fim. Tocar num dia usa a marcação de descanso da agenda. A previsão do mês segue a
  mesma conta: treina até a meta e folga no resto.
- **Semana adaptada** (`semanaadaptada.go`): `adapted_weeks` guarda só quantos treinos a pessoa quer
  naquela semana. Com 4 ou menos, e menos do que o plano tem, os exercícios do plano são
  redistribuídos: até 3 dias, corpo todo; com 4, superior e inferior. Cada grupo recebe a fatia do
  plano que esses dias dariam, menos o que já foi feito. Os treinos não ficam gravados: são refeitos a
  cada leitura, então faltar, folgar ou jogar bola muda o resto. O treino montado usa o id `0` na API,
  e a sessão guarda o nome em `workout_sessions.variation`. A meta da liga não muda.
- **Versão curta** (`versaocurta.go`): um exercício de cada grupo, na ordem do plano, depois o
  que couber em 35 minutos. Só aparece quando poupa 15 minutos ou mais.
- **Aviso** (`internal/avisos`): a cada minuto, confere quem passou do horário escolhido (até 3
  horas depois) e ainda não foi avisado no dia. Só manda com treino previsto, não começado e
  meta aberta. O endereço do aparelho precisa ser de um serviço de push conhecido, para o
  servidor não ser usado para chamar outras máquinas (SSRF). Aparelho que responde 404 ou 410
  sai do cadastro.
