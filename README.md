# Go Tutorial

Small Go examples. Requires Go 1.26 or newer. Run every command from the repository root.

## basic-syntax

Conditionals, loops and switch statements.

```sh
go run ./basic-syntax
```

## package-example

Using a package (`rectangle`) from a main package, including `init` functions.

```sh
go run ./package-example
```

## rest-api

A people REST API using the standard library router (`net/http`), listening on `:8000`.

```sh
go run ./rest-api
```

In another terminal:

```sh
curl localhost:8000/people
curl localhost:8000/people/1
curl "localhost:8000/find-people?firstname=john&lastname=doe"
curl -X POST localhost:8000/people -d '{"id":"4","firstname":"Jane","lastname":"Roe"}'
curl -X DELETE localhost:8000/people/4
```

Data is kept in memory and resets when the server restarts.

## Checks

Formatting, vet and tests in one command (also run in GitHub Actions):

```sh
./scripts/check.sh
```
