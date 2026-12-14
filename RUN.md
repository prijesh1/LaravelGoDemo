# Run Laravel Go Demo

These are the exact steps to start this project on this machine.

## 1. Open the project folder

```bash
cd /var/www/html/LaravelGoDemo/LaravelGoDemo
```

Go 1.27 is required (`go.mod` says `go 1.27`). Check it with:

```bash
go version
```

## 2. Create the environment file

Do this once. Skip it if `.env` is already in the project folder.

```bash
cp .env.example .env
```

That file points the app at `http://127.0.0.1:8000` and stores data in the PostgreSQL database `laravel_go_demo` on `127.0.0.1:5432`, using user `postgres`.

## 3. Create the database tables

```bash
go run . migrate --force
```

`--force` creates `laravel_go_demo` when that database is missing. The first run downloads Go modules, so it needs a network connection. When it finishes you should see:

```text
Database `laravel_go_demo` created.
Migrating `2026_05_27_180000_create_testimonials_table`...
1 migration ran.
```

## 4. Start the server

```bash
go run .
```

Leave this terminal open. The app prints:

```text
Server running at `http://127.0.0.1:8000`. Press Ctrl+C to stop.
```

## 5. Open the site

In a browser, open:

http://127.0.0.1:8000

That address redirects to http://127.0.0.1:8000/testimonials. Use **New testimonial** to create, edit, and delete quotes.

## 6. Stop the server

In the terminal where `go run .` is running, press `Ctrl+C`.
