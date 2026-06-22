# Directrices para Agentes de IA — Translation Service Go

> **Propósito**: Este documento define la metodología, las convenciones y el flujo de trabajo que debe seguir todo agente de IA al realizar modificaciones, correcciones, actualizaciones o implementar nuevas funcionalidades en el proyecto. El objetivo es mantener consistencia, calidad y trazabilidad en todas las intervenciones.

---

## 1. — Visión General del Proyecto

**Translation Service Go** es un servicio HTTP liviano, stateless y multi-proveedor que reemplaza el workflow de traducción i18n de n8n. Está escrito en Go 1.22+ sin dependencias externas de infraestructura (no PostgreSQL, no Redis).

| Atributo | Valor |
|----------|-------|
| **Lenguaje** | Go 1.22+ |
| **Router** | `net/http` (stdlib, Go 1.22+ ServeMux) |
| **Logging** | `log/slog` (stdlib) |
| **Tests** | `testing` + `stretchr/testify` |
| **IDs** | `google/uuid` v1.6.0 |
| **Contenedor** | Multi-stage build → distroless (~12 MB) |
| **Contrato API** | Siempre HTTP 200 con flag `success` en body |

---

## 2. — Metodología de Trabajo (Siempre en Este Orden)

Cada intervención de un agente debe seguir estos pasos de manera secuencial y disciplinada:

### Paso 1 — Leer y Entender el Contexto

Antes de escribir cualquier código:

1. **Leer `README.md`** — entender el stack, la arquitectura y el uso del proyecto.
2. **Leer `CHANGELOG.md`** — conocer el historial de cambios y la versión actual.
3. **Leer `docs/estado-del-proyecto.md`** — conocer el estado actual, problemas conocidos y tareas pendientes.
4. **Leer `docs/validation-report.md`** — conocer las validaciones realizadas y las métricas objetivo.
5. **Leer `go.mod`** — conocer las dependencias del proyecto.
6. **Leer este archivo (`agents.md`)** — recordar la metodología y convenciones.

### Paso 2 — Analizar el Código Existente

Antes de modificar un archivo:

1. Leer el archivo completo (`read` tool) para entender su estructura actual.
2. Si el cambio afecta a varios archivos, leer todos los involucrados.
3. Identificar tests existentes para el componente (`*_test.go`).
4. Si existe una interfaz o contrato, leerlo primero (`provider.go`, `translator.go`, etc.).

### Paso 3 — Planificar el Cambio

1. **Definir el alcance**: ¿Qué archivos hay que modificar? ¿Qué archivos hay que crear?
2. **Verificar consistencia**: El cambio debe ser coherente con la arquitectura existente (ver sección 3).
3. **Considerar tests**: Todo cambio debe incluir o actualizar tests.
4. **Considerar documentación**: Todo cambio que afecte la API, configuración o comportamiento debe actualizar `README.md` y `CHANGELOG.md`.
5. **Solicitar confirmación**: Antes de proceder, presentar el plan al usuario con la lista de archivos a modificar/crear y el resumen del cambio. Esperar confirmación explícita.

### Paso 4 — Implementar el Cambio

1. **Realizar los cambios** siguiendo las convenciones del proyecto (sección 3).
2. **Un cambio por commit lógico**: No mezclar correcciones de estilo con cambios funcionales.
3. **Escribir o actualizar tests** para el nuevo código (ver sección 4).
4. **Actualizar documentación** si corresponde (`README.md`, `CHANGELOG.md`, `docs/`).

### Paso 5 — Validar

Después de cada cambio:

1. **Verificar compilación** con `go build ./...`
2. **Ejecutar `go vet ./...`** — detectar errores comunes.
3. **Ejecutar tests** con `go test -count=1 ./...`
4. **Ejecutar con race detector** `go test -race ./...` — asegurar 0 data races.
5. **Verificar cobertura** con `go test -cover -coverprofile=coverage.out ./...` y luego `go tool cover -func=coverage.out` — objetivo ≥ 85%.

> **Excepción**: Si Go no está instalado en el entorno, documentar la limitación y usar `go vet` y `go build` simulados o verificar la corrección sintáctica mediante revisión estática del código.

### Paso 6 — Documentar el Cambio

