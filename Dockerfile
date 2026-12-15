# ---- etapa 1: compilar o frontend ----
FROM node:24-alpine AS front
WORKDIR /app

# package*.json antes do código, pelo mesmo motivo do go.mod abaixo: cache da instalação.
COPY client/package.json client/package-lock.json ./
RUN npm ci

COPY client/ ./
RUN npm run build

# ---- etapa 2: compilar o Go ----
FROM golang:1.27-alpine AS builder
WORKDIR /src

# As dependências vêm antes do código: enquanto go.mod e go.sum não mudam, o Docker
# reaproveita esta camada e não baixa tudo de novo.
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
# CGO desligado gera binário estático, que roda no Alpine sem bibliotecas do C.
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server
RUN CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migrate

# ---- etapa 3: imagem final ----
FROM alpine:3.25
# Certificados copiados da etapa de build: a imagem final não precisa baixar nada.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
RUN adduser -D -H -u 10001 app
WORKDIR /app

COPY --from=builder /out/server /app/server
COPY --from=builder /out/migrate /app/migrate
COPY --from=front /app/dist /app/client/dist
COPY sql /app/sql

# O servidor serve o build do frontend desta pasta.
ENV STATIC_DIR=/app/client/dist

# Sem root: se o processo for comprometido, não manda no container.
USER app
EXPOSE 8080
CMD ["/app/server"]
