# Clima por CEP no Google Cloud Run

API em Go que recebe um CEP brasileiro, identifica a cidade via ViaCEP e retorna a temperatura atual em Celsius, Fahrenheit e Kelvin via WeatherAPI.

## URL do sistema

> Substitua pela URL do seu serviço após o deploy no Cloud Run.

`https://SEU-SERVICO-REGION-PROJECT.a.run.app`

Exemplo de requisição:

```bash
curl https://SEU-SERVICO-REGION-PROJECT.a.run.app/weather/01310100
```

Resposta de sucesso (`200 OK`):

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

## Endpoints

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/weather/{cep}` | Retorna temperaturas para o CEP informado |
| GET | `/health` | Health check |

## Erros

| Status | Condição | Mensagem |
|--------|----------|----------|
| 422 | CEP inválido | `invalid zipcode` |
| 404 | CEP não encontrado | `can not find zipcode` |

## Pré-requisitos

- Go 1.22+
- Docker
- Chave da [WeatherAPI](https://www.weatherapi.com/)

## Variáveis de ambiente

| Variável | Obrigatória | Descrição |
|----------|-------------|-----------|
| `WEATHER_API_KEY` | Sim | Chave da WeatherAPI |
| `PORT` | Não | Porta HTTP (padrão: `8080`) |
| `VIACEP_BASE_URL` | Não | Base URL do ViaCEP (padrão: `https://viacep.com.br/ws`) |
| `WEATHER_API_BASE_URL` | Não | Base URL da WeatherAPI (padrão: `https://api.weatherapi.com/v1`) |

## Executar localmente

```bash
cp .env.example .env
# Edite .env e defina WEATHER_API_KEY

export $(grep -v '^#' .env | xargs)
go run ./cmd/server
```

Teste:

```bash
curl http://localhost:8080/weather/01310100
```

## Executar testes

```bash
go test ./...
```

## Executar via Docker

Build:

```bash
docker build -t cep-gcr .
```

Run:

```bash
docker run --rm -p 8080:8080 -e WEATHER_API_KEY=sua_chave cep-gcr
```

Teste:

```bash
curl http://localhost:8080/weather/01310100
```

## Deploy no Google Cloud Run

1. Autentique-se no Google Cloud:

```bash
gcloud auth login
gcloud config set project SEU_PROJECT_ID
```

2. Habilite as APIs necessárias:

```bash
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com
```

3. Faça o deploy:

```bash
gcloud run deploy cep-gcr \
  --source . \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars WEATHER_API_KEY=sua_chave
```

4. Copie a URL retornada pelo comando e atualize a seção **URL do sistema** deste README.

## Arquitetura

```
cmd/server          -> bootstrap da aplicação
internal/domain     -> regras de negócio (CEP, temperatura)
internal/cep        -> integração ViaCEP
internal/weather    -> integração WeatherAPI
internal/service    -> orquestração
internal/handler    -> camada HTTP
internal/server     -> rotas
```

## Fórmulas de conversão

- Fahrenheit: `F = C × 1.8 + 32`
- Kelvin: `K = C + 273`
