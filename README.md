### Chirpy boot.dev http golang server course

#### Pre-requisites
- golang
- postgresql

#### Create .env file at the project root directory

```
DB_URL="postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable"
```

`sslmode=disable` is not ideal for production/live environment



