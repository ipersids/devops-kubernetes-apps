# Log Output

Two small apps that run in one pod and share a file:

- **generator** writes a timestamp and a random UUID to a file every 5 seconds.
- **reader** shows that line, a config file, an env message and the ping count from Ping Pong.

## Environment

Generator:

| Variable    | Description        |
| ----------- | ------------------ |
| `PORT`      | HTTP port          |
| `FILE_PATH` | File to write to   |

Reader:

| Variable         | Description                       |
| ---------------- | --------------------------------- |
| `PORT`           | HTTP port                         |
| `LOGS_PATH`      | File written by the generator     |
| `INFO_FILE_PATH` | Extra file to show                |
| `MESSAGE`        | Message to show                   |
| `GET_PINGS`      | Ping Pong URL that returns pings  |

All variables are required.

## Endpoints (reader)

- `GET /logoutput`: the page
- `GET /healthz`: checks that Ping Pong is reachable

## Build

```bash
docker build -f build/generator/Dockerfile -t logoutput-generator .
docker build -f build/reader/Dockerfile -t logoutput-reader .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