1. **Actualizar `CHANGELOG.md`** siguiendo el formato Keep a Changelog / Semantic Versioning.
   - Agregar entrada bajo la versión correspondiente o bajo `[Unreleased]`.
   - Usar las secciones: `### Añadido`, `### Cambiado`, `### Corregido`, `### Eliminado`.
2. **Actualizar `README.md`** si el cambio afecta la API, configuración o uso.
3. **Actualizar `docs/`** si corresponde.

### Paso 7 — Reportar

Al finalizar, presentar un resumen estructurado que incluya:

- **Archivos modificados** (ruta y resumen del cambio).
- **Archivos creados** (si los hay).
- **Tests ejecutados** y su resultado.
- **Cobertura** (si se pudo medir).
- **Problemas encontrados** (si los hay).
- **Próximos pasos sugeridos** (si corresponde).

---

## 3. — Convenciones de Código

### 3.1 — Estilo Go

- Seguir las convenciones estándar de Go (`gofmt`, `go vet`).
- Usar nombres descriptivos pero concisos.
- Respetar el principio de **accept interfaces, return structs**.
- Usar `error` como tipo de retorno para errores, no panic.
- Comentar las funciones exportadas (`// Name does X...`).
- No usar dependencias externas innecesarias. El proyecto solo usa `google/uuid` y `stretchr/testify`.

### 3.2 — Arquitectura de Paquetes

```
cmd/service/main.go          → Punto de entrada (slim, solo bootstrap)
internal/
├── config/config.go         → Config (env vars, defaults, validación)
├── translator/              → Pipeline de traducción
│   ├── flatten.go           → JSON anidado → dot notation plana
│   ├── unflatten.go         → Dot notation plana → JSON jerárquico
│   ├── parse.go             → Parsear respuesta del LLM (limpiar markdown)
│   └── translator.go        → Orquestador del pipeline
├── ai/                      → Proveedores de IA
│   ├── provider.go          → Interface AIProvider
│   ├── registry.go          → Registry pattern + fábricas
│   ├── openrouter.go        → OpenRouter API
│   ├── openai.go            → OpenAI API
│   └── anthropic.go         → Anthropic Claude API
├── handler/                 → HTTP handlers
│   ├── translate.go         → POST /webhook/translate
│   └── health.go            → GET /healthz
└── server/                  → Servidor HTTP
    ├── server.go            → Servidor + graceful shutdown
    ├── middleware.go         → Request ID, logging, recovery, rate limit
    └── ratelimit.go         → Token bucket rate limiter
```

### 3.3 — Reglas para Modificaciones

1. **No romper el contrato API**: Siempre HTTP 200 con `{"success": bool, ...}`.
2. **No agregar dependencias externas sin justificación**: Cada dependencia debe ser evaluada y aprobada.
3. **No cambiar firmas de interfaces existentes sin actualizar todos los implementadores y tests**.
4. **No mezclar responsabilidades**: Cada paquete tiene una responsabilidad clara.
5. **Preservar la statelessness**: El servicio no debe mantener estado en memoria entre requests.
6. **Thread-safety**: Todo componente compartido debe ser thread-safe (mutex, channels, etc.).

### 3.4 — Convenciones de Nomenclatura

- **Archivos**: `snake_case.go` (convención Go).
- **Tests**: `*_test.go` junto al archivo que testea.
- **Funciones exportadas**: `PascalCase`.
- **Funciones no exportadas**: `camelCase`.
- **Constantes**: `PascalCase`.
- **Variables de entorno**: `UPPER_SNAKE_CASE`.
- **Tags JSON**: `snake_case`.

### 3.5 — Manejo de Errores

- Errores del LLM/proveedor: el `translator` captura el error y devuelve `success: false` con mensaje legible.
- Errores de validación de input: el handler devuelve `success: false` con `errorCode` y `message`.
- Errores internos (timeout, parseo): se loggean con `slog.Error` y se devuelven como `success: false`.
- No exponer detalles internos del error al cliente (sanitizar mensajes).

---

## 4. — Tests

### 4.1 — Obligatoriedad

- **Todo código nuevo debe incluir tests.**
- **Todo cambio en código existente debe actualizar los tests correspondientes.**
- **Mantener cobertura ≥ 85%** en cada paquete.

### 4.2 — Estilo de Tests

