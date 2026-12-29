# Todo Cron

Script for a cron job. It picks a random Wikipedia article and adds a todo "Read article <url>" through the backend.

## Environment

| Variable           | Description |
| ------------------ | ----------- |
| `TODO_BACKEND_URL` | Backend URL |

## Build

```bash
docker build -t todocron .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
