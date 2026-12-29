# Todo App

Web page for the todo list. It talks to `todo_backend` and shows a random image from picsum.photos that changes every 10 minutes.

## Environment

| Variable           | Description                          |
| ------------------ | ------------------------------------ |
| `PORT`             | HTTP port                            |
| `VOLUME_DIR`       | Folder for the cached image          |
| `TODO_BACKEND_URL` | Backend URL, e.g. `http://localhost:8081` |

See `.env.example`.

## Endpoints

- `GET /`: the page
- `POST /task`: add a todo
- `PUT /todos/{id}`: set a todo done or not done
- `GET /image`: the image
- `POST /break`: makes the app unhealthy, to test restarts
- `GET /healthz`: health check

## Build

```bash
docker build -t todoapp .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
