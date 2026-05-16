# Chirpy, a boot.dev http golang server course
A guided course on building a simple twitter-clone http API backend.

## Pre-requisites
- golang
- postgresql

## How to run
- Create a postgresql database
- Install goose `go install github.com/pressly/goose/v3/cmd/goose@latest`
- Run the database migrations: `cd sql/schema && goose postgres "postgres://postgres:postgres@localhost:5432/<DATABASE> up`
- Back at the project root directory, run `go run .`
- Create .env file at the project root directory

```
DB_URL="postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable"

# enable the /admin/reset (clears users table)
PLATFORM="dev"

# add secret for jwt generation
SECRET="some-unique-string"

# add polka api_key
POLKA_KEY="f271c81ff7084ee5b99a5091b42d486e"
```

#### Generating Secret
`openssl rand -base64 64`

#### Notes
`sslmode=disable` is not ideal for production/live environment