- Usar `testing` + `stretchr/testify` (`assert`, `require`).
- Usar `httptest` para tests de handlers HTTP (no servidores reales).
- Usar `http.HandlerFunc` y responses simulados para tests de proveedores AI.
- Tests deben ser deterministas (no depender de la hora, red, o estado global).
- Usar `t.Parallel()` para tests que sean seguros en paralelo.
- Usar `t.Run("subtest name", ...)` para agrupar casos relacionados.
- Nombrar subtests descriptivamente (ej: "empty input", "nested json", "auth error").

### 4.3 — Cobertura Mínima por Paquete

| Paquete | Cobertura Mínima |
|---------|-----------------|
| `internal/translator/` | ≥ 95% |
| `internal/config/` | ≥ 90% |
| `internal/ai/` | ≥ 85% |
| `internal/handler/` | ≥ 85% |
| `internal/server/` | ≥ 85% |

### 4.4 — Ejecución de Tests

```bash
# Todos los tests
go test -count=1 ./...

# Con race detection
go test -race ./...

# Cobertura
go test -cover -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

---

## 5. — Control de Versiones (Git)

### 5.1 — Commits

- **Mensajes en español o inglés** (elegir uno y mantenerlo en el proyecto; actualmente español).
- Usar prefijos semánticos:
  - `feat:` — nueva funcionalidad
  - `fix:` — corrección de bug
  - `test:` — añadir o actualizar tests
  - `docs:` — documentación
  - `refactor:` — refactorización de código
  - `chore:` — tareas de mantenimiento
  - `perf:` — mejora de rendimiento
- Ejemplo: `feat: add DeepSeek provider` o `fix: panic on empty target_languages`

### 5.2 — Flujo

- Trabajar directamente sobre `main` (proyecto pequeño, equipo pequeño).
- Si se implementan cambios grandes, considerar una rama feature (`feat/nombre-breve`).

---

## 6. — Tareas Comunes y Cómo Abordarlas

### 6.1 — Agregar un Nuevo Proveedor de IA

1. Leer `internal/ai/provider.go` (interface `AIProvider`).
2. Leer `internal/ai/registry.go` (cómo se registran los proveedores).
3. Leer un proveedor existente como referencia (ej: `internal/ai/openai.go`).
4. Crear `internal/ai/<nombre>.go`:
   - Implementar la interfaz `AIProvider` (`Translate`, `Name`, `Model`).
   - Registrar via `init()` y `registry.Register(...)`.
   - Usar `factory` pattern como los proveedores existentes.
5. Crear `internal/ai/<nombre>_test.go`:
   - Testear: success, auth error, rate limit, timeout, empty response.
6. Actualizar `internal/config/config.go`:
   - Agregar URL base default si aplica.
   - Agregar modelo default si aplica.
7. Actualizar `docs/estado-del-proyecto.md` si es relevante.
8. Agregar entrada en `CHANGELOG.md`.

### 6.2 — Agregar un Nuevo Endpoint HTTP

1. Leer `internal/handler/translate.go` como referencia.
2. Crear `internal/handler/<nombre>.go`:
   - Función que retorna `http.HandlerFunc`.
   - Validar método HTTP, Content-Type, body.
   - Responder siempre con el formato `{"success": bool, ...}`.
3. Crear `internal/handler/<nombre>_test.go`:
   - Testear: success, método inválido, body vacío, JSON inválido.
4. Registrar la ruta en `cmd/service/main.go` o en `internal/server/server.go` en `setupRoutes()`.
5. Agregar documentación en `README.md` (sección API).
6. Agregar entrada en `CHANGELOG.md`.

### 6.3 — Modificar el Pipeline de Traducción

1. Identificar qué etapa del pipeline cambia (`flatten`, `translate` (LLM call), `parse`, `unflatten`).
2. Modificar el archivo correspondiente en `internal/translator/`.
3. Si cambia el system prompt, actualizar `internal/translator/translator.go`.
4. Si cambia el formato de respuesta, actualizar `internal/translator/translator.go`.
5. Actualizar tests existentes y agregar nuevos casos que cubran el cambio.
6. Verificar que el contrato API no se rompe (el formato externo debe mantenerse).

### 6.4 — Modificar la Configuración

1. No usar `os.Getenv` directo en otros paquetes. Siempre pasar la configuración desde `internal/config/config.go`.
2. Actualizar `internal/config/config.go`:
   - Agregar el nuevo campo a `Config`.
   - Agregar la variable de entorno en `loadFromEnv()`.
   - Agregar validación en `Validate()` si es requerido.
   - Agregar valor por defecto si aplica.
3. Actualizar `.env.example`.
4. Actualizar `README.md` (tabla de variables de entorno).
5. Pasar el nuevo campo donde sea necesario desde `cmd/service/main.go`.

### 6.5 — Corregir un Bug

1. Reproducir el bug identificando el comportamiento esperado vs actual.
2. Leer el código fuente del componente involucrado.
3. Identificar la causa raíz.
4. Realizar la corrección mínima necesaria.
5. Agregar un test que cubra el escenario del bug (para evitar regresiones).
6. Ejecutar todos los tests para asegurar que no se rompe nada.
7. Agregar entrada en `CHANGELOG.md` bajo `### Corregido`.

