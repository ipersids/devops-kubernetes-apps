# Ping Pong

Counts requests and keeps the count in Postgres.

## Environment

| Variable | Description             |
| -------- | ----------------------- |
| `PORT`   | HTTP port               |
| `DB_URL` | Postgres connection URL |

## Endpoints

- `GET /`: adds one and returns `Ping / Pongs: N`
- `GET /pings`: returns the count without changing it
- `GET /healthz`: checks the database

## Build

```bash
docker build -t pingpong .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
