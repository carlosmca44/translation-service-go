# Translation Service (Go)

Reemplazo ligero y stateless para el workflow de traducción i18n de n8n.

## Stack

- **Lenguaje:** Go 1.22+
- **HTTP Router:** net/http (stdlib, Go 1.22+ ServeMux)
- **Logging:** log/slog (stdlib, JSON nativo)
- **Contenedor:** Multi-stage build → distroless (~12 MB)
- **Dependencias externas:** Ninguna (sin PostgreSQL, sin Redis)

## Arquitectura

```
cmd/service/main.go          → Punto de entrada
internal/
├── config/config.go         → Configuración por env vars
├── translator/
│   ├── flatten.go           → Aplanar JSON anidado (dot notation)
│   ├── unflatten.go         → Reconstruir JSON jerárquico
│   ├── parse.go             → Parsear respuesta del LLM
│   └── translator.go        → Orquestación del pipeline
├── ai/
│   ├── provider.go          → Interface AIProvider
│   ├── registry.go          → Registro de proveedores
│   ├── openrouter.go        → OpenRouter API
│   ├── openai.go            → OpenAI API
│   └── anthropic.go         → Anthropic Claude API
├── handler/
│   ├── translate.go         → POST /webhook/translate
│   └── health.go            → GET /healthz
└── server/
    ├── server.go            → Servidor HTTP + graceful shutdown
    ├── middleware.go         → Request ID, logging, recovery, rate limit
    └── ratelimit.go         → Token bucket rate limiter
```

## Uso rápido

```bash
# Variables de entorno
export API_KEY=sk-your-key-here
export PROVIDER=openrouter

# Ejecutar
go run ./cmd/service

# Probar health check
curl http://localhost:5678/healthz

# Probar traducción
curl -X POST http://localhost:5678/webhook/translate \
  -H "Content-Type: application/json" \
  -d '{
    "input_data": {"greeting": "Hola"},
    "input_language": "es",
    "target_languages": ["en", "fr"]
  }'
```

## Docker

```bash
# Build
docker build -t translation-service .

# Single instance
docker compose up -d

# Multi-instance (3 réplicas + NGINX LB)
docker compose -f deploy/docker-compose.multi.yml up -d
```

## Variables de entorno

| Variable | Default | Descripción |
|----------|---------|-------------|
| `PROVIDER` | `openrouter` | Proveedor: openrouter, openai, anthropic |
| `MODEL` | (por proveedor) | Modelo del LLM |
| `API_KEY` | **Requerido** | API key del proveedor |
| `BASE_URL` | (por proveedor) | URL base de la API |
| `TIMEOUT` | `60s` | Timeout por llamada al LLM |
| `PORT` | `5678` | Puerto del servidor |
| `HOST` | `0.0.0.0` | Interfaz de red |
| `LOG_LEVEL` | `info` | Nivel de log |
| `LOG_FORMAT` | `json` | Formato de log |
| `RATE_LIMIT_RPS` | `0` | Rate limit por instancia |

## API

### POST /webhook/translate

**Request:**
```json
{
  "input_data": {"login": {"title": "Iniciar sesión"}},
  "input_language": "es",
  "target_languages": ["en", "fr"]
}
```

**Response (200):**
```json
{
  "success": true,
  "errorCode": null,
  "message": "Success",
  "data": [
    {"language": "en", "output_data": {"login": {"title": "Log in"}}}
  ]
}
```

### GET /healthz

**Response (200):**
```json
{
  "status": "ok",
  "version": "1.0.0",
  "provider": "openrouter",
  "model": "tencent/hy3-preview:free"
}
```

## Tests

```bash
# Todos los tests
go test -count=1 ./...

# Con race detection
go test -race ./...

# Cobertura
go test -cover ./...
go tool cover -func=coverage.out
```