---

## 7. — Trazabilidad y Registro

### 7.1 — Archivos de Log

El proyecto usa archivos de log planos en `logs/` para registrar la actividad de los agentes:

- `logs/tarea_<nombre>.log` — detalle de la tarea ejecutada.
- `.tarea_<nombre>.completed` — archivo marcador vacío que indica que una tarea se completó.

Cuando un agente ejecuta una tarea significativa:

1. Crear un archivo de log en `logs/` con nombre descriptivo.
2. Incluir: fecha, objetivo, archivos modificados, resultados de validación.
3. Crear el marcador `.tarea_<nombre>.completed` al finalizar exitosamente.

### 7.2 — Resumen al Finalizar

Cada intervención debe concluir con un bloque estructurado como este:

```markdown
## Resumen de Intervención

**Agente**: [nombre del skill o rol]
**Fecha**: YYYY-MM-DD HH:mm
**Objetivo**: [descripción breve]

### Archivos Modificados
- `ruta/al/archivo.go` — [qué se cambió]

### Archivos Creados
- `ruta/al/nuevo/archivo.go` — [qué hace]

### Tests
- `go test ./...` — ✅ [N] tests pasaron, [0] fallaron
- `go vet ./...` — ✅ Sin errores
- Race detector — ✅ 0 data races
- Cobertura — ✅ [XX]%

### Problemas Encontrados
- [ninguno / descripción]

### Próximos Pasos
- [sugerencias para el próximo agente]
```

---

## 8. — Consideraciones del Entorno

### 8.1 — Limitaciones Conocidas

- **Go puede no estar instalado** en el entorno Windows (firewall corporativo bloquea CDN de Google).
  - **Workaround**: Instalar Go en WSL Ubuntu (`sudo apt-get install golang-1.22-go`).
  - **Alternativa**: Usar contenedor Docker para compilar y testear.
  - Si no es posible compilar, verificar el código mediante revisión estática.

- **Docker puede no estar disponible**.
  - Verificar con `docker --version` o `docker info`.
  - Si no está disponible, documentar la limitación.

- **No hay API keys reales** para los proveedores.
  - Los tests usan `httptest.NewServer` para simular respuestas.
  - No intentar llamadas reales a APIs sin API key configurada.

### 8.2 — Verificaciones Iniciales

Antes de comenzar cualquier intervención, el agente debe verificar:

```bash
# ¿Go está disponible?
go version

# ¿Docker está disponible?
docker --version

# ¿Se pueden ejecutar tests?
go test -count=1 ./...
```

Si alguna verificación falla, documentarlo y ajustar el alcance de la intervención.

---

## 9. — Resumen Rápido (Checklist Pre-Intervención)

- [ ] Leí `README.md`, `CHANGELOG.md`, `docs/estado-del-proyecto.md`, y `agents.md`
- [ ] Entiendo la arquitectura del proyecto
- [ ] Sé qué archivos necesito modificar/crear
- [ ] Planifiqué los cambios y tengo confirmación del usuario (si aplica)
- [ ] Seguiré las convenciones de código (sección 3)
- [ ] Escribiré/actualizaré tests (sección 4)
- [ ] Actualizaré `CHANGELOG.md` y documentación (sección 2, paso 6)
- [ ] Validaré con `go build`, `go vet`, `go test`, race detector y cobertura (sección 2, paso 5)
- [ ] Reportaré los resultados (sección 2, paso 7)
