# DevOps with Kubernetes: Apps

This repo has the source code for the apps. The Kubernetes configs and cluster setup are in [ipersids/devops-kubernetes](https://github.com/ipersids/devops-kubernetes).

## Apps

| Folder                | What it does                                              |
| --------------------- | --------------------------------------------------------- |
| `todo_app`            | Todo web page                                             |
| `todo_backend`        | Todo API, stores todos in Postgres                        |
| `todo_cron`           | Cron job that adds a "read a random Wikipedia article" todo |
| `todo_cron_db_backup` | Cron job that backs up the database to Google Cloud Storage (prod only) |
| `broadcaster`         | Sends todo events from NATS to Discord                    |
| `log_output`          | Exercise app: a generator and a reader                    |
| `pingpong`            | Exercise app: counts pings                                |

## How releases work

GitHub Actions build the images, push them to Docker Hub and update the configs in the config repo. The cluster then picks up the changes from there.

- Push to `main` with Todo app changes: builds `ipersids/staging-*:<commit sha>` and updates the staging config.
- Push a tag like `1.2`: builds `ipersids/prod-*:1.2` and updates the prod config.
- Push to `main` with `log_output` or `pingpong` changes: builds images tagged with the commit SHA and updates the exercises config.

## Run locally

See the config repo for cluster setup. Each app folder has its own README.
