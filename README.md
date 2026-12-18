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

A people REST API using the standard library router (`net/http`), listening on `127.0.0.1:8000` by default, so only this machine can reach it. Every request needs the token in `REST_API_TOKEN` as a Bearer token, and without the token the server does not start.

```sh
REST_API_TOKEN=secret go run ./rest-api
```

In another terminal:

```sh
auth="Authorization: Bearer secret"
curl -H "$auth" localhost:8000/people
curl -H "$auth" localhost:8000/people/1
curl -H "$auth" "localhost:8000/find-people?firstname=john&lastname=doe"
curl -H "$auth" -X POST localhost:8000/people -d '{"id":"4","firstname":"Jane","lastname":"Roe"}'
curl -H "$auth" -X PUT localhost:8000/people/4 -d '{"firstname":"Jane","lastname":"Poe"}'
curl -H "$auth" -X DELETE localhost:8000/people/4
```

Use `-addr` to listen elsewhere: `-addr 0.0.0.0:8000` listens on every network interface. The server speaks plain HTTP, so the token travels in clear text: only do that on a network you trust, or behind something that adds TLS. The token may use visible ASCII characters only, without spaces.

The server has read-header, read, write and idle timeouts, rejects requests without the right token with `401`, rejects a `POST` or `PUT` body over 8 KiB with `413`, rejects a new person with `507` once 1000 people are stored (until some are deleted), and logs each request (method, path, status, duration) with `log/slog`. On `Ctrl+C` or `SIGTERM` it stops accepting connections, lets requests in flight finish (up to 10 seconds) and exits with 0.

`PUT /people/{id}` replaces a person: `200` with the new person, `404` when there is none with that ID, `400` for invalid JSON or an `id` in the body that differs from the path (a body without an `id` takes the one from the path). The 8 KiB cap applies as for `POST`.

By default the data is kept in memory and resets when the server restarts. With `-data` the people are loaded from a JSON file at start and saved after each change:

```sh
REST_API_TOKEN=secret go run ./rest-api -data people.json
```

A file that doesn't exist yet starts with the sample data. A file that can't be read or parsed, or that holds a person with an empty or duplicate `id`, stops the server at start with exit code 1 and is left as it is. Each save writes a temporary file and renames it over the data file, so a crash never leaves a half-written file (the file keeps its permissions, and a symlink is followed). When a save fails the request answers `500` and the change is not kept in memory either.

## Checks

Formatting, vet and tests (with the race detector) in one command (also run in GitHub Actions):

```sh
./scripts/check.sh
```
