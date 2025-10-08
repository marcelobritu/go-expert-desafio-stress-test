# Build stage
FROM golang:1.25.1-alpine AS builder

# Instalar dependências necessárias
RUN apk add --no-cache git

# Definir diretório de trabalho
WORKDIR /app

# Copiar arquivos de dependências
COPY go.mod ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stress-test .

# Runtime stage
FROM alpine:latest

# Instalar ca-certificates para requisições HTTPS
RUN apk --no-cache add ca-certificates

# Criar usuário não-root
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Definir diretório de trabalho
WORKDIR /app

# Copiar o binário da aplicação
COPY --from=builder /app/stress-test .

# Mudar para usuário não-root
USER appuser

# Comando padrão
ENTRYPOINT ["./stress-test"]
