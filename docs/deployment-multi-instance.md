# Multi-Instance Deployment Guide

## Overview

The translation service is **stateless**, meaning it can be deployed with multiple replicas behind a load balancer without any shared state (no Redis, no database, no sessions).

## Prerequisites

- Docker and Docker Compose installed
- API key for your AI provider

## 1. Docker Compose (Recommended)

### Single Instance

```bash
# Set your API key
export OPENROUTER_API_KEY=sk-your-key-here

# Start the service
docker compose up -d

# Check status
docker compose ps
docker compose logs -f
```

### Multi-Instance (3 replicas + NGINX load balancer)

```bash
# Set your API key
export OPENROUTER_API_KEY=sk-your-key-here

# Start multi-instance deployment
docker compose -f deploy/docker-compose.multi.yml up -d

# Check status
docker compose -f deploy/docker-compose.multi.yml ps

# View logs from all instances
docker compose -f deploy/docker-compose.multi.yml logs -f
```

The multi-instance setup deploys:
- 3 replicas of `translation-service` (configurable via `--scale`)
- 1 NGINX load balancer on port 5678
- All containers on the same network

### Scaling

To change the number of replicas:

```bash
docker compose -f deploy/docker-compose.multi.yml up -d --scale translation-service=5
```

## 2. Docker Swarm

```bash
# Initialize swarm (if not already)
docker swarm init

# Deploy the stack
docker stack deploy -c deploy/docker-compose.multi.yml translation

# Check services
docker service ls
docker service ps translation_translation-service

# Scale
docker service scale translation_translation-service=5
```

## 3. Kubernetes (Reference)

### deployment.yaml

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: translation-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: translation-service
  template:
    metadata:
      labels:
        app: translation-service
    spec:
      containers:
      - name: translation-service
        image: translation-service:latest
        ports:
        - containerPort: 5678
        env:
        - name: PROVIDER
          value: "openrouter"
        - name: MODEL
          value: "tencent/hy3-preview:free"
        - name: API_KEY
          valueFrom:
            secretKeyRef:
              name: api-key
              key: key
        - name: TIMEOUT
          value: "60s"
        - name: LOG_LEVEL
          value: "info"
        - name: LOG_FORMAT
          value: "json"
        - name: RATE_LIMIT_RPS
          value: "10"
        livenessProbe:
          httpGet:
            path: /healthz
            port: 5678
          initialDelaySeconds: 3
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /healthz
            port: 5678
          initialDelaySeconds: 2
          periodSeconds: 5
```

### service.yaml

```yaml
apiVersion: v1
kind: Service
metadata:
  name: translation-service
spec:
  selector:
    app: translation-service
  ports:
  - port: 5678
    targetPort: 5678
  type: ClusterIP
```

### ingress.yaml (optional)

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: translation-ingress
spec:
  rules:
  - host: translate.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: translation-service
            port:
              number: 5678
```

## 4. Cloud Deployments

### AWS ECS + ALB

1. Build and push the Docker image to ECR
2. Create an ECS task definition with the same environment variables
3. Create an ECS service with desired count 3+
4. Attach an Application Load Balancer (ALB) for distribution
5. Configure health check path: `/healthz`

### Google Cloud Run

```bash
# Build and deploy
gcloud builds submit -t gcr.io/PROJECT/translation-service
gcloud run deploy translation-service \
  --image gcr.io/PROJECT/translation-service \
  --set-env-vars="PROVIDER=openrouter,MODEL=tencent/hy3-preview:free,API_KEY=sk-..." \
  --concurrency=80 \
  --min-instances=1 \
  --max-instances=10
```

Cloud Run automatically handles scaling, so no load balancer is needed.

### Azure Container Apps

```bash
az containerapp create \
  --name translation-service \
  --resource-group my-rg \
  --image translation-service:latest \
  --environment-vars PROVIDER=openrouter MODEL=tencent/hy3-preview:free API_KEY=sk-... \
  --ingress external \
  --target-port 5678 \
  --min-replicas 1 \
  --max-replicas 10
```

## Health Check Configuration

### Docker Compose

```yaml
healthcheck:
  test: ["CMD", "wget", "-q", "-T3", "--spider", "http://localhost:5678/healthz"]
  interval: 10s
  timeout: 5s
  retries: 3
  start_period: 2s
```

### Kubernetes

```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 5678
  initialDelaySeconds: 3
  periodSeconds: 10
readinessProbe:
  httpGet:
    path: /healthz
    port: 5678
  initialDelaySeconds: 2
  periodSeconds: 5
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PROVIDER` | No | `openrouter` | AI provider: openrouter, openai, anthropic |
| `MODEL` | No | (provider default) | Model name |
| `API_KEY` | **Yes** | — | API key for the provider |
| `BASE_URL` | No | (provider default) | Base URL override |
| `TIMEOUT` | No | `60s` | LLM call timeout |
| `PORT` | No | `5678` | HTTP server port |
| `HOST` | No | `0.0.0.0` | Bind address |
| `LOG_LEVEL` | No | `info` | Log level |
| `LOG_FORMAT` | No | `json` | Log format |
| `RATE_LIMIT_RPS` | No | `0` | Rate limit per instance |

## Verifying Multi-Instance

1. Check that all instances are healthy:
   ```bash
   curl http://localhost:5678/healthz
   ```

2. Verify request distribution:
   ```bash
   # Send multiple requests and check logs
   for i in $(seq 1 10); do
     curl -s -X POST http://localhost:5678/webhook/translate \
       -H "Content-Type: application/json" \
       -d '{"input_data":{"t":"hello"},"input_language":"en","target_languages":["es"]}'
   done
   
   # Check logs for different container IDs
   docker compose logs translation-service | grep "request completed"
   ```

3. Test failover:
   ```bash
   # Kill one instance
   docker kill <container-id>
   
   # Requests should still succeed (routed to remaining instances)
   curl http://localhost:5678/healthz
   ```
