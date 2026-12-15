# 🧭 DECISIONS.md — decisões do Overworld

> Escolhas estruturais (arquitetura, framework, banco, autenticação, hospedagem, deploy),
> com o porquê e o custo aceito. O escopo fica no [`ROADMAP.md`](ROADMAP.md). Uma linha por
> decisão, mais recentes no topo.

| Data | Decisão | Por quê | Custo aceito |
|---|---|---|---|
| 15/12/2026 | Nome de exibição ("Overworld") num lugar só, separado do nome técnico (`nexus-os`: repositório, pasta no servidor e container) | O nome de exibição é provisório e deve mudar; o técnico não precisa acompanhar | Dois nomes convivendo; uma constante e o manifest a lembrar |
| 15/12/2026 | Paleta quente (papel e tinta), cada área da vida é um atributo com cor própria, XP sempre dourado | Diferencia de app de treino genérico e ensina, pela cor, de onde veio cada ponto. O protótipo inicial em azul-marinho frio foi descartado por isso | Dois conjuntos de valores (claro e escuro) para manter com contraste mínimo de 4,5:1 |
| 15/12/2026 | Motor de gamificação único, alimentado por eventos dos módulos | Módulo novo ganha XP sem mudar o motor; regras de XP num lugar só | Uma camada de eventos a mais desde o MVP |
| 15/12/2026 | Acesso só pelo Tailscale até o lançamento | Dados pessoais; nenhuma porta do app aberta para a internet | Só os aparelhos do dono acessam; domínio e certificado exigem cuidado com as passkeys |
| 15/12/2026 | Passkeys, com 2FA como reserva | Dados pessoais pedem mais que senha | Passkey fica presa ao domínio: trocar de domínio exige recadastrar |
| 15/12/2026 | PostgreSQL em container na VPS | Relacional encaixa em treino, finanças e tarefas. O plano gratuito do Supabase já está ocupado por outros dois projetos | Backup e restauração por conta própria |
| 15/12/2026 | Servidor MCP com o SDK oficial em Go | Registrar e consultar por conversa usando as mesmas regras do app | Mais uma superfície de acesso para proteger (token próprio, escopo, log) |
| 15/12/2026 | Monolito modular em Go (chi) + React 19, Vite e Tailwind 4 como PWA, servido pelo Go | Mesma stack, Dockerfile e deploy do AniDeck, que já funcionam; a documentação inicial previa Next.js, que seria um framework novo para aprender | Duas linguagens (Go e TypeScript) |
| 15/12/2026 | Documentação e fluxo herdados do `modelo-projeto` | Projeto retomado sem registro exige reler o código para lembrar o que foi decidido | Documentos para manter desde o primeiro dia |

## Decisões pendentes

- **Domínio definitivo.** Bloqueia o cadastro da primeira passkey.
- **Acesso a dados em Go:** `pgx` com SQL à mão, ou `pgx` + `sqlc` (gera código Go tipado a
  partir do SQL). Bloqueia o primeiro handler que lê o banco.
- **Migrations:** aplicadas à mão (padrão do `sql/README.md`) ou por um `cmd/migrate` no
  deploy, como no AniDeck. Bloqueia o primeiro arquivo de `sql/`.
