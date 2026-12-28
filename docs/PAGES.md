# 🖥️ PAGES.md — telas do NexusOS

> Complementa o [`ROADMAP.md`](ROADMAP.md): o roadmap acompanha por fase, este arquivo
> acompanha por tela. Atualizar sempre que uma tela ganhar protótipo novo ou for
> implementada.
>
> Antes de criar tela nova, veja se ela não cabe numa que já existe: duas telas pequenas
> numa só costumam ser melhores que duas meio vazias.

**Status:** ⏳ só planejada · 🎨 prototipada · 🧱 esqueleto (existe, sem dado) · ✅ implementada

| Tela | Status | Fase | Celular | Desktop |
|---|---|---|---|---|
| Início | ✅ | 1 | Personagem (patente, nível, pontos, semana), "seu treinador" (o que ele diz, pergunta sobre as faltas, se o dia pede treino normal, leve ou descanso, "como acordei", "dor ou lesão", "vou jogar", o que está em pausa ou voltando, plano da semana com toque para folgar, quantos treinos cabem nesta semana e a sugestão de juntar exercícios quando um músculo ficaria de fora), "o que fazer hoje" (completo, leve ou versão curta) com o porquê e os exercícios com a meta, missões da semana (liga, dias da meta, 3 missões com progresso, semanas anteriores), atalhos, semana e acontecimentos | Personagem no topo; treino do dia ao centro, exercícios em duas colunas; atalhos, semana e acontecimentos à direita |
| Treino ao vivo | ✅ | 1 | Sem treino: o recomendado (igual ao Início). Com treino: um exercício por vez, meta em uma frase ("Faça 3 séries de 8 a 10 repetições com 26 kg em cada halter"), séries marcadas, dica e última vez; "Pular este exercício" pede o motivo em um toque e vai para o próximo; trocar mostra até 3 substitutos aprovados com o motivo, e o catálogo fica em "Ver todos os exercícios"; "É o mesmo aparelho: juntar" une dois cadastros. Ao concluir, avisa o que não foi feito. Com o treino de hoje feito, a tela mostra três cartões: o resultado (tempo, séries, XP, recordes), "Próximo treino" com o dia, sem botão de começar ("Treinar de novo hoje" fica discreto), e "O que ficou faltando", só com o que volta; o que pode passar é uma linha, com o porquê ao abrir. Fechar e abrir o app mostra o mesmo. O reposto aparece marcado no treino do dia, com "Hoje não". Exercício que passaria do ponto num músculo já sai do treino do dia, com o porquê e "Fazer mesmo assim"; com o treino aberto, vira sugestão ("Tirar de hoje"). "Anotar observação" guarda um texto no exercício, que volta como lembrete na próxima vez. O microfone fica ao lado do "Salvar série": flutuando, cobria o botão | Três colunas: lista do treino, exercício atual, descanso + dica + última vez |
| Registrar treino que já fiz | ✅ | 1 | Escolhe o treino e o dia (hoje, ontem ou outro); cada exercício com a meta, a última vez e o peso da última vez preenchido; "séries × repetições × peso" ou uma linha por série; "Não fiz" tira o exercício. Entra pelo Início ("Já treinei, só anotar"). Em `/treino/editar/:id` a mesma tela edita um treino já registrado: vem preenchida com o que foi gravado (séries iguais em "N × reps × peso", diferentes uma por linha), aceita "Treino livre", salva com "Salvar alterações" e volta à Agenda | Igual, numa coluna central |
| Agenda | ✅ | 1 | Mês em grade (setas e "Hoje"), resumo (feitos, cardio, faltas, descansos, previstos), legenda; tocar num dia abre o detalhe embaixo: treino feito com exercícios, os pulados com o motivo, as observações e botão "Editar", cardio do dia (apagar), previsto, "registrar" no dia que faltou, "fiz cardio nesse dia" (tipo, minutos e esforço, de hoje para trás), esporte marcado, marcar ou tirar descanso com motivo. Entra pelo menu e pelo cartão "Esta semana" do Início | Mês à esquerda, detalhe do dia à direita (hoje já aberto) |
| Progresso | ✅ | 1 | Evolução geral (média de todos os exercícios em %, linha no tempo, quantos subiram, ficaram iguais ou caíram), lista por grupo muscular com a melhor marca por extenso e a evolução; detalhe com uma linha que junta peso e repetições (abas para maior peso e volume), melhores marcas e últimos treinos; "Análise geral" (`?visao=geral`): treinos da semana, "Vale ajustar" (exercício que parou de evoluir ou músculo com séries demais, com um botão que abre no lugar da correção), séries por músculo contra o plano, resumo do treinador e dias treinados. "Responder agora" abre `/treino/sobra/:sessao/:exercicio`: uma pergunta por série, "quantas repetições ainda sobravam?" | Lista e detalhe lado a lado, o primeiro já aberto |
| Corpo | ✅ | 1 | Boneco 3D com as medidas em volta (número e diferença para a anterior); arrastar gira, atalhos de câmera (Frente, Lado, Costas) e estilos (Atleta, Escultura, Holograma). Tocar numa medida aproxima, a fita dá a volta e aparecem gráfico, comparação dos dois lados e como medir. Linha do tempo com "Ver evolução" e "Antes × Depois" (silhueta translúcida da 1ª medição). Cartão "Proporções e corpo" com Ombros/Cintura, Cintura/Quadril, % de gordura estimado e assimetrias. Registrar: o boneco fica preso no topo e vira para o campo em foco; a última medida é lembrete, nunca preenchida. Dia já medido abre preenchido, para corrigir | Boneco à esquerda, proporções, lista, detalhe ou formulário à direita |
| Plano | ✅ | 1 | Só leitura por padrão, treinos por extenso, distribuição de séries por grupo, aviso no treino que passa do ponto num músculo, prioridades e guia visual em 3 camadas por exercício; "Editar plano" libera criar/renomear/apagar plano e treinos, setas e remover | Treinos e prioridades à esquerda, exercícios à direita com arrastar e soltar |
| Conectar o Claude | ✅ | 1 | Tela de consentimento do OAuth, sem menu: quem pede, o que poderá fazer, para onde volta; Permitir ou Recusar. Aviso extra quando o retorno é do próprio computador | Igual, centralizada |
| Ajustes | ✅ | 1 | Tema, meta de dias da semana (`#meta`), avisos no celular (`#avisos`: ligar neste aparelho, hora, teste), conta, códigos de recuperação, importação e Claude. Com o app do Claude conectado, o cartão mostra "Abrir o Claude" e recolhe o passo a passo; o token do Claude Code fica recolhido em "Avançado" | Igual |

## Atalho "Falar com o Claude"

Fica no menu lateral e no Início. Com o app do Claude conectado (conexão OAuth do claude.ai
em Ajustes), abre `https://claude.ai/new` numa nova aba; no celular, esse endereço abre o app
do Claude. Sem conexão, leva ao passo a passo no cartão do Claude em Ajustes. O endereço não
leva query nem `#`: com eles, o iPhone abre o site em vez do app.

## Regras de texto (revisão de UX, 15/12/2026)

- Nada de abreviação de academia na tela: "26 kg em cada halter, 8 repetições", nunca
  "26/lado × 8". Em listas curtas, "26 kg × 8" com uma legenda que diz o que é o número.
- Nome de exercício nunca é cortado com reticências: quebra a linha.
- A tela inicial responde "o que eu faço hoje" sem precisar abrir outra.
- Aviso sem saída não entra: todo aviso diz o que fazer e tem um botão que abre no lugar em que se
  resolve, já no exercício certo.
- Semana pela metade nunca é comparada com a semana anterior inteira: parece queda sem ser.
- Formulário e botões de edição ficam num modo separado ("Editar plano"), não na leitura.
