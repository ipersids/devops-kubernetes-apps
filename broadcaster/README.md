# Broadcaster

Listens to todo events on NATS and sends them to a Discord webhook. Without `DISCORD_WEBHOOK_URL` it only logs them. Several replicas share a queue group, so each event is sent once.

## Environment

| Variable              | Required | Description                        |
| --------------------- | -------- | ---------------------------------- |
| `PORT`                | yes      | HTTP port                          |
| `NATS_URL`            | yes      | NATS server URL                    |
| `NATS_SUBJECT`        | yes      | Subject to listen to               |
| `DISCORD_WEBHOOK_URL` | no       | Discord webhook, log-only if empty |

## Endpoints

- `GET /healthz`: health check

## Build

```bash
docker build -t broadcaster .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
