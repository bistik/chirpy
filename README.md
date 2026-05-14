### Chirpy boot.dev http golang server course

#### Pre-requisites
- golang
- postgresql

#### Create .env file at the project root directory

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

`sslmode=disable` is not ideal for production/live environment



