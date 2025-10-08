# Sistema CLI de Teste de Carga em Go

Um sistema CLI desenvolvido em Go para realizar testes de carga em serviços web, com suporte a concorrência configurável e relatórios detalhados.

## Características

- ✅ Interface CLI simples com flags
- ✅ Suporte a requisições HTTP/HTTPS
- ✅ Controle de concorrência configurável
- ✅ Coleta de estatísticas detalhadas
- ✅ Relatório completo com métricas
- ✅ Containerização com Docker
- ✅ Tratamento de erros de conexão

## Uso

### Execução Local

```bash
# Compilar o projeto
go build -o stress-test .

# Executar teste de carga
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Parâmetros

- `--url`: URL do serviço a ser testado (obrigatório)
- `--requests`: Número total de requests (obrigatório)
- `--concurrency`: Número de chamadas simultâneas (obrigatório)

### Execução com Docker

```bash
# Build da imagem
docker build -t stress-test .

# Executar teste
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplo de Saída

```
Iniciando teste de carga...
URL: http://google.com
Total de requests: 1000
Concorrência: 10
----------------------------------------

----------------------------------------
RELATÓRIO DO TESTE DE CARGA
----------------------------------------
Tempo total de execução: 2.345s
Total de requests realizados: 1000
Requests com status 200: 995
Taxa de sucesso: 99.50%

Distribuição de códigos de status HTTP:
  200: 995
  301: 5

Requests por segundo: 426.44
----------------------------------------
```

## Arquitetura

O sistema utiliza:

- **Workers**: Goroutines que executam as requisições HTTP
- **Channel**: Para distribuir requests entre os workers
- **Mutex**: Para sincronização thread-safe das estatísticas
- **HTTP Client**: Com timeout configurável para as requisições

## Tratamento de Erros

- Erros de conexão são registrados como status 0
- Timeout de 30 segundos por requisição
- Validação de parâmetros obrigatórios
- Contexto para cancelamento graceful

## Build e Deploy

### Desenvolvimento

```bash
go mod tidy
go run main.go --url=http://example.com --requests=100 --concurrency=5
```

### Produção

```bash
# Build otimizado
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stress-test .

# Ou usar Docker
docker build -t stress-test .
```

## Requisitos

- Go 1.25.1 ou superior
- Docker (opcional, para containerização)
