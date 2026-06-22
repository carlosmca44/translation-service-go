# Changelog

Todos los cambios notables en este proyecto se documentarán aquí.

El formato está basado en [Keep a Changelog](https://keepachangelog.com/es/1.1.0/),
y este proyecto adhiere a [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Añadido

- **`AGENTS.md`**: Directrices para agentes de IA con metodología de trabajo, convenciones de código, requisitos de tests y procedimientos para tareas comunes.

## [1.0.0] — 2026-06-19

### ✅ Proyecto Inicial — MVP + Multi-Proveedor + Hardening + Multi-Instancia

#### Fase 1: MVP (Completa)

##### Añadido
- **Estructura del proyecto**: `cmd/service/main.go`, paquetes `internal/config`, `internal/translator`, `internal/ai`, `internal/handler`, `internal/server`
- **Configuración** (`internal/config/config.go`):
  - Lectura de todas las variables de entorno (`PORT`, `HOST`, `PROVIDER`, `MODEL`, `API_KEY`, `BASE_URL`, `TIMEOUT`, `LOG_LEVEL`, `LOG_FORMAT`, `RATE_LIMIT_RPS`)
  - Validación de configuración con errores claros
  - Valores por defecto para cada proveedor
  - Sanitización de API key en logs
- **Algoritmo flatten** (`internal/translator/flatten.go`):
  - Aplana JSON anidado usando dot notation
  - Preserva valores no-string (números, booleanos, null, arrays)
  - Implementación equivalente al `01-flatten.js` del workflow n8n
- **Algoritmo unflatten** (`internal/translator/unflatten.go`):
  - Reconstruye JSON jerárquico desde claves planas
  - Ignora clave especial `target_language`
  - Implementación equivalente al `04-unflatten.js` del workflow n8n
- **Parseo de respuesta LLM** (`internal/translator/parse.go`):
  - Limpieza de bloques markdown (` ```json `, ` ``` `)
  - Parseo JSON robusto
  - Implementación equivalente al `03-parse-respuesta.js` del workflow n8n
- **Orquestador** (`internal/translator/translator.go`):
  - Pipeline completo: validar → flatten → llamar AI → parsear → unflatten → formatear
  - Traducción en paralelo para múltiples idiomas destino (goroutines + WaitGroup)
  - System prompt idéntico al del workflow n8n
  - Formato de respuesta estándar con `success`, `errorCode`, `message`, `data`
- **Proveedor OpenRouter** (`internal/ai/openrouter.go`):
  - API ChatML compatible con OpenAI
  - Endpoint: `{BASE_URL}/v1/chat/completions`
  - Modelo default: `tencent/hy3-preview:free`
  - Timeout configurable, manejo de errores HTTP
- **Handler de traducción** (`internal/handler/translate.go`):
  - `POST /webhook/translate` con validación de Content-Type y body
  - Respuestas siempre HTTP 200 con flag `success` en body
- **Handler de health check** (`internal/handler/health.go`):
  - `GET /healthz` con status, version, provider, model
- **Servidor HTTP** (`internal/server/server.go`):
  - Configuración de timeouts (Read: 15s, Write: 120s, Idle: 60s)
  - Graceful shutdown con captura de SIGTERM/SIGINT
  - Timeout de shutdown: 30s
- **Dockerfile**: Multi-stage build (golang:1.22-alpine → distroless/static-debian12)
  - Compilación estática (CGO_ENABLED=0)
  - Stripped symbols (-ldflags="-s -w")
  - Usuario no-root
  - Tamaño estimado: ~12 MB
- **docker-compose.yml**: Single-instance con healthcheck

##### Tests Añadidos
- `internal/translator/flatten_test.go` — 8 tests (vacío, 1 nivel, anidados, valores mixtos, arrays)
- `internal/translator/unflatten_test.go` — 6 tests (vacío, dot notation, ignore target_language, full structure)
- `internal/translator/parse_test.go` — 9 tests (JSON limpio, markdown, inválido, vacío)
- `internal/translator/translator_test.go` — 13 tests (single, multiple languages, errores, concurrencia, formato)
- `internal/config/config_test.go` — 12 tests (defaults, custom, validación, sanitización)
- `internal/ai/openrouter_test.go` — 8 tests (success, auth error, rate limit, timeout, empty choices)
- `internal/handler/translate_test.go` — 7 tests (success, invalid method, empty body, invalid JSON)
- `internal/handler/health_test.go` — 7 tests (success, content type, invalid method, version, provider, model)

#### Fase 2: Multi-Proveedor (Completa)

##### Añadido
- **Interface AIProvider** (`internal/ai/provider.go`):
  - Métodos: `Translate()`, `Name()`, `Model()`
  - Registry pattern con `Register()` y `NewProvider()`
  - Soporte para fábricas de proveedores
- **Registry** (`internal/ai/registry.go`):
  - Auto-registro de proveedores via `init()`
  - Proveedores registrados: openrouter, openai, anthropic
- **Proveedor OpenAI** (`internal/ai/openai.go`):
  - API ChatML
  - Modelo default: `gpt-4o-mini`
  - Endpoint: `{BASE_URL}/chat/completions`
- **Proveedor Anthropic** (`internal/ai/anthropic.go`):
  - API Messages (formato Anthropic)
  - Modelo default: `claude-3-haiku-20240307`
  - Headers: `x-api-key`, `anthropic-version`
  - Campo `system` separado, `max_tokens` obligatorio
- **Actualización de config**: Validación de proveedores soportados, URLs base por defecto

##### Tests Añadidos
- `internal/ai/openai_test.go` — 10 tests (success, auth error, rate limit, timeout, empty choices, base URL)
- `internal/ai/anthropic_test.go` — 9 tests (success, auth error, rate limit, timeout, empty content)
- `internal/ai/registry_test.go` — 6 tests (cada provider, unknown, interface check, duplicates)

#### Fase 3: Hardening (Completa)

##### Añadido
- **Rate Limiter** (`internal/server/ratelimit.go`):
  - Algoritmo token bucket
  - Thread-safe (mutex)
  - Configurable via `RATE_LIMIT_RPS` (0 = desactivado)
  - Refill de tokens basado en tiempo
- **Middleware** (`internal/server/middleware.go`):
  - Request ID (UUID v4, propagado desde header `X-Request-ID`)
  - Logging estructurado de requests (método, path, status, duración, request_id)
  - Recovery de panics con log
  - Rate limiting middleware (HTTP 429 con body JSON)
  - ResponseWriter wrapper para capturar status code
- **Logging estructurado** (usando `log/slog`):
  - Formato JSON (default) y text
  - Niveles: debug, info, warn, error
  - Campos: timestamp, level, message, component, request_id
  - Eventos loggeados: inicio, requests, llamadas AI, errores, shutdown, rate limit

##### Tests Añadidos
- `internal/server/ratelimit_test.go` — 9 tests (disabled, allowed, denied, refill, concurrent, max tokens)
- `internal/server/middleware_test.go` — 8 tests (request ID generated, propagated, from client, unique, recovery)
- `internal/server/logger_test.go` — 6 tests (JSON format, text format, levels debug/info/error, structured fields)
- `internal/server/server_test.go` — 4 tests (New, addr, timeouts, parseLogLevel)

#### Fase 4: Multi-Instancia (Completa)

##### Añadido
- `deploy/docker-compose.multi.yml`: 3 réplicas + NGINX load balancer
- `deploy/nginx.conf`: Round-robin, health checks, timeouts
- `docs/deployment-multi-instance.md`:
  - Docker Compose multi-instance
  - Docker Swarm
  - Kubernetes (deployment.yaml, service.yaml, ingress.yaml)
  - Cloud: AWS ECS, Google Cloud Run, Azure Container Apps
  - Health check configuration para cada plataforma
  - Environment variables reference
  - Verificación de multi-instancia y failover

#### Fase 5: Validación (Parcial)

##### Añadido
- `docs/validation-report.md`: Reporte con objetivos, métricas, y resultados esperados
- `scripts/benchmark.lua`: Script para pruebas de carga con wrk
- `scripts/test-statelessness.sh`: Pruebas de concurrencia y statelessness
- `scripts/compare-with-n8n.sh`: Comparación estructural con n8n

##### Validaciones Realizadas (Workers `pi`)
- Validación de estructura del proyecto (15 test files, 131 tests)
- Validación de Docker/deploy (multi-stage, healthchecks, NGINX)
- Validación de prompts y formato de respuesta contra archivos de referencia (6/6 checks)

##### Pendiente
- Compilación (`go build ./...`)
- Tests con race detection (`go test -race ./...`)
- Verificación de cobertura (`go test -cover ./...`)
- Construcción de imagen Docker
- Pruebas end-to-end
- Pruebas de carga

### Documentación

##### Añadido
- `README.md`: Descripción general, stack, arquitectura, uso, API reference
- `docs/validation-report.md`: Reporte de validación con métricas y objetivos
- `docs/deployment-multi-instance.md`: Guía de despliegue multi-instancia
- `docs/estado-del-proyecto.md`: Estado actual para continuar desarrollo
- `CHANGELOG.md`: Este archivo
- `.env.example`: Template de variables de entorno
- `.gitignore`: Exclusiones estándar para Go + Docker + IDE

### Infraestructura

##### Añadido
- Repositorio git inicializado con commit inicial
- `go.mod` y `go.sum` con dependencias correctas
- `Dockerfile` multi-stage (distroless)
- `docker-compose.yml` single-instance
- `deploy/docker-compose.multi.yml` (3 réplicas + NGINX LB)
- `deploy/nginx.conf` configuración de load balancer

### Problemas Conocidos

- **Go no instalado**: El entorno de desarrollo (Windows + Git Bash) no tiene Go en PATH. Los intentos de instalación fallan por firewall corporativo (CDN de Google bloqueado). Solución: instalar Go en WSL Ubuntu (repositorios de Ubuntu accesibles) o instalar Docker y usar contenedor.
- **Red corporativa**: Los CDN de Google (go.dev, dl.google.com) están bloqueados. Funcionan: GitHub, Ubuntu archives, Go module proxy.
- **Docker no instalado**: No está disponible en PATH. Se puede instalar en WSL o usar Docker Desktop.

### Notas Técnicas

- Go 1.22+ requerido por uso de `http.ServeMux` con pattern matching y `log/slog`
- Dependencias mínimas: `google/uuid` y `stretchr/testify`
- Sin dependencias externas de infraestructura (no PostgreSQL, no Redis)
- Contrato API: siempre HTTP 200 con flag `success` en body (compatible con n8n)
- Las URLs de los archivos de referencia en los planes son relativas al CWD original del proyecto
