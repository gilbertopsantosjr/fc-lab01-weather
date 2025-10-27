# Weather Service - FullCycle Go Lab

Sistema em Go que recebe um CEP, identifica a cidade e retorna o clima atual em Celsius, Fahrenheit e Kelvin.

URL: https://fc-lab-01-weather-986073909697.us-central1.run.app/weather?cep=01310100

## Requisitos

- Go 1.21 ou superior
- Docker e Docker Compose
- Chave de API do WeatherAPI: https://www.weatherapi.com/

## Como executar

### 1. Configurar a API Key

Obtenha sua chave de API em https://www.weatherapi.com/

Defina a variável de ambiente:

```bash
export WEATHER_API_KEY="sua-chave-aqui"
```

### 2. Executar com Docker Compose

```bash
WEATHER_API_KEY="sua-chave-aqui" docker-compose up --build
```

O serviço estará disponível em `http://localhost:8080`

### 3. Executar localmente (usando Makefile)

```bash
# Ver todas as opções disponíveis
make help

# Executar
make run

# Ou executar manualmente
go run main.go
```

## Endpoints

### GET /weather

Retorna a temperatura atual baseada no CEP fornecido.

**Parâmetros:**

- `cep`: CEP brasileiro (8 dígitos)

**Exemplo de requisição:**

```bash
curl "http://localhost:8080/weather?cep=01310100"
```

**Resposta de sucesso (200):**

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

**Resposta para CEP inválido (422):**

```
invalid zipcode
```

**Resposta para CEP não encontrado (404):**

```
can not find zipcode
```

## Executar testes

```bash
# Executar testes de validação e conversão (não requer API key)
go test -v ./...

# Executar testes completos incluindo integração (requer API key)
export WEATHER_API_KEY="sua-chave-aqui"
go test -v ./...

# Executar testes com cobertura
go test -v -cover ./...

# Executar testes e ver cobertura detalhada
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**Nota:** Os testes de validação de CEP e conversão de temperatura não requerem a API key e podem ser executados localmente. Os testes de integração que fazem chamadas reais às APIs externas requerem a WEATHER_API_KEY.

## Deploy no Google Cloud Run

### 1. Autenticar no GCP

```bash
gcloud auth login
```

### 2. Configurar o projeto

```bash
gcloud config set project fullcycle-gilberto
```

### 3. Construir e fazer push da imagem

```bash
# Construir a imagem
docker build -t gcr.io/fullcycle-gilberto/fc-lab-01-weather .

# Fazer push da imagem
docker push gcr.io/fullcycle-gilberto/fc-lab-01-weather
```

### 4. Deploy no Cloud Run

```bash
gcloud run deploy fc-lab-01-weather \
  --image gcr.io/fullcycle-gilberto/fc-lab-01-weather \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars WEATHER_API_KEY="sua-chave-aqui"
```

## Estrutura do Projeto

```
.
├── main.go                           # Ponto de entrada da aplicação
├── internal/
│   ├── handlers/                     # Handlers HTTP
│   │   ├── weather_handler.go
│   │   └── weather_handler_test.go
│   └── services/                     # Lógica de negócio
│       ├── weather_service.go
│       └── weather_service_test.go
├── Dockerfile                        # Imagem Docker
├── docker-compose.yml               # Docker Compose
├── go.mod                           # Dependências Go
└── README.md                        # Documentação
```

## Validação de CEP

O sistema aceita CEPs nos seguintes formatos:

- Com hífen: `01310-100`
- Com espaços: `01310 100`
- Sem formatação: `01310100`

Todos são normalizados internamente para validação.

## Conversão de Temperaturas

- **Celsius para Fahrenheit**: `F = C × 1.8 + 32`
- **Celsius para Kelvin**: `K = C + 273`

## APIs Utilizadas

- **ViaCEP**: https://viacep.com.br/ - Busca informações de localização a partir do CEP
- **WeatherAPI**: https://www.weatherapi.com/ - Obtém dados meteorológicos

## Status HTTP

| Código | Descrição                                        |
| ------ | ------------------------------------------------ |
| 200    | Sucesso - CEP encontrado e temperatura retornada |
| 404    | CEP não encontrado na base de dados do ViaCEP    |
| 422    | CEP em formato inválido (não possui 8 dígitos)   |
| 500    | Erro interno do servidor                         |
