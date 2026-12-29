# Todo Backend

API for todos. Stores them in Postgres and publishes changes to NATS.

## Environment

| Variable       | Description             |
| -------------- | ----------------------- |
| `PORT`         | HTTP port               |
| `DB_URL`       | Postgres connection URL |
| `NATS_URL`     | NATS server URL         |
| `NATS_SUBJECT` | Subject for todo events |

## Endpoints

- `GET /todos`: list todos
- `POST /todos`: add a todo (form field `title`, 1-140 bytes)
- `PUT /todos/{id}`: set a todo done or not done
- `GET /healthz`: checks the database

## Build

```bash
docker build -t todobackend .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
