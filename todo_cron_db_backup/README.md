# Todo DB Backup

Script for a cron job. It dumps the todo database with `pg_dump` and uploads it to the `project-db-backups` Google Cloud Storage bucket. Used in production on GKE only.

## Environment

`PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER`, `PGPASSWORD`: database connection. All required.

## Build

```bash
docker build -t todobackup .
```

Kubernetes manifests are in the [config repo](https://github.com/ipersids/devops-kubernetes).
