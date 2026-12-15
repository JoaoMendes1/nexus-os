# 🏗️ ARQUITETURA.md — como o __NOME__ funciona

> Como o sistema funciona **hoje**, por dentro. Mudou o funcionamento, muda este arquivo no
> mesmo commit. O porquê de cada escolha está no [`DECISIONS.md`](DECISIONS.md).

<!-- MODELO: cada seção abaixo é opcional; apague a que não se aplica (um site estático não
tem Autenticação nem Banco). Enquanto o projeto estiver em planejamento, deixe o aviso
abaixo; apague quando este arquivo descrever o que existe. -->

> 🕐 **Arquitetura planejada.** Nada abaixo existe em código ainda.

## Visão geral

<!-- MODELO: as peças e como se ligam, num desenho de texto. Ex.:
navegador ──HTTPS──> Caddy ──rede interna──> __SLUG__:8080 ──> banco -->

## Autenticação

<!-- MODELO: como alguém prova quem é, onde o token é validado e de onde vem o id do usuário
(sempre do token). -->

## Banco

<!-- MODELO: as tabelas, para que serve cada uma e como o dado de um usuário fica isolado do
de outro. O schema fica em sql/ ou nas migrations; aqui vai o raciocínio. -->

## Rotas

| Método | Rota | Autenticação | O que faz |
|---|---|---|---|
| | | | |

## Integrações externas

<!-- MODELO: cada serviço de fora, o que acontece quando ele cai e qual código HTTP o usuário
recebe (503). -->

## Variáveis de ambiente

Os nomes estão no [`.env.example`](../.env.example). Variável obrigatória faltando derruba o
boot, com o nome dela no log.

## Onde o projeto roda

| | Local | Servidor |
|---|---|---|
| **Para quê** | Desenvolver e avaliar | Versão publicada |
| **Compose** | O `docker-compose.yml` deste repositório | O do repositório privado `infra` |
| **Portas** | Só o ponto de entrada publica porta | Nenhuma: o Caddy alcança pela rede interna |
| **Variáveis** | `.env` local, ou valores de desenvolvimento no compose | O `.env` do servidor |

<!-- MODELO: complete com os containers que sobem e a porta publicada localmente. Projeto que
só roda na VPS: apague a coluna Local. -->

**Deploy:** com o deploy ligado, o push na `main` dispara o `.github/workflows/deploy.yml`,
que atualiza o código no servidor, reconstrói a imagem e recria o container `__SLUG__`.

<!-- MODELO: enquanto o deploy estiver desligado, troque o parágrafo acima por "Deploy
desligado: o projeto ainda não roda no servidor." -->
