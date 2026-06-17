# Clima por CEP no Google Cloud Run

API em Go que recebe um CEP brasileiro, identifica a cidade via ViaCEP e retorna a temperatura atual em Celsius, Fahrenheit e Kelvin usando a **Weather API do Google Maps Platform** (via GCP).

## URL do sistema

`https://cep-gcr-941065638160.us-central1.run.app`

Exemplo de requisição:

```bash
curl https://cep-gcr-941065638160.us-central1.run.app/weather/01310100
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
- Projeto no [Google Cloud](https://console.cloud.google.com/) com billing ativo
- Chave de API do **Google Maps Platform** com Weather API e Geocoding API habilitadas

## Configurar a chave no GCP

1. Acesse [Google Cloud Console](https://console.cloud.google.com/) → selecione seu projeto
2. Vá em **APIs & Services → Library** e habilite:
   - **Weather API**
   - **Geocoding API**
3. Vá em **APIs & Services → Credentials → Create credentials → API key**
4. Copie a chave gerada para a variável `GOOGLE_MAPS_API_KEY`

## Variáveis de ambiente

| Variável | Obrigatória | Descrição |
|----------|-------------|-----------|
| `GOOGLE_MAPS_API_KEY` | Sim | Chave de API do Google Maps Platform |
| `PORT` | Não | Porta HTTP (padrão: `8080`) |
| `VIACEP_BASE_URL` | Não | Base URL do ViaCEP (padrão: `https://viacep.com.br/ws`) |
| `GOOGLE_WEATHER_BASE_URL` | Não | Base URL da Weather API (padrão: `https://weather.googleapis.com/v1`) |
| `GOOGLE_GEOCODING_BASE_URL` | Não | Base URL do Geocoding (padrão: `https://maps.googleapis.com/maps/api`) |

## Executar localmente

```bash
cp .env.example .env
# Edite .env e defina GOOGLE_MAPS_API_KEY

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
docker run --rm -p 8080:8080 -e GOOGLE_MAPS_API_KEY=sua_chave cep-gcr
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
gcloud services enable \
  run.googleapis.com \
  artifactregistry.googleapis.com \
  cloudbuild.googleapis.com \
  weather.googleapis.com \
  geocoding-backend.googleapis.com
```

3. Faça o deploy:

```bash
gcloud run deploy cep-gcr \
  --source . \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars GOOGLE_MAPS_API_KEY=sua_chave
```

4. Copie a URL retornada pelo comando e atualize a seção **URL do sistema** deste README.

## Arquitetura

```
cmd/server          -> bootstrap da aplicação
internal/domain     -> regras de negócio (CEP, temperatura)
internal/cep        -> integração ViaCEP
internal/weather    -> integração Google Weather + Geocoding
internal/service    -> orquestração
internal/handler    -> camada HTTP
internal/server     -> rotas
```

## Fórmulas de conversão

- Fahrenheit: `F = C × 1.8 + 32`
- Kelvin: `K = C + 273`
