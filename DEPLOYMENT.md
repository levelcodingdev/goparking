# Backend Docker Deployment

This Compose setup runs the Go API, PostgreSQL, and a reusable migration container.

## Configure

From the `backend` directory, copy `.env.example` to `.env` and replace every placeholder value.

`DATABASE_URL` must point at the Compose database host named `db`:

```dotenv
DATABASE_URL=postgres://parking:your-url-encoded-password@db:5432/parking?sslmode=disable
```

If the password contains reserved URL characters such as `@`, `:`, `/`, `?`, `#`, or `%`, URL-encode it in `DATABASE_URL`.

## Run

```bash
cd backend
docker compose up -d --build
```

The `migrate` service waits for PostgreSQL, applies `migrations`, exits, and then the API starts.

## Migrations

Run migrations up:

```bash
docker compose run --rm migrate
```

Run migrations down:

```bash
MIGRATE_COMMAND=down docker compose run --rm migrate
```

## One-Off Commands

Create an admin user:

```bash
docker compose exec api /app/create-admin -email admin@example.com
```

Generate parking spots:

```bash
docker compose exec api /app/create-parking-spots -count 50
```

## Check

```bash
docker compose ps
curl http://localhost:8080/healthz
```

For a production deployment, keep `.env` out of source control and prefer your platform's secret manager for `POSTGRES_PASSWORD`, `DATABASE_URL`, and `JWT_SECRET`.
