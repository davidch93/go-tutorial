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

A people REST API using the standard library router (`net/http`), listening on `:8000` by default.

```sh
go run ./rest-api
```

In another terminal:

```sh
curl localhost:8000/people
curl localhost:8000/people/1
curl "localhost:8000/find-people?firstname=john&lastname=doe"
curl -X POST localhost:8000/people -d '{"id":"4","firstname":"Jane","lastname":"Roe"}'
curl -X PUT localhost:8000/people/4 -d '{"firstname":"Jane","lastname":"Poe"}'
curl -X DELETE localhost:8000/people/4
```

Use `-addr` to listen elsewhere: `go run ./rest-api -addr :9000`.

The server has read-header, read, write and idle timeouts, rejects a `POST /people` body over 1 MiB with `413`, and logs each request (method, path, status, duration) with `log/slog`. On `Ctrl+C` or `SIGTERM` it stops accepting connections, lets requests in flight finish (up to 10 seconds) and exits with 0.

`PUT /people/{id}` replaces a person: `200` with the new person, `404` when there is none with that ID, `400` for invalid JSON or an `id` in the body that differs from the path (a body without an `id` takes the one from the path). The 1 MiB cap applies as for `POST`.

By default the data is kept in memory and resets when the server restarts. With `-data` the people are loaded from a JSON file at start and saved after each change:

```sh
go run ./rest-api -data people.json
```

A file that doesn't exist yet starts with the sample data. A file that can't be read or parsed, or that holds a person with an empty or duplicate `id`, stops the server at start with exit code 1 and is left as it is. Each save writes a temporary file and renames it over the data file, so a crash never leaves a half-written file (the file keeps its permissions, and a symlink is followed). When a save fails the request answers `500` and the change is not kept in memory either.

## Checks

Formatting, vet and tests (with the race detector) in one command (also run in GitHub Actions):

```sh
./scripts/check.sh
```
