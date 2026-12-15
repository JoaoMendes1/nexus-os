# 🧭 DECISIONS.md — decisões do NexusOS

> Escolhas estruturais (arquitetura, framework, banco, autenticação, hospedagem, deploy),
> com o porquê e o custo aceito. O escopo fica no [`ROADMAP.md`](ROADMAP.md). Uma linha por
> decisão, mais recentes no topo.

| Data | Decisão | Por quê | Custo aceito |
|---|---|---|---|
| 15/12/2026 | Reserva das passkeys por códigos de recuperação de uso único (no lugar do 2FA da doc) | Sem senha não há 2FA a fazer; o código é o que resolve "perdi o celular", funciona offline e não depende de outro app | O usuário precisa guardar os códigos fora do celular; quem os achar entra (por isso valem uma vez e podem ser trocados) |
| 15/12/2026 | Acesso só pelo Tailscale com o domínio próprio: DNS público para o certificado, Caddy recusa IP fora do Tailscale, DNS dividido no Tailscale leva os aparelhos pelo túnel | Mantém `nexus.joaomendes.dev.br` (e as passkeys presas a ele) sem migrar o DNS dos outros sites; o certificado sai como nos outros apps | Tailscale e um container de DNS (CoreDNS) a mais na VPS, e um ajuste no painel do Tailscale |
| 15/12/2026 | Importação de plano e histórico por arquivo JSON enviado na tela de Ajustes, não por comando no servidor | Não exige acesso ao servidor, e o `user_id` sai da sessão como em toda rota. O arquivo real (dado pessoal) nunca passa pelo Git | Uma rota a mais para proteger; arquivo limitado a 1 MB |
| 15/12/2026 | Domínio definitivo `nexus.joaomendes.dev.br`, com RP ID das passkeys igual ao subdomínio (não `joaomendes.dev.br`) | Segue o padrão dos outros apps. RP ID no subdomínio impede que outro site do mesmo domínio (anideck, portfólio) peça a passkey do NexusOS | Trocar de subdomínio exige recadastrar as passkeys (os códigos de recuperação cobrem a troca) |
| 15/12/2026 | Treino ao vivo: um treino aberto por usuário (índice único no banco), toda rota devolve o estado inteiro do treino | "O treino atual" nunca é ambíguo e dois toques em "Começar" não abrem duas sessões. Estado inteiro: a tela nunca fica com meia informação | Respostas um pouco maiores; treinar duas sessões em paralelo é impossível (não é caso real) |
| 15/12/2026 | POST, PUT e PATCH da API só aceitam `Content-Type: application/json` | O cookie `SameSite=Lax` barra outros sites, mas não outro subdomínio do mesmo domínio; JSON exige permissão de CORS, que o servidor não dá | O cliente sempre manda o cabeçalho, mesmo sem corpo |
| 15/12/2026 | Login com passkey (`go-webauthn` no servidor, `@simplewebauthn/browser` no navegador), primeiro acesso por código de ambiente | Sem senha para vazar ou esquecer; o código impede que outra pessoa faça o primeiro acesso num app que um dia pode ficar aberto | Sem reserva ainda: perder todas as passkeys exige mexer no banco |
| 15/12/2026 | Sessão no banco, com só o hash do token, em vez de JWT | Sair e revogar valem na hora, e um vazamento do banco não entrega sessões | Uma consulta ao banco por requisição |
| 15/12/2026 | `sqlc` rodando pela imagem Docker oficial, código gerado no Git | O sqlc depende de C para ler SQL do Postgres; pela imagem, nenhuma máquina precisa instalar nada, e quem só lê o código não precisa gerar | O CI confere se o código gerado está em dia |
| 15/12/2026 | Repositório público, com dado pessoal fora do Git (`dados-piloto/` no `.gitignore`) | Entrar no portfólio. O app continua de uso pessoal | A importação do piloto lê um arquivo que não vem com o clone |
| 15/12/2026 | Tons claros de XP e atributos escurecidos para 4,5:1 sobre todos os fundos, conferido por teste | Os tons da documentação inicial ficavam entre 3:1 e 4,5:1: serviam a ícone e barra, não a texto pequeno | Cores um pouco menos vivas no tema claro |
| 15/12/2026 | `user_id` também nas tabelas filhas, com chave estrangeira composta `(id, user_id)` | Toda consulta filtra direto por `user_id`, e o banco recusa ligar um registro ao pai de outro usuário mesmo que o código erre | Uma coluna repetida por tabela e um `UNIQUE (id, user_id)` em cada pai |
| 15/12/2026 | PostgreSQL 18 (não o 19) e Go 1.27 | Go: versão atual. Postgres: o 19 saiu há pouco e ainda está no 19.0; o 18 tem um ano de correções. Subir de versão maior depois é um dump e restore | Uma atualização de versão maior do banco mais à frente |
| 15/12/2026 | Migrations aplicadas automaticamente no deploy por um `cmd/migrate`, com checksum SHA-256 de cada arquivo | Aplicação à mão é esquecida; o AniDeck passou de manual para automática pelo mesmo motivo. O checksum impede editar arquivo já aplicado | Um comando a mais para manter e testar; migration com erro barra o deploy |
| 15/12/2026 | Acesso ao banco com `pgx` + `sqlc` | O SQL continua escrito à mão, e o `sqlc` gera as funções Go tipadas: coluna renomeada vira erro antes de rodar, não em produção | Um passo de geração (`sqlc generate`) e uma pasta de código gerado que não se edita |
| 15/12/2026 | Nome do app: **NexusOS** (antes, "Overworld" provisório), escrito num lugar só (`client/src/app/nome.ts`); nome técnico `nexus-os` (repositório, pasta no servidor e container) | O nome já mudou uma vez; trocar não pode exigir busca no código | Uma constante e o manifest a lembrar |
| 15/12/2026 | Paleta quente (papel e tinta), cada área da vida é um atributo com cor própria, XP sempre dourado | Diferencia de app de treino genérico e ensina, pela cor, de onde veio cada ponto. O protótipo inicial em azul-marinho frio foi descartado por isso | Dois conjuntos de valores (claro e escuro) para manter com contraste mínimo de 4,5:1 |
| 15/12/2026 | Motor de gamificação único, alimentado por eventos dos módulos | Módulo novo ganha XP sem mudar o motor; regras de XP num lugar só | Uma camada de eventos a mais desde o MVP |
| 15/12/2026 | Acesso só pelo Tailscale até o lançamento | Dados pessoais; nenhuma porta do app aberta para a internet | Só os aparelhos do dono acessam; domínio e certificado exigem cuidado com as passkeys |
| 15/12/2026 | Passkeys, com 2FA como reserva | Dados pessoais pedem mais que senha | Passkey fica presa ao domínio: trocar de domínio exige recadastrar |
| 15/12/2026 | PostgreSQL em container na VPS | Relacional encaixa em treino, finanças e tarefas. O plano gratuito do Supabase já está ocupado por outros dois projetos | Backup e restauração por conta própria |
| 15/12/2026 | Servidor MCP com o SDK oficial em Go | Registrar e consultar por conversa usando as mesmas regras do app | Mais uma superfície de acesso para proteger (token próprio, escopo, log) |
| 15/12/2026 | Monolito modular em Go (chi) + React 19, Vite e Tailwind 4 como PWA, servido pelo Go | Mesma stack, Dockerfile e deploy do AniDeck, que já funcionam; a documentação inicial previa Next.js, que seria um framework novo para aprender | Duas linguagens (Go e TypeScript) |
| 15/12/2026 | Gráfico do Progresso em SVG próprio, sem biblioteca | Uma linha por exercício não justifica 50–100 KB de biblioteca no PWA | Dica, eixos e teclado escritos e mantidos aqui; se vierem gráficos variados, reavaliar |
| 15/12/2026 | Documentação e fluxo herdados do `modelo-projeto` | Projeto retomado sem registro exige reler o código para lembrar o que foi decidido | Documentos para manter desde o primeiro dia |

## Decisões pendentes

- Nenhuma no momento.
