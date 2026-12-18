# Changelog

All notable changes to **Pulse** are recorded in this file.

The format follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and Pulse will follow [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html)
once it has a first release.

## How this file is kept

- Every change is recorded here **in the pull request that makes it**, with links
  to its commits and to the pull request.
- Entries are grouped under `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`
  and `Security`.
- Each entry names the change, says why it was made, and links its commits.
- Unreleased work lives under **Unreleased**. At release time it moves under a
  new version heading with a date.
- Commit and pull request links point at <https://github.com/RISHII7/pulse>.

## [Unreleased]

Pulse has no release yet. The `main` branch holds only the project's front-door
and governance files. Code arrives with the first release. The Foundations epic, the
Identity and Access epic, the Events and Background Work epic and the Billing epic have been
merged into `develop`, and `main` is not updated until a release is cut from it.

### Added

#### Repository setup

- **README** announcing that Pulse is coming soon, with a status section, the
  planned stack and services, the branching model and a license notice.
  ([`9d97944`](https://github.com/RISHII7/pulse/commit/9d97944))
- **LICENSE**: the Pulse Proprietary Source-Available License v1.0. All rights
  reserved. Viewing is the only permission granted. Use, copying, modification,
  distribution, commercial use, machine learning training and competing
  products are forbidden, and every contribution is assigned to the owner.
  ([`a463d03`](https://github.com/RISHII7/pulse/commit/a463d03))
- **CODEOWNERS** naming `@RISHII7` as the sole owner of every file, with the
  governance files listed explicitly so a later, broader rule cannot take them
  over.
  ([`7f2026d`](https://github.com/RISHII7/pulse/commit/7f2026d))
- **CHANGELOG** (this file), in the Keep a Changelog format, with the rules for
  how it is maintained.
  ([`553e181`](https://github.com/RISHII7/pulse/commit/553e181))

#### Foundations epic: [#30](https://github.com/RISHII7/pulse/pull/30) (`epic/foundations`)

The shared base every Pulse service is built on, and the first two services built
on it: identity and the gateway. It is complete. It is made of nine features, three
of them built from sub-features, each recorded below with its own pull request and
commit links, and pull request 30 brings it into `develop`.

##### Project scaffold: [#1](https://github.com/RISHII7/pulse/pull/1) (`feature/project-scaffold`)

- **Go module** `github.com/RISHII7/pulse` targeting Go 1.27.4, with no
  dependencies yet. Each change adds the dependencies it imports.
  ([`dde565b`](https://github.com/RISHII7/pulse/commit/dde565b))
- **`.gitignore`** covering build output, Go tooling files, secrets and keys,
  local infrastructure state, logs and temporary files, editor and OS files, and
  AI tool state. The `/logs/`, `/tmp/` and `/temp/` rules are anchored to the
  repository root so they cannot hide the `internal/platform/logs` package.
  ([`238b18f`](https://github.com/RISHII7/pulse/commit/238b18f))

##### Config and logs: [#2](https://github.com/RISHII7/pulse/pull/2) (`feature/config-and-logs`)

- **`internal/platform/config`**: `config.Load(service, defaultAddr, getenv)`
  reads `PULSE_ENV`, `HTTP_ADDR`, `DATABASE_URL`, `LOG_LEVEL` and
  `SHUTDOWN_TIMEOUT` once at startup. On a laptop every value has a default,
  including a dev database URL that matches the docker-compose Postgres. In
  `prod`, `DATABASE_URL` is required. An unknown `PULSE_ENV` is an error, never
  a silent fallback to `dev`. All problems are reported together, each naming
  its variable.
  ([`704f2a4`](https://github.com/RISHII7/pulse/commit/704f2a4))
- **Config tests**: a table-driven test covering laptop defaults, prod with and
  without a database URL, an unknown environment, a bad log level and a bad
  shutdown timeout.
  ([`33889bb`](https://github.com/RISHII7/pulse/commit/33889bb))
- **`internal/platform/logs`**: `logs.New(w, service, level)` returns a JSON
  `slog` logger that puts the service name on every line and writes timestamps
  in UTC with millisecond precision.
  ([`41aed80`](https://github.com/RISHII7/pulse/commit/41aed80))

##### A server that starts and stops well: [#3](https://github.com/RISHII7/pulse/pull/3) (`feature/http-server`)

- **`internal/platform/server`**: the HTTP server every service runs.
  `server.New(log)` answers `GET /healthz` (liveness, checks nothing else, on
  purpose) and `GET /readyz` (readiness, runs every registered check under a 2
  second limit and answers `503` naming what is down). `AddCheck` registers a
  dependency, `Handle` adds a route with `net/http` patterns, and `ServeHTTP`
  lets tests call the server without a network. A failing check's error is
  logged and never sent to the caller.
  ([`3e8b9c8`](https://github.com/RISHII7/pulse/commit/3e8b9c8))
- **Health endpoint tests**: four table-driven cases checking exact status
  codes and bodies, including that `/healthz` stays `200` while a check fails.
  ([`b0b0b98`](https://github.com/RISHII7/pulse/commit/b0b0b98))
- **`Server.Run(ctx, addr, grace)`**: listens first so a busy port fails at
  once, sets `ReadHeaderTimeout` 5s, `ReadTimeout` 10s, `WriteTimeout` 30s and
  `IdleTimeout` 2m, routes the server's own error log through the JSON logger,
  and on cancel stops accepting connections and gives in-flight requests up to
  `grace` to finish.
  ([`4d3a93e`](https://github.com/RISHII7/pulse/commit/4d3a93e))
- **Lifecycle test**: starts a real server on a free port, cancels it at once
  and requires a clean stop. Passes under the race detector.
  ([`2d4ac7c`](https://github.com/RISHII7/pulse/commit/2d4ac7c))

##### Postgres, a database per service: [#4](https://github.com/RISHII7/pulse/pull/4) (`feature/postgres-per-service`)

- **Local Postgres**: `docker-compose.yml` runs a pinned `postgres:18.7-alpine`
  with a healthcheck on the real `identity` database, so
  `docker compose up -d --wait` returns only when it is ready.
  `deploy/postgres/init.sql` creates the `identity` database on first start.
  One server on a laptop, and a database per service.
  ([`a9bf17a`](https://github.com/RISHII7/pulse/commit/a9bf17a))
- **`internal/platform/postgres`**: `postgres.Open(ctx, url, service)` returns a
  `pgxpool` pool that has already proved Postgres answers. It sets `MaxConns` 8,
  a 30 minute connection lifetime, a 5 minute idle time, a 3 second connect
  timeout, `application_name` to the service name and `timezone` to UTC. Its
  `Ping` plugs straight into `server.AddCheck`.
  ([`0119525`](https://github.com/RISHII7/pulse/commit/0119525))
- **Dependencies**: `github.com/jackc/pgx/v5` v5.13.0 and its indirect
  requirements, added to `go.mod` and `go.sum`.
  ([`0119525`](https://github.com/RISHII7/pulse/commit/0119525))
- **Pool test**: asks a real Postgres for its database name, time zone and
  application name. Skips with a clear message when no database is running.
  ([`3c15928`](https://github.com/RISHII7/pulse/commit/3c15928))

##### The identity service: [#5](https://github.com/RISHII7/pulse/pull/5) (`feature/identity-service`)

- **`cmd/identity`**: the first Pulse service, for users, organizations and who
  may do what. It listens on `:8081` and wires together config, the JSON logger,
  signal handling (Ctrl+C and `SIGTERM`), the Postgres pool and the HTTP server,
  with `/readyz` depending on the database. It has no business routes yet. Every
  failure returns an error to `main`, which prints `identity: <reason>` and
  exits with status 1, so deferred cleanup always runs. Verified against a real
  Postgres: `/readyz` answers `503` while the database is down, `/healthz` stays
  `200`, and `/readyz` recovers when the database returns.
  ([`5988341`](https://github.com/RISHII7/pulse/commit/5988341))
- **`api/identity.http`**: runnable REST Client requests for liveness and
  readiness, with the base URL held in one variable. One file per service will
  live in `api/`.
  ([`ee5ad01`](https://github.com/RISHII7/pulse/commit/ee5ad01))

##### Tests, and commit: [#6](https://github.com/RISHII7/pulse/pull/6) (`feature/developer-workflow`)

- **`make up` and `make down`**: `up` runs `docker compose up -d --wait` and
  returns when Postgres is healthy. `down` runs `docker compose down -v`, which
  also wipes the local data, so the next `up` starts from an empty database.
  ([`5c300d6`](https://github.com/RISHII7/pulse/commit/5c300d6))
- **`make run-<service>`**: one pattern rule that builds `./cmd/<service>` into
  `bin/<service>` and starts it. `make run-identity` works now, and future
  services need no Makefile change.
  ([`cf450b4`](https://github.com/RISHII7/pulse/commit/cf450b4))
- **`make test` and `make test-race`**: `go test ./...`, and the same with the
  race detector, which is the one to run before opening a pull request. Without
  a database the Postgres test skips, so `make test` passes without Docker.
  ([`7087349`](https://github.com/RISHII7/pulse/commit/7087349))

##### Services That Talk: [#14](https://github.com/RISHII7/pulse/pull/14) (`feature/services-that-talk`)

Services that call each other through checked contracts, with one public gateway
in front of them. It is built from sub-features, each recorded below with its own
pull requests.

###### Protobuf contract: [#9](https://github.com/RISHII7/pulse/pull/9) (`feature/protobuf-contract`)

The contract every service call is written against. Services describe what they
offer in protobuf files, buf checks them, and Go code for both sides is
generated from the same file.

**Schema: [#7](https://github.com/RISHII7/pulse/pull/7) (`feature/protobuf-contract-schema`)**

- **buf configuration** (`buf.yaml`, version 2): one module rooted at `proto/`,
  lint with the `STANDARD` rules (versioned package, one request and one
  response message per call, naming conventions) and breaking-change detection
  in the `FILE` category.
  ([`11e3400`](https://github.com/RISHII7/pulse/commit/11e3400))
- **`OrganizationService`** in `proto/pulse/identity/v1/organizations.proto`
  with `CreateOrganization` and `GetOrganization`. An `Organization` has an
  `id`, a `name`, a `slug` and a `created_at` timestamp. Every call has its own
  request and response message, so a response can grow new fields without
  breaking callers. Validation rules are left to the handler. `buf lint` reports
  no findings.
  ([`974e201`](https://github.com/RISHII7/pulse/commit/974e201))

**Code generation: [#8](https://github.com/RISHII7/pulse/pull/8) (`feature/protobuf-contract-codegen`)**

- **`buf.gen.yaml`**: generates Go types with `protoc-gen-go` and the ConnectRPC
  client and handler with `protoc-gen-connect-go`, into `gen/`. Managed mode
  sets the Go package prefix to `github.com/RISHII7/pulse/gen`, so the contracts
  carry no Go options. The `simple` option gives handlers the plain signature
  `func(ctx, *Req) (*Res, error)`. `clean: true` keeps `gen/` exactly equal to
  what the contracts produce.
  ([`9420ebd`](https://github.com/RISHII7/pulse/commit/9420ebd))
- **Generated code** for `OrganizationService`: the message types
  (`organizations.pb.go`) and `OrganizationServiceClient`,
  `OrganizationServiceHandler` and `UnimplementedOrganizationServiceHandler`
  (`identityv1connect/organizations.connect.go`).
  ([`bfaad79`](https://github.com/RISHII7/pulse/commit/bfaad79))
- **Dependencies**: `connectrpc.com/connect` v1.21.1 and
  `google.golang.org/protobuf` v1.36.12 in `go.mod`, with their checksums, and
  `github.com/google/go-cmp` v0.7.0 in `go.sum`.
  ([`bfaad79`](https://github.com/RISHII7/pulse/commit/bfaad79))
- **`make proto`**: runs `buf lint`, then `buf generate`. Verified that running
  it leaves the working tree unchanged, so the checked-in code is reproducible.
  ([`e074d34`](https://github.com/RISHII7/pulse/commit/e074d34))

###### Service kit: [#10](https://github.com/RISHII7/pulse/pull/10) (`feature/service-kit`)

What every service puts around its calls to other services, in
`internal/platform/rpc`.

- **Request ID**: `X-Request-Id` carries one ID from the gateway through every
  service a request touches. `WithRequestID` and `RequestID` move it through the
  context, and `NewRequestID` makes a 26 character random one.
  ([`207f5c6`](https://github.com/RISHII7/pulse/commit/207f5c6))
- **Request ID and logging interceptors**: a call keeps the ID it arrived with,
  or gets a new one. Every call a handler serves, and every failed call a client
  makes, is logged with the procedure, the code, the time and the ID. A bug, a
  dependency that is down and a deadline count as our failures. A caller's
  mistake and a cancelled call do not. A caller never sees an internal error's
  text, only `internal error`. The real error stays in the log.
  ([`12a5d9a`](https://github.com/RISHII7/pulse/commit/12a5d9a))
- **Panic recovery**: a panic in a handler becomes an internal error, and the
  log gets the stack and the request ID.
  ([`333d1fb`](https://github.com/RISHII7/pulse/commit/333d1fb))
- **Deadline interceptor**: a call gets at most the time given. A caller with
  less time left keeps its own deadline, and the handler sees it.
  ([`5c4a52b`](https://github.com/RISHII7/pulse/commit/5c4a52b))
- **HTTP/2 without TLS in the shared server**: `http.Server.Protocols` now allows
  HTTP/1.1 and unencrypted HTTP/2 on one port, so calls between services can share
  one connection.
  ([`aa365b9`](https://github.com/RISHII7/pulse/commit/aa365b9))
- **`HandlerOptions` and `NewClient`**: the two entry points a service uses.
  Handlers get the request ID, the log line and panic recovery. Generated clients
  carry the ID, log failures and give up after `DefaultTimeout` (2 seconds), over
  one shared HTTP/2 connection.
  ([`7db6909`](https://github.com/RISHII7/pulse/commit/7db6909))
- **Tests** on a real h2c server: request IDs and deadlines reaching the handler,
  a coded error, a plain error and a panic as the caller sees them and as the log
  records them, and a call to a handler that never answers. They pass with the race
  detector.
  ([`1faf37b`](https://github.com/RISHII7/pulse/commit/1faf37b))

###### Dependency config: [#11](https://github.com/RISHII7/pulse/pull/11) (`feature/dependency-config`)

- **`config.Need`**: a service says what it needs in prod, as extra arguments to
  `config.Load`: `config.Database` for its own Postgres database, and
  `config.Identity` for the identity service. A service that asks for nothing is
  asked for nothing. Existing calls still compile.
  ([`2ecdf37`](https://github.com/RISHII7/pulse/commit/2ecdf37))
- **`IDENTITY_URL`**, in `Config.IdentityURL`: where to reach the identity
  service. It defaults to `http://localhost:8081` in dev, and in prod it is
  required only for a service that needs `Identity`. `DATABASE_URL` is now
  required in prod only for a service that needs `Database`, with the same
  message as before.
  ([`2ecdf37`](https://github.com/RISHII7/pulse/commit/2ecdf37))
- **Identity asks for its database**: `config.Load("identity", ":8081", os.Getenv,
  config.Database)`, so it still refuses to start in prod without `DATABASE_URL`.
  ([`c50b177`](https://github.com/RISHII7/pulse/commit/c50b177))
- **Tests**: the existing cases pass the `Database` need, and a new test checks
  the gateway case: with no needs `Load` succeeds in prod, and with the `Identity`
  need it fails naming `IDENTITY_URL`.
  ([`812c777`](https://github.com/RISHII7/pulse/commit/812c777))

###### Identity organizations: [#12](https://github.com/RISHII7/pulse/pull/12) (`feature/identity-organizations`)

The identity service answers `OrganizationService` calls, in `internal/identity`.

- **Domain**: `Organization` (a tenant: ID, name, slug, creation time), the errors
  `ErrNotFound` and `ErrSlugTaken`, and the `Store` interface the handler depends
  on. The handler does not know where organizations are kept.
  ([`e2c6d61`](https://github.com/RISHII7/pulse/commit/e2c6d61))
- **`MemoryStore`**: two maps behind a mutex. The slug check and the write happen
  under one lock, so two requests for the same slug cannot both win. A restart
  forgets everything, and a Postgres-backed store can replace it later by
  implementing the same two methods.
  ([`85a25ba`](https://github.com/RISHII7/pulse/commit/85a25ba))
- **`Handler`**: implements `OrganizationService`. A name is trimmed and must be 1
  to 100 characters. A slug must be 3 to 40 lowercase letters and digits in groups
  joined by single dashes. IDs are UUIDv7 and times are UTC. A taken slug answers
  `already_exists`, an unknown ID `not_found` and bad input `invalid_argument`,
  with a message the caller can act on.
  ([`3ca2962`](https://github.com/RISHII7/pulse/commit/3ca2962))
- **Handler tests**: ten create cases (good, dashes, same slug again, blank name,
  101 character name, too short, capitals, space, trailing dash, double dash) with
  a UUIDv7 check on each ID, and three read cases (found, unknown ID, not a UUID).
  ([`2020fa4`](https://github.com/RISHII7/pulse/commit/2020fa4))
- **Wired into the service**: `cmd/identity` mounts the handler with
  `rpc.HandlerOptions`, so it has a request ID, a log line per call and panic
  recovery. Health checks, the Postgres pool and graceful shutdown are untouched.
  Verified by running it against a real Postgres and calling it with curl: create,
  read, a repeated slug, a bad slug and an unknown ID all answer with the right
  code, and a request ID sent by the caller appears in the log.
  ([`f2e4dab`](https://github.com/RISHII7/pulse/commit/f2e4dab))

###### Gateway: [#13](https://github.com/RISHII7/pulse/pull/13) (`feature/gateway`)

Pulse's only public door: REST and JSON on the outside, ConnectRPC to the
services behind it.

- **Public JSON and body decoding** in `internal/gateway`: `API` holds a logger
  and the identity client, so a test can stand in for identity. The public
  `organization` JSON is ours to keep stable, whatever the contract inside does.
  A request body is one JSON object of at most 1 MiB, with no unknown fields and
  nothing after it.
  ([`02c394c`](https://github.com/RISHII7/pulse/commit/02c394c))
- **Error mapping**: `invalid_argument` becomes 400, `not_found` 404,
  `already_exists` 409, `unavailable` 503, `deadline_exceeded` 504, and anything
  else 500. Every error has the same JSON body: `code`, `message` and
  `request_id`. A 4xx carries the service's message. A 5xx carries only the status
  text, so addresses and error text never reach the caller.
  ([`37a8c6e`](https://github.com/RISHII7/pulse/commit/37a8c6e))
- **Request ID and log line**: every request gets an ID of the gateway's own, sent
  back in `X-Request-Id`, passed on to identity, and written in one `http` log
  line with the method, path, status and time.
  ([`f1a9b79`](https://github.com/RISHII7/pulse/commit/f1a9b79))
- **Routes**: `POST /v1/organizations` answers 201 with a `Location` header, and
  `GET /v1/organizations/{id}` answers 200. A body that cannot be decoded answers
  400 without reaching identity.
  ([`7b65aaf`](https://github.com/RISHII7/pulse/commit/7b65aaf))
- **Tests**: eight status cases, which also check that nothing from the inside
  leaks into the body, and four bad bodies that must answer 400 without calling
  identity, with the request ID in the error body equal to the header.
  ([`bc493a4`](https://github.com/RISHII7/pulse/commit/bc493a4))
- **`cmd/gateway`**: listens on `:8080`, needs `IDENTITY_URL` in prod and no
  database, and is built the same way as identity: config, JSON logs, signal
  handling, the identity client with a 2 second timeout, and graceful shutdown.
  `/readyz` does not check identity yet.
  ([`bcd54aa`](https://github.com/RISHII7/pulse/commit/bcd54aa))
- **`api/gateway.http`**: runnable requests for create, read back, an unknown ID,
  a repeated slug, a bad slug and readiness.
  ([`edf2804`](https://github.com/RISHII7/pulse/commit/edf2804))

##### Tenants That Never Leak: [#21](https://github.com/RISHII7/pulse/pull/21) (`feature/tenants-that-never-leak`)

Customers' data kept apart by the database itself, not only by the code that
asks for it. Identity moves from memory to its own Postgres database, gains
members as its first tenant table, and Row-Level Security makes one tenant's rows
invisible to every other tenant, even when a query forgets to filter. It is built
from sub-features, each recorded below with its own pull request and commit links.

###### Database roles and migrations: [#15](https://github.com/RISHII7/pulse/pull/15) (`feature/database-roles-and-migrations`)

The service and its schema changes get different database logins, and schema
changes get a tool.

- **Two roles for identity** in `deploy/postgres/init.sql`: `identity_owner` owns
  the database and its tables and runs the migrations, and `identity_app` is the
  login of the running service and owns nothing. Only `identity_app` may connect,
  `PUBLIC` loses its default right to connect, and default privileges give
  `identity_app` exactly `SELECT`, `INSERT`, `UPDATE` and `DELETE` on every table
  the owner creates. A service that owns nothing cannot change its schema or
  switch off row security.
  ([`049ad0a`](https://github.com/RISHII7/pulse/commit/049ad0a))
- **SQL is never formatted on save** in `.vscode/settings.json`. `init.sql` is a
  `psql` script, and a SQL formatter joins its `\connect identity` line to the
  statement after it, which silently removes every grant and makes the service
  fail with `permission denied for table organizations` (SQLSTATE 42501). The
  setting is tracked, so it holds on every machine.
  ([`31e82c4`](https://github.com/RISHII7/pulse/commit/31e82c4))
- **`MIGRATE_URL` and `config.Migrate`**: the database as the role that owns the
  tables. A program that migrates asks for `Migrate` and then refuses to start in
  prod without `MIGRATE_URL`. In dev both URLs have defaults, built from the
  service name: `identity_app` for the service and `identity_owner` for the
  migrations, each with its own name as the password. The old single superuser
  default is gone.
  ([`315c999`](https://github.com/RISHII7/pulse/commit/315c999))
- **Test** that dev logs in as two different roles, so the service cannot
  silently default to the owner and bypass row security later.
  ([`c839d5e`](https://github.com/RISHII7/pulse/commit/c839d5e))
- **`postgres.Migrate`**: applies the migrations a database has not seen, in
  order, each in its own transaction, through a `goose` provider over an
  `fs.FS`, and returns the names it applied together with the error. Adds
  `github.com/pressly/goose/v3` v3.30.2 and its indirect dependencies, and moves
  `golang.org/x/sync` and `golang.org/x/text` up one release.
  ([`011863c`](https://github.com/RISHII7/pulse/commit/011863c))
- **`internal/identity/migrations`**: the schema as numbered SQL files compiled
  into the binary with `go:embed`, and the first one, `organizations` with a
  `UNIQUE` slug, so the database enforces a taken slug.
  ([`ae394fa`](https://github.com/RISHII7/pulse/commit/ae394fa))
- **`cmd/migrate`**: `go run ./cmd/migrate identity` applies pending migrations
  as the owner role and prints each one, or `identity is up to date`. An unknown
  service is an error. Ctrl+C cancels a migration in progress. The service never
  migrates itself.
  ([`68c8986`](https://github.com/RISHII7/pulse/commit/68c8986))
- **`make migrate` and `make psql-<service>`**: `psql` inside the Compose
  Postgres as the service's app role, or as the owner with `as=owner`, with one
  statement from `sql="..."`.
  ([`ea27fe8`](https://github.com/RISHII7/pulse/commit/ea27fe8))

###### Identity in Postgres: [#16](https://github.com/RISHII7/pulse/pull/16) (`feature/identity-postgres-store`)

Organizations move from two maps in memory to identity's own database.

- **`sqlc` configuration and the organization queries**: `sqlc.yaml` reads the
  schema from the migrations folder, writes package `db` into
  `internal/identity/db`, uses `pgx/v5`, and maps `uuid` to `uuid.UUID` and
  `timestamptz` to `time.Time`. `CreateOrganization` and `GetOrganization` are
  plain SQL in `queries/organizations.sql`. `make sqlc` regenerates the code.
  ([`315b723`](https://github.com/RISHII7/pulse/commit/315b723))
- **Generated database code** in `internal/identity/db`: `Queries` over a pool
  or a transaction (`WithTx`), the `Organization` model and the two query
  functions. Generated code is committed, so building needs no tool.
  ([`72229f3`](https://github.com/RISHII7/pulse/commit/72229f3))
- **`PostgresStore`**: a second implementation of `Store`. A taken slug is
  Postgres's `unique_violation` (`23505`) and becomes `ErrSlugTaken`. No row
  becomes `ErrNotFound`. Codes are matched, never messages, and the `UNIQUE`
  constraint decides a race between two requests for one slug.
  ([`3d25b5c`](https://github.com/RISHII7/pulse/commit/3d25b5c))
- **`cmd/identity` uses it** on the pool it already opens. Organizations survive
  a restart. On a fresh laptop the order is `make up`, `make migrate`,
  `make run-identity`. Verified against a throwaway database: create, a repeated
  slug answering `already_exists`, and a read after a restart.
  ([`9ac6cf8`](https://github.com/RISHII7/pulse/commit/9ac6cf8))

###### Tenant context: [#17](https://github.com/RISHII7/pulse/pull/17) (`feature/tenant-context`)

How a tenant travels with a request, and a test that attacks any table that
holds tenant data. No service uses it yet.

- **Tenant in the context**: `tenant.With` and `tenant.From` carry the tenant on
  the request instead of passing an ID through every function, and `ErrNoTenant`
  is the error for asking without one. The nil UUID counts as no tenant. The
  context key is unexported, so nothing else can overwrite it.
  ([`8c17675`](https://github.com/RISHII7/pulse/commit/8c17675))
- **`tenant.InTx`**: runs a function in a transaction that knows whose data it
  works on. It sets `app.tenant_id` with `set_config(..., true)`, so the setting
  is local and is gone when the transaction ends, and a pooled connection never
  carries one tenant into the next request. With no tenant it returns
  `ErrNoTenant` before it touches the database. The ID is a bound parameter.
  ([`6eba11e`](https://github.com/RISHII7/pulse/commit/6eba11e))
- **`tenanttest.NoLeak`**: a helper any service runs on every tenant table,
  against a real Postgres. Tenant `a` tries to read, update and delete tenant
  `b`'s row, three ways to find it, and must reach nothing. Writing a row into
  `b`, by insert or by moving its own row, must fail with SQLSTATE `42501`. A
  query with no tenant must fail, and each tenant must still read its own row.
  ([`282e0be`](https://github.com/RISHII7/pulse/commit/282e0be))

###### Identity members: [#18](https://github.com/RISHII7/pulse/pull/18) (`feature/identity-members`)

Identity's first tenant table and its second service: the people in an
organization.

- **`MemberService` contract** in `members.proto`: `AddMember` and `ListMembers`,
  and a `Member` with an ID, an email, a role and a creation time. It does not
  carry its tenant. `organization_id` is the tenant as the caller typed it, and
  a signed token replaces it later. `buf lint` is clean.
  ([`0e51c65`](https://github.com/RISHII7/pulse/commit/0e51c65))
- **Generated code** for the messages and for the Connect client and handler. The
  organization code is unchanged.
  ([`87f8132`](https://github.com/RISHII7/pulse/commit/87f8132))
- **`members` table** (migration `00002`): `id` from `uuidv7()`, `tenant_id`
  with a foreign key to `organizations` that cascades on delete, `email`, `role`
  and `created_at`. `UNIQUE (tenant_id, email)` lets one email belong to two
  organizations and never twice to one.
  ([`a7b9e44`](https://github.com/RISHII7/pulse/commit/a7b9e44))
- **Member queries** `AddMember` (`RETURNING *`) and `ListMembers` (filtered by
  `tenant_id`, oldest first), and the regenerated `db` package with the `Member`
  model.
  ([`027eae7`](https://github.com/RISHII7/pulse/commit/027eae7))
- **`Member`, `MemberStore` and `MemberHandler`**: the tenant is never a store
  parameter, it comes from the context. The organization ID must be a UUID, the
  email is parsed with `net/mail`, a display name is refused and the address is
  lower-cased. The role is `owner`, `admin` or `member`.
  ([`a14fc9c`](https://github.com/RISHII7/pulse/commit/a14fc9c))
- **`ErrMemberExists` is `already_exists`**, so a repeated email is a conflict and
  not an internal error.
  ([`1fa2092`](https://github.com/RISHII7/pulse/commit/1fa2092))
- **Members in `PostgresStore`**: `AddMember` and `ListMembers` read the tenant
  from the context, run in `tenant.InTx` on a transaction bound with `WithTx`,
  and map Postgres's codes: `23505` to `ErrMemberExists` and `23503` to
  `ErrNotFound`. A tenant with no members gets an empty list.
  ([`4027082`](https://github.com/RISHII7/pulse/commit/4027082))
- **`pgtest.Open`**: a test database that is migrated as the owner and used as
  the app role, the way the running service uses it. It skips with a clear
  message when there is no Postgres.
  ([`0364a4e`](https://github.com/RISHII7/pulse/commit/0364a4e))
- **`TestMemberStore`**: Ada in two organizations, a repeated email, list scoping
  and `ErrNoTenant` without a tenant, against a real Postgres. Its organizations
  are removed when it ends, so the database is left as it was found.
  ([`e2355ed`](https://github.com/RISHII7/pulse/commit/e2355ed))
- **`cmd/identity` serves `MemberService`** beside `OrganizationService`, from one
  `PostgresStore`, with the same request ID, log line and panic recovery. Verified
  against a throwaway database with `curl`: a lower-cased member, a repeated
  email answering `already_exists`, a bad role and a display name answering
  `invalid_argument`, an unknown organization answering `not_found`, and a list
  that holds only its own tenant's member.
  ([`f7e0593`](https://github.com/RISHII7/pulse/commit/f7e0593))

###### Gateway members: [#19](https://github.com/RISHII7/pulse/pull/19) (`feature/gateway-members`)

The public door learns about members.

- **The API reaches the member service**: `API` holds a `MemberServiceClient` and
  `gateway.New(log, orgs, members)` takes it. `cmd/gateway` builds it with
  `rpc.NewClient` for the same `IDENTITY_URL`, so it carries the request ID, logs
  failures and gives up after 2 seconds. No behaviour changes.
  ([`7646910`](https://github.com/RISHII7/pulse/commit/7646910))
- **Member routes**: `POST /v1/organizations/{org}/members` answers 201 and
  `GET /v1/organizations/{org}/members` answers 200 with `{"members": [...]}`,
  oldest first and never `null`. The public `member` JSON has `id`, `email`, `role`
  and `created_at`. The strict body decoder and the error mapping are shared with
  organizations, so a repeated email is 409, an unknown organization 404 and a bad
  body 400, and nothing from the inside reaches the caller. The organization comes
  from the URL for now, and the code says so. Verified with identity and the
  gateway running on a throwaway database.
  ([`81a662a`](https://github.com/RISHII7/pulse/commit/81a662a))
- **`api/gateway.http`**: a second organization, Ada joining Acme, Hank joining
  Globex, and a list of each organization's members.
  ([`0b6ee41`](https://github.com/RISHII7/pulse/commit/0b6ee41))

###### Row-level security: [#20](https://github.com/RISHII7/pulse/pull/20) (`feature/row-level-security`)

The second wall: the database refuses a query that crosses tenants, even when the
code forgets to filter.

- **Row-level security on `members`** (migration `00003`): `ENABLE` and `FORCE ROW
  LEVEL SECURITY`, and one policy, `tenant_isolation`, comparing every row's
  `tenant_id` with the `app.tenant_id` that `tenant.InTx` sets for the
  transaction. `USING` decides which rows a statement sees, updates or deletes,
  and `WITH CHECK` decides which rows it may write, so another tenant's row cannot
  be inserted and a row cannot be moved to another tenant. Both fail with SQLSTATE
  `42501`. `FORCE` applies the policy to the table's owner too. The setting is read
  without `missing_ok`, so a query that never said whose data it wants fails
  instead of returning all the rows or none. Verified on a throwaway database as
  `identity_app`: before the migration a query without a `WHERE` returned Acme's
  and Globex's members, and after it that query fails, Acme sees only Ada, and
  Acme inserting a member for Globex is refused.
  ([`f87c007`](https://github.com/RISHII7/pulse/commit/f87c007))
- **`TestMembersDoNotLeak`**: runs `tenanttest.NoLeak` on `members` as the role the
  service uses. Acme tries to read, update and delete Globex's member, three ways
  to find it, and reaches nothing. Inserting a member for Globex and moving its own
  member to Globex are refused by Postgres. A query with no tenant fails, and each
  tenant still reads its own member. `TestMemberStore` remains the same wall,
  tested through the store. Both pass with the race detector.
  ([`5a21cdc`](https://github.com/RISHII7/pulse/commit/5a21cdc))

##### Tenant Context Everywhere: [#29](https://github.com/RISHII7/pulse/pull/29) (`feature/tenant-context-everywhere`)

The tenant is decided once, at the front door, and proved to every service with a
token it can check for itself. The gateway signs a short-lived token for each
request, the services verify it, the tenant comes out of the token and not out of
the request, and a service that forgets to ask for a token is caught by a test. It
is built from sub-features, each recorded below with its own pull request and
commit links.

###### Internal tokens: [#22](https://github.com/RISHII7/pulse/pull/22) (`feature/internal-tokens`)

`internal/platform/authn`: how one service proves to another who is calling.
Nothing uses it yet.

- **`Claims` and their context**: the tenant (the nil UUID when a call has none),
  the subject and the permissions. The verified claims and the signed token
  travel as two separate context values with their own unexported keys, so code
  can tell a verified caller from none and a service can pass the token on.
  ([`a7c0009`](https://github.com/RISHII7/pulse/commit/a7c0009))
- **Signing keys and the published key set**: Ed25519 keys, `ParseKey` from 32
  random bytes in base64, key IDs from a fingerprint of the public key, and the
  JWKS document (RFC 8037) at `/.well-known/jwks.json`, written by `ServeHTTP`
  and read back by `readKeys`, which keeps only well formed Ed25519 keys and
  refuses a document with none.
  ([`d3ac437`](https://github.com/RISHII7/pulse/commit/d3ac437))
- **`Signer` and `Verifier`**: EdDSA tokens with the issuer `pulse-gateway`, the
  audience `pulse-services`, a 60 second life and 5 seconds of clock leeway. The
  verifier accepts only EdDSA, so a token cannot choose its own algorithm. Adds
  `github.com/golang-jwt/jwt/v5` v5.4.0.
  ([`fd06f0a`](https://github.com/RISHII7/pulse/commit/fd06f0a))
- **Forgery tests**: an edited payload, an expired token, a key of an attacker's
  own, their key under ours, another audience or issuer, no expiry, HMAC with our
  public key as the secret, `none`, and garbage. Each must fail with its own
  specific error.
  ([`609b8d7`](https://github.com/RISHII7/pulse/commit/609b8d7))
- **JWKS round trip**: what the gateway publishes is what a service reads.
  ([`d5fa0e8`](https://github.com/RISHII7/pulse/commit/d5fa0e8))
- **`Remote`**: the gateway's keys as a service sees them. Fetched over HTTP and
  cached, fetched again only for an unknown key ID and at most once in 10 seconds,
  so a flood of made-up keys costs a fixed amount. A lock lets a hundred requests
  at a fresh service cause one fetch, and the fetch survives its first caller
  giving up. A fetch failure is `ErrNoKeys`, our failure and not the caller's.
  Keys already held keep working when the gateway is down.
  ([`83d30f1`](https://github.com/RISHII7/pulse/commit/83d30f1))
- **`Remote` test**: a hundred concurrent verifications cost one fetch, a new key
  costs one more after the window, 150 made-up keys over three windows cost three,
  and a gateway that is gone is `ErrNoKeys` for new keys only. The test owns the
  clock and never sleeps.
  ([`7125bb3`](https://github.com/RISHII7/pulse/commit/7125bb3))

###### Token settings: [#23](https://github.com/RISHII7/pulse/pull/23) (`feature/token-settings`)

The two settings that internal tokens need, each asked for only by the services that
use it.

- **`TOKEN_SIGNING_KEY` and `JWKS_URL`**: `Config.SigningKey` is the gateway's
  private key, 32 random bytes in base64, and has no default anywhere.
  `Config.JWKSURL` is where the gateway publishes the public half, and defaults in
  dev to `http://localhost:8080/.well-known/jwks.json`. `config.Signing` is the need
  of the service that signs, and `config.JWKS` of every service that checks. In prod
  each refuses to start without its setting and names it. A service that asks for
  neither is asked for neither.
  ([`603459e`](https://github.com/RISHII7/pulse/commit/603459e))
- **Tests**: prod without `TOKEN_SIGNING_KEY` fails naming it for `Signing`, and prod
  without `JWKS_URL` fails naming it for `JWKS`.
  ([`cc0c1f5`](https://github.com/RISHII7/pulse/commit/cc0c1f5))

###### Gateway signs tokens: [#24](https://github.com/RISHII7/pulse/pull/24) (`feature/gateway-signs-tokens`)

The gateway becomes the one place that decides who is calling.

- **Signing key, `Signer` and the published key set**: `cmd/gateway` asks for
  `config.Signing` and reads `TOKEN_SIGNING_KEY` with `authn.ParseKey`, and in dev
  makes itself a new key at every start so a laptop needs no secret. It serves
  `GET /.well-known/jwks.json`. `API` holds the signer, and the constructor is now
  `New(log, tokens, orgs, members)`.
  ([`9f5116c`](https://github.com/RISHII7/pulse/commit/9f5116c))
- **`identify`**: every public route runs behind it. It takes the tenant from the
  `{org}` in the path, which must be a UUID or the answer is 400 and identity is
  not called, signs a token for it with the subject `anonymous`, and puts the token
  in the request's context. A route with no organization, such as creating one, gets
  a token for no tenant. The tenant is still the URL's, which sessions will replace,
  and the code says so. What changes is that it is decided once, here.
  ([`085b43e`](https://github.com/RISHII7/pulse/commit/085b43e))
- **`TestIdentify`**: the token identity receives verifies with the gateway's own
  keys and names the tenant in the URL. A tenant smuggled in the body is refused
  with 400 before identity is called, and so is a path that is not a UUID. Run on its
  own, the gateway answers the key set with one Ed25519 key, answers 405 to a POST
  there, and answers 400 to a bad organization.
  ([`94c4d0e`](https://github.com/RISHII7/pulse/commit/94c4d0e))

###### RPC token checks: [#25](https://github.com/RISHII7/pulse/pull/25) (`feature/rpc-token-checks`)

The kit checks tokens, and services stop having to remember to.

- **`authenticate` and `bearer`**: a server lets a call in only with a valid
  `Authorization: Bearer` token, and puts the verified claims, the signed token and
  the tenant into the context. The caller is told one sentence, a valid internal
  token is required, and the log gets the real reason. When the gateway's keys cannot
  be fetched the answer is `unavailable`, which a caller may retry. A client sends
  the context's token, so a service passes its caller's token on as it came.
  ([`c4a5620`](https://github.com/RISHII7/pulse/commit/c4a5620))
- **The tenant in the log line** of every call that has one, and nothing when it has
  none.
  ([`1cba19b`](https://github.com/RISHII7/pulse/commit/1cba19b))
- **`HandlerOptions(log, tokens)` and `NewClient` use them**, in the order request
  ID, authenticate, logging. A handler built with the kit cannot leave the check
  out. `cmd/identity` asks for `config.JWKS` and builds a `Verifier` over
  `authn.NewRemote`.
  ([`5ac1f4b`](https://github.com/RISHII7/pulse/commit/5ac1f4b))
- **A handler that runs out of time answers `deadline_exceeded`**, as ours, and not an
  internal error, so a slow service down a chain becomes a 504 at the gateway.
  ([`8e77682`](https://github.com/RISHII7/pulse/commit/8e77682))
- **Tests**: a token for Acme reaches the handler with its tenant and subject, a
  token for no tenant reaches it with none, no token and a token nobody trusts never
  reach it, and the caller is never told why. A token passed through two services
  arrives at the second with the tenant unchanged. Unfetchable keys are
  `unavailable`. Verified with the gateway and identity running together: create,
  add and list answer 201, 201 and 200, identity fetches the keys once, a direct call
  with no token or a made-up token answers 401 with the same sentence, and the real
  reason is in identity's log.
  ([`e801a14`](https://github.com/RISHII7/pulse/commit/e801a14))

###### Tenant from the token: [#26](https://github.com/RISHII7/pulse/pull/26) (`feature/tenant-from-token`)

The tenant leaves the request: the contract has nowhere for a caller to say whose
data it wants.

- **Identity works for the token's tenant**: the member handler no longer parses
  `organization_id` or sets the tenant, and uses the one `authenticate` put in the
  context. A valid token with no tenant is `permission_denied` with `this call needs
  a tenant`, not `unauthenticated` (no token) and not `internal` (our failure).
  `TestMembersNeedATenant` runs on a store with no database, so a call that went as
  far as the database would panic.
  ([`f64fee9`](https://github.com/RISHII7/pulse/commit/f64fee9))
- **The gateway stops sending the tenant** in the request. The member routes send
  the email and the role, or nothing, and their status codes and JSON are unchanged.
  ([`69ab081`](https://github.com/RISHII7/pulse/commit/69ab081))
- **`buf` breaking rules go from `FILE` to `WIRE_JSON`**: the check guards what can go
  wrong in production, an old caller's message meeting a new service, since the
  compiler already catches a removed field in a repository that builds all its
  callers together.
  ([`af65a76`](https://github.com/RISHII7/pulse/commit/af65a76))
- **`organization_id` is removed from `AddMemberRequest` and `ListMembersRequest`**
  with `reserved` for the number and the name, so neither can be reused and an old
  caller's field is ignored. `buf lint` is clean, and `buf breaking` reports nothing
  with the new rules and reports exactly the two deleted fields with the old ones.
  ([`4ad9257`](https://github.com/RISHII7/pulse/commit/4ad9257))
- **Regenerated `members.pb.go`**, the only generated file that changes.
  Verified with the gateway and identity running together: two tenants each see only
  their own member, and a body that names another tenant answers 400.
  ([`762f893`](https://github.com/RISHII7/pulse/commit/762f893))

###### Every call needs a token: [#27](https://github.com/RISHII7/pulse/pull/27) (`feature/every-call-needs-a-token`)

A test that makes a forgotten token check impossible to merge.

- **`rpctest.RequireToken`**: walks the protobuf registry for every call of a
  proto package, posts an empty body to each with no token, and requires 401. It
  needs no list, because the contract is the list. A package with no calls fails, a
  handler that panics is reported as having run without a token, and a call meant to
  be open is listed by path and then required to really be open.
  ([`140587a`](https://github.com/RISHII7/pulse/commit/140587a))
- **`identity.Mount`**: one function that mounts every service of identity's
  contract behind one set of handler options. `cmd/identity` calls it, and no longer
  knows which services identity offers.
  ([`540591a`](https://github.com/RISHII7/pulse/commit/540591a))
- **`TestEveryCallNeedsAToken`**: runs `RequireToken` over `Mount` with nil stores,
  so a call that is let in cannot go unnoticed or do harm. Broken on purpose in an
  edit that was not committed, with the options left off the member service, it
  failed for both of its calls: `AddMember` answered 400 without a token and
  `ListMembers` panicked.
  ([`b5d91d9`](https://github.com/RISHII7/pulse/commit/b5d91d9))

###### The pulse command: [#28](https://github.com/RISHII7/pulse/pull/28) (`feature/pulse-token-command`)

A tool for the people who run Pulse.

- **`pulse token -tenant <organization id> [-sub <who>]`** signs an internal token
  and prints it, and nothing else, so a service can be called by hand with `curl`.
  It reads `TOKEN_SIGNING_KEY`, the gateway's own setting, and uses `authn`, so
  its tokens have the gateway's key ID, issuer, audience and 60 second life. The
  subject defaults to `operator`, to tell a call made by hand from one that came
  through the gateway as `anonymous`, and a token with no tenant is what the
  gateway signs for creating an organization. A bad tenant or key is one line on
  standard error and exit status 1. Verified with the gateway and identity
  running: a token for Acme lists its member, a token for a tenant with nobody
  lists none, and a token with no tenant answers `permission_denied`.
  ([`201cb5c`](https://github.com/RISHII7/pulse/commit/201cb5c))

#### Identity and Access epic: [#51](https://github.com/RISHII7/pulse/pull/51) (`epic/identity-and-access`)

Who a person is, and what they may do. This epic turns identity from a list of
organizations and members into a service people can sign up to and log in with, and
into one that decides what each of them may do. It brings accounts, sessions,
passwords and the cookie the gateway trusts; teams with roles and permissions that
every call is checked against; and a second factor and single sign-on through an
organization's own identity provider. It starts from `develop`, which already holds
the Foundations epic. Each feature below is recorded with its own pull request and
commit links.

##### Sign-up and Sessions: [#38](https://github.com/RISHII7/pulse/pull/38) (`feature/sign-up-and-sessions`)

A person can create an account, prove their email address, log in, stay logged in
with a cookie, log out and reset a forgotten password. The gateway decides the
tenant from the session and from nothing else. It is built from sub-features, each
recorded below with its own pull request and commit links.

###### Users, sessions and email links: [#31](https://github.com/RISHII7/pulse/pull/31) (`feature/users-sessions-and-email-links`)

The three tables an account stands on, the queries over them, and nothing that
calls those queries yet.

- **`users`** (migration `00004_users.sql`): `id` (UUIDv7), `email`, `password_hash`,
  `verified_at` (null until the address is proved) and `created_at`. A unique index
  on `lower(email)` makes `Ada@Acme.test` and `ada@acme.test` one person, enforced by
  the database. There is no `tenant_id` and no row policy: a person is not one
  organization's row. `members` gains a nullable `user_id` that references `users`
  (`ON DELETE CASCADE`, indexed), so a member added by email, who has not signed
  up, stays valid with no backfill. Its Down section drops the column, then the
  table.
  ([`03a7925`](https://github.com/RISHII7/pulse/commit/03a7925))
- **`sessions`** (`00005_sessions.sql`): one login, working in one organization.
  Keyed by `token_hash`, the SHA-256 of the token, because the token itself is never
  stored and a leaked table has nothing to replay. Holds `user_id`,
  `organization_id`, `created_at` and `expires_at`, both references `ON DELETE
  CASCADE`, with an index on `user_id` so ending every session of a user is a seek.
  No tenant policy, since a session is how the tenant is found.
  ([`14230a8`](https://github.com/RISHII7/pulse/commit/14230a8))
- **`email_tokens`** (`00006_email_tokens.sql`): one table for the links we email,
  hashed like a session token. `purpose` is checked to be `verify` or `reset`, so a
  link made for one cannot do the other. There is no `used_at`: using a link deletes
  it.
  ([`99ac6e6`](https://github.com/RISHII7/pulse/commit/99ac6e6))
- **Queries and generated code** (`queries/auth.sql`): `CreateUser`,
  `GetUserByEmail`, `SetPasswordHash`, `GetOrganizationBySlug`, `AddOwner`,
  `IsMember`, `CreateSession`, `GetSession`, `DeleteSession`, `DeleteUserSessions`,
  `CreateEmailToken`, `UseEmailToken` and `MarkVerified`. `GetSession` joins the
  user and drops expired rows in the query, and `UseEmailToken` is a
  `DELETE ... RETURNING`, so a link works once even when clicked twice at the same
  instant. `sqlc.yaml` maps nullable `uuid` to `*uuid.UUID` and nullable
  `timestamptz` to `*time.Time`. `identity.Member` gains `UserID`, because the store
  converts the generated row straight into it. `sqlc diff` is clean.
  ([`22756ce`](https://github.com/RISHII7/pulse/commit/22756ce))

###### Passwords, with argon2id: [#32](https://github.com/RISHII7/pulse/pull/32) (`feature/argon2id-passwords`)

A password becomes something we may store, in one small package.

- **`internal/identity/password`**: `Hasher` with `Hash`, `Verify` and
  `NeedsRehash`. Hashes are argon2id with a new 16-byte salt each time and a 32-byte
  key, written in the standard encoded form
  `$argon2id$v=19$m=65536,t=3,p=4$salt$key`. The cost and salt live in the string, so
  `Verify` uses the parameters the hash was made with, compares in constant time,
  and a later rise in cost breaks no old hash. `NeedsRehash` lets a login upgrade a
  hash made with other parameters. Anything that is not one of our hashes, such as
  another algorithm, zero passes or a bad salt, is `ErrMalformed`, so a corrupt row
  is not mistaken for a wrong password. `Default` is the second set RFC 9106
  recommends: 64 MiB, 3 passes, 4 threads.
  To keep memory bounded, a hasher holds one slot per hash allowed to run. A caller
  takes a slot before hashing, and one whose context ends while it waits gives up
  without taking the memory, so the cost is at most `atOnce` times 64 MiB however
  many people log in. Adds `golang.org/x/crypto` and, indirectly, `golang.org/x/sys`.
  ([`1497532`](https://github.com/RISHII7/pulse/commit/1497532))
- **Tests and a benchmark**: the encoded prefix, a fresh salt for the same password,
  seven `Verify` cases (right, wrong, empty, tampered key, and three strings that
  are not our hashes), an old hash that still verifies and asks to be rehashed, and
  a full hasher that makes a caller give up when its time runs out. One hash with
  the shipped parameters takes about 30 ms on the development machine.
  ([`0a139c3`](https://github.com/RISHII7/pulse/commit/0a139c3))

###### Redis and mail infrastructure: [#33](https://github.com/RISHII7/pulse/pull/33) (`feature/redis-and-mail-infrastructure`)

The shared plumbing identity needs to count logins and send email. Nothing uses it
yet.

- **Settings, each behind its own need**: `REDIS_URL`, `SMTP_ADDR`, `MAIL_FROM` and
  `PUBLIC_URL`, asked for only by a service that lists `config.Redis` or
  `config.Mail`. On a laptop they default to what Compose runs
  (`redis://localhost:6379`, `localhost:1025`, `hello@pulse.test`,
  `http://localhost:8080`). In prod nothing is guessed: a missing `REDIS_URL`, or any
  of the three mail values, stops the service from starting, and the mail message
  names all three because they only make sense together. `PUBLIC_URL` is the
  address of the gateway, where the links in emails point. `TestLoadNeeds` covers
  the prod case.
  ([`d910c7d`](https://github.com/RISHII7/pulse/commit/d910c7d))
- **`internal/platform/redis`**: `Open(ctx, url)` parses a `redis://` URL, connects
  with `go-redis` and pings before returning, closing the client on failure, so a
  service whose counters are down does not start and quietly stop counting. Adds
  `github.com/redis/go-redis/v9` and, indirectly, `cespare/xxhash` and
  `go.uber.org/atomic`.
  ([`10542b5`](https://github.com/RISHII7/pulse/commit/10542b5))
- **`redistest`**: `Open(t)` gives a test the Compose Redis, and skips with a reason
  when there is none, like `pgtest` does for Postgres.
  ([`929c200`](https://github.com/RISHII7/pulse/commit/929c200))
- **Compose**: `redis:8.12.0-alpine` with snapshots and the append-only file off, so
  it writes nothing to disk and a restart zeroes counters that only ever expire, with
  a `redis-cli ping` healthcheck. `axllent/mailpit:v1.34.1`, a mail server that
  delivers nothing, with SMTP on 1025 and the inbox, a web page and an API, on 8025.
  Both images are pinned to exact tags.
  ([`c2174a8`](https://github.com/RISHII7/pulse/commit/c2174a8))

###### Login throttle: [#34](https://github.com/RISHII7/pulse/pull/34) (`feature/login-throttle`)

Wrong guesses are counted where every copy of identity can see them. Nothing calls
it yet.

- **`Throttle`** (`internal/identity/throttle.go`): `Attempt(ctx, email, address)`
  counts one attempt against the email and against the address and returns how long
  to wait, or zero. `Forgive(ctx, email)` forgets an email's attempts after a good
  login. The limits are 5 per account and 20 per address in a 15 minute window. The
  address limit is higher because an office can share one address, and it catches a
  guesser rotating through accounts. A count is one `MULTI/EXEC` of `INCR`,
  `EXPIRE NX` and `PTTL`, so no attempt slips in between, and the window starts at
  the first attempt and is never extended: nobody is locked out longer than 15
  minutes from the first guess. Only a success forgives, and only the email's count.
  When Redis is down the throttle is off and says so in the log, because each guess
  still costs a full hash and a Redis outage should not become a login outage. A
  known trade-off: anybody can lock a known address out for up to 15 minutes.
  ([`8283324`](https://github.com/RISHII7/pulse/commit/8283324))
- **Tests** against the real Compose Redis: five attempts are allowed and the sixth
  waits about the whole window, another address does not give the account more
  guesses, `Forgive` resets it, and the 21st attempt from one address waits. With the
  client closed, six attempts all go through. No key is left behind.
  ([`5d1608f`](https://github.com/RISHII7/pulse/commit/5d1608f))

###### Email sending: [#35](https://github.com/RISHII7/pulse/pull/35) (`feature/email-sending`)

Identity can send a message with a link in it. Nothing calls it yet.

- **`Mailer`, `SMTPMailer` and two messages** (`internal/identity/mail.go`): `Mailer`
  is a one-method interface, so a notification service can take sending over later
  and only this file changes. `SMTPMailer` dials with the caller's context and puts
  its deadline on the connection, so a slow mail server cannot hold a request longer
  than the request's own time, and sends one UTF-8 HTML message through
  `net/smtp`, wrapping every failure as `mail: ...`. On a laptop it talks to Mailpit.
  It has no authentication and no TLS, so a real provider needs those added, or
  another `Mailer`, before prod can send. `verifyEmail` ("Welcome to Pulse") and
  `resetEmail` ("Reset your password") take the link and return the HTML. They say
  the confirmation link works once for 24 hours and the reset link once for one
  hour, the lifetimes the tokens are given.
  ([`787deea`](https://github.com/RISHII7/pulse/commit/787deea))

###### Sign-up and login in identity: [#36](https://github.com/RISHII7/pulse/pull/36) (`feature/identity-sign-up-and-login`)

Identity can say who a person is. It serves a new contract, `AuthService`, on top of
everything the earlier sub-features added.

- **The contract** (`proto/pulse/identity/v1/auth.proto`): `SignUp`, `LogIn`, `LogOut`,
  `LookupSession`, `VerifyEmail`, `RequestPasswordReset` and `ResetPassword`, and a
  `Session` message that carries the token once, when the session is made. A login
  names its organization by slug and carries the client's address, because failed
  logins are counted against both. The gateway is the only caller. `buf lint` and
  `buf breaking` are clean.
  ([`42bb0ff`](https://github.com/RISHII7/pulse/commit/42bb0ff))
- **Storage** (`auth_store.go`): `SignUp` writes the user, the organization and the
  owner membership in one transaction, running as the tenant it creates because
  `members` is behind the row policy, and tells a taken email from a taken slug by the
  constraint's name. `MemberOf` answers an unknown organization and a non-member the
  same way. `Session` ignores an expired session. `VerifyEmail` and `ResetPassword`
  each use up their link and make their change in one transaction. A reset also ends
  every session of the user and marks the address verified, because the link came out
  of their inbox.
  ([`7520213`](https://github.com/RISHII7/pulse/commit/7520213))
- **Shared validation and error codes** (`handler.go`): `validOrganization` is used by
  `CreateOrganization` and by sign-up, so both refuse the same names with the same
  words. `ErrEmailTaken` is `already_exists`. A session that is gone and a link that
  is used, expired or never ours are both `not_found`.
  ([`77ff998`](https://github.com/RISHII7/pulse/commit/77ff998))
- **`AuthHandler`, the generated code and the wiring**: sign-up needs an email that
  parses as a bare address (stored in lower case), a password of 12 to 128 characters
  and a valid organization, sends a verification email whose link works once for 24
  hours, and logs the new user in. Login gives one answer to every failure, "wrong
  email, password or organization", verifies a decoy hash for unknown emails so they
  take as long, refuses anything longer than a real email or password before it is
  counted or hashed, counts each attempt first and answers `resource_exhausted` with a
  `Retry-After` when there are too many, forgives the email's count on success,
  rehashes a password made with older parameters, and starts a session of seven days.
  A reset request is answered at once and the same for every email, and the work of
  finding the user and sending the message happens afterwards, so its timing says
  nothing. The reset link works once for one hour and leads to
  `PUBLIC_URL/reset-password`. Tokens are random (130 bits) and only their SHA-256 is
  kept. `Mount` takes the handler and serves `AuthService` behind the same token
  check, and `TestEveryCallNeedsAToken` now covers eleven calls. `cmd/identity` asks
  for the Redis and Mail needs, and builds a hasher that allows four hashes at once,
  256 MiB at most. The generated code and the mount are one commit because the token
  test fails for any generated call that nothing serves.
  ([`f59dc51`](https://github.com/RISHII7/pulse/commit/f59dc51))
- **Tests**, on the real Postgres with a cheap hasher, a limiter that never waits and
  an outbox for mail: all-or-nothing sign-up, six login cases that all fail the same
  way, rehash on login, sessions (a hash that is useless as a token, expiry, logout
  twice), a verification link that works once, and a reset that works once, is
  answered the same for an unknown address, and ends the old sessions.
  ([`22de6e5`](https://github.com/RISHII7/pulse/commit/22de6e5))

###### Gateway sessions: [#37](https://github.com/RISHII7/pulse/pull/37) (`feature/gateway-sessions`)

The gateway stops trusting the URL and starts trusting a session cookie, and the
feature becomes something a browser can use.

- **The caller on the log line** (`internal/platform/rpc`): the kit's log line gains
  the verified token's subject, read with `authn.From`, so a line reads who as well as
  which tenant and which request. It is an ID, never an email or a name.
  ([`3bb10c0`](https://github.com/RISHII7/pulse/commit/3bb10c0))
- **More statuses**: `unauthenticated` is 401, `permission_denied` is 403 and
  `resource_exhausted` is 429, and a `Retry-After` that a service attaches is copied
  to the response, so a throttled client is told how long to wait.
  ([`1737ae8`](https://github.com/RISHII7/pulse/commit/1737ae8))
- **Routes, session middleware and the cookie**: `POST /v1/signup`, `/v1/login` and
  `/v1/logout`, `GET /v1/verify-email`, `POST /v1/password-reset` and
  `/v1/password-reset/confirm` run before a session. `GET /v1/me`, `GET /v1/members`
  and `POST /v1/members` run with one, and adding a member needs a confirmed email.
  `identify` reads the cookie, asks identity whose session it is, and signs a token
  that names that user and that session's organization. It never reads the URL or the
  body for the tenant, and it is still the only place that decides it. The session
  token goes out in a cookie and nowhere else: `HttpOnly`, `SameSite=Lax`, `Path=/`,
  and in prod also `Secure` and named `__Host-pulse_session`, which the browser
  enforces. Everything sits behind `http.NewCrossOriginProtection`, so a request from
  another site that changes something is refused with 403. A reset request is
  answered 202 for every email, and a confirmed reset is 204. The gateway tests are
  rewritten around the new routes. **Removed:** the four `/v1/organizations` routes
  and the gateway's organization client. An organization is made by signing up, and
  identity still serves that contract.
  ([`e04e44e`](https://github.com/RISHII7/pulse/commit/e04e44e))
- **`api/gateway.http`** rewritten for the new routes: Ada signs up, two tenants each
  see only their own members, a cross-site post is refused, logout and login, a wrong
  password and an unknown email answered alike, and a password reset.
  ([`9a23d94`](https://github.com/RISHII7/pulse/commit/9a23d94))

##### Teams, Roles and Permissions: [#43](https://github.com/RISHII7/pulse/pull/43) (`feature/teams-roles-and-permissions`)

A team is more than a list of members. Every call now says in its own contract who
may make it, one place in the server kit enforces that, and a person gets what their
role allows: no more and no less. Nobody is added to a team, they are invited and they
accept. An organization can make roles of its own, nobody can hand out a role that
can do more than their own, and the last owner stays. It is built from sub-features,
each recorded below with its own pull request and commit links.

###### Permission catalog: [#39](https://github.com/RISHII7/pulse/pull/39) (`feature/permission-catalog`)

The words the rest of the feature is written in, and nothing that uses them yet.

- **`proto/pulse/authz/v1/options.proto`** and its generated code: two options on an
  RPC. `(pulse.authz.v1.requires) = "members:invite"` names the permission a caller's
  token must carry, and `(pulse.authz.v1.open) = true` marks a call that asks for none
  on purpose, such as sign-up and login. The rule sits in the contract, next to the
  call it protects, so the server kit can enforce it in one place, a test can walk
  every RPC and check it against every role, and a reviewer reads the rule in the same
  diff as the call. The options live in their own package because every service will
  use them, with field numbers 50001 and 50002, in the range protobuf keeps for
  extensions private to one organization.
  ([`c38a076`](https://github.com/RISHII7/pulse/commit/c38a076))
- **`internal/platform/authz`**: the ten permissions as constants (`members:read`,
  `members:invite`, `members:remove`, `roles:manage`, `monitors:read`,
  `monitors:write`, `billing:read`, `billing:manage`, `apikeys:manage`, `audit:read`),
  with `All` and `Known`. The three built-in roles are code and not rows: `owner` has
  all ten, `admin` all but `billing:manage`, and `member` has `members:read`,
  `monitors:read` and `monitors:write`. A new service's permission therefore reaches
  every owner with the deploy and needs no migration. `BuiltIn` returns a copy, so a
  caller cannot change a role through the slice they were handed. `Covers` reports
  whether one set of permissions includes another, and `RuleOf` reads the rule an RPC
  declares, reporting false for an RPC that declares none or both. A test holds the
  whole permission-by-role table written out by hand, so changing a role takes two
  edits that a reviewer sees together.
  ([`73bb8c6`](https://github.com/RISHII7/pulse/commit/73bb8c6))

###### Roles and invitations schema: [#40](https://github.com/RISHII7/pulse/pull/40) (`feature/roles-and-invitations-schema`)

The two tables the feature stands on, and nothing that uses them yet.

- **`roles`** (migration `00007_roles.sql`): the roles an organization makes beyond
  `owner`, `admin` and `member`, which are code and not rows. `id` (UUIDv7),
  `tenant_id`, `name`, `permissions text[]` and `created_at`. A name is unique within
  an organization, so two organizations can each have a `team-lead`. A second unique
  constraint on `(tenant_id, id)` lets other tables point at a role and its tenant
  together. The table is behind the same `tenant_isolation` row policy as `members`,
  forced, so an unset tenant is an error. `members.role` stops being `NOT NULL` and
  `members` gains a nullable `role_id`. A member has a built-in role by name or one of
  the organization's own by ID, never both and never neither
  (`members_one_role`), and the foreign key is the pair `(tenant_id, role_id)`, so no
  member can hold another organization's role. Existing rows already have a role and
  no `role_id`, so there is no backfill. The migration steps out of
  `FORCE ROW LEVEL SECURITY` for the moment Postgres validates the existing rows as
  the table's owner, and forces it again before it ends, in the migration's one
  transaction. Its Down section drops the constraints, the column and the table.
  ([`3eef6fd`](https://github.com/RISHII7/pulse/commit/3eef6fd))
- **`invitations`** (`00008_invitations.sql`): a seat waiting for one address. It keeps
  the SHA-256 of the token in the emailed link and never the token, and accepting
  deletes the row, so a link works once. One invitation per address in an
  organization (`UNIQUE (tenant_id, email)`), so inviting again replaces the link.
  `invited_by` references `users` and cascades. The role is written like a member's,
  with the same one-of check and the same composite foreign key, so a role that a
  pending invitation still has cannot be deleted. The table is behind the tenant row
  policy. Both migrations were applied, taken down and applied again on a scratch
  database with no error.
  ([`d8309df`](https://github.com/RISHII7/pulse/commit/d8309df))

###### Permission checks: [#41](https://github.com/RISHII7/pulse/pull/41) (`feature/permission-checks`)

The tools that enforce and test a permission, built ahead of the rules they enforce.

- **A permission matrix** (`rpctest.Matrix`): calls every RPC of a proto package once
  as `owner`, `admin`, `member` and as somebody with no permissions, and fails unless
  each is refused exactly when the contract asks for a permission the caller lacks.
  It walks the protobuf registry, so it needs no list and a new RPC is in the test the
  day it exists. A call counts as refused only when it answers 403 and the message
  names the permission the contract asked for. An RPC whose contract declares no rule,
  or both, or a permission Pulse does not have, fails by name. When everything passes
  it logs the table of who may do what. `RequireToken` was refactored onto the same
  helpers (`methods`, `procedure`, `post`) with no change in what it does.
  ([`8706977`](https://github.com/RISHII7/pulse/commit/8706977))
- **`serveMux`** (`internal/platform/rpc`): a test helper that mounts any handlers
  behind the kit's real handler options on a real h2c server, and returns everything
  the kit logged. `serve` is now a wrapper over it.
  ([`bc4013a`](https://github.com/RISHII7/pulse/commit/bc4013a))
- **The `authorize` interceptor** (`internal/platform/rpc/authorize.go`): the one place
  in Pulse where a permission is checked. It reads the rule an RPC declares with
  `authz.RuleOf`. A contract with no rule, or both, is refused for everybody, even a
  caller with every permission, and logged as `rpc has no rule`. An open RPC runs, and
  so does a call whose verified token carries the permission. Any other call is
  `permission_denied` with the message `this needs the permission ...`, and the log
  line `rpc denied` has the procedure, the missing permission, the subject, the tenant
  and the request ID. It is not installed yet: enforcing a rule an RPC has not
  declared would refuse that RPC, so a later sub-feature turns it on with the
  contracts.
  ([`60e579f`](https://github.com/RISHII7/pulse/commit/60e579f))
- **`pulse token -can`** (`cmd/pulse`): `-can members:read,members:invite` puts
  permissions in a hand-signed token. Without the flag the token carries none, as
  before, and the flag is not checked against Pulse's list.
  ([`f1eec0a`](https://github.com/RISHII7/pulse/commit/f1eec0a))

###### Teams, roles and invitations: [#42](https://github.com/RISHII7/pulse/pull/42) (`feature/teams-roles-and-invitations`)

Nobody is added to a team: they are invited, and they join by accepting. A person can
do exactly what their role allows, and the contract of every call says who may make it.

- **Organizations are open** (`organizations.proto`): `CreateOrganization` and
  `GetOrganization` carry `(pulse.authz.v1.open) = true`, because they come before an
  organization has anybody in it. An open call still needs a token that is ours. The
  generated code is regenerated.
  ([`3a29e05`](https://github.com/RISHII7/pulse/commit/3a29e05))
- **The invitation email** (`mail.go`): names the organization and who invited you, has
  one link that works once for seven days, and escapes everything a person typed.
  ([`49191f8`](https://github.com/RISHII7/pulse/commit/49191f8))
- **409 for a conflict** (gateway `errors.go`): `failed_precondition`, which identity
  answers when a request is fine and the state it would leave is not, becomes 409.
  Unmapped, it would have been a 500.
  ([`bf19487`](https://github.com/RISHII7/pulse/commit/bf19487))
- **Teams, roles and invitations, end to end**, as one commit because none of it
  compiles or passes without the rest. The generated `MemberService` has no
  `AddMember`, and the permission check refuses a call whose contract declares no rule.
  - *Contracts*: `MemberService` is rewritten as `ListMembers`, `InviteMember`,
    `ListInvitations`, `RevokeInvitation`, `ChangeRole` and `RemoveMember`, each with
    the permission it needs. A new `RoleService` has `ListRoles`, `CreateRole`,
    `UpdateRole` and `DeleteRole`. Every `AuthService` call is open, `AcceptInvitation`
    is new, and `Session` carries the user's role and permissions.
  - *Storage*: members are read with their role's name and permissions through a join.
    `ChangeRole` and `RemoveMember` lock the owners' rows and refuse to leave none, so
    two owners demoting each other at once take turns. Removing a member ends their
    sessions in that organization only. A session's role and permissions are read at
    every lookup and never stored, so a change applies on the next request.
    `UseInvitation` is a `DELETE ... RETURNING` that ignores an expired row, so a link
    works once. Accepting creates a verified account when there is none, and the
    membership, in one transaction.
  - *Handlers*: `mayGive` is the rule that nobody hands out more than they have, for
    inviting, making a role, changing a role and removing a member. Role names are 2
    to 40 lowercase letters, digits and single dashes, and a built-in name cannot be
    taken. An address that already has an account is told to log in and accept from
    there. The last owner and a role still in use are `failed_precondition`.
  - *Enforcement*: `HandlerOptions` installs `authorize` after `authenticate`. From
    here a call needs the permission its contract names.
  - *Gateway*: routes for members, role changes, removal, invitations (list, send,
    revoke, accept) and roles. `POST /v1/members` is gone. Accepting works with or
    without a session cookie, and a new account gets a session. `identify` signs the
    session's permissions into the internal token, and `/v1/me` shows the role and
    permissions.
  - *Tests*: the member tests are rewritten around invitations, the last owner and
    tenant isolation, the gateway tests around the new routes, and a permission matrix
    mounts the real handlers on the real database and calls every RPC as owner, admin,
    member and nobody.
  ([`69cfeed`](https://github.com/RISHII7/pulse/commit/69cfeed))
- **Role tests**: a role is made with its name and permissions checked, a permission
  listed twice is kept once, a built-in name and a taken name are `already_exists`,
  and a misspelled permission is refused. One role is followed through its life: it
  gives a member a permission on their next request, loses it for everybody at once,
  and cannot be deleted while a member or a waiting invitation has it. Another
  organization cannot use, change or delete it.
  ([`c04aab4`](https://github.com/RISHII7/pulse/commit/c04aab4))
- **Interceptor tests**: a call needs exactly the permission its contract names, among
  others or alone, and the caller is told which one is missing while the log says who
  asked. A call with no rule is refused even for a caller with every permission.
  ([`b77edea`](https://github.com/RISHII7/pulse/commit/b77edea))
- **`api/gateway.http`** rewritten for the new routes.
  ([`899ce59`](https://github.com/RISHII7/pulse/commit/899ce59))

##### Two-Factor and Single Sign-On: [#50](https://github.com/RISHII7/pulse/pull/50) (`feature/two-factor-and-single-sign-on`)

A password is no longer the only way in. A person can turn on a second factor, a code
from an authenticator app that changes every thirty seconds, with recovery codes for
the day the phone is gone. An organization can connect its own identity provider over
OpenID Connect, so its people log in with the account they already have at work, and it
can require that provider, so a password no longer opens the organization. It is built
from sub-features, each recorded below with its own pull request and commit links.

###### Second factor and single sign-on schema: [#45](https://github.com/RISHII7/pulse/pull/45) (`feature/second-factor-and-sso-schema`)

The storage the feature stands on, and nothing that uses it yet.

- **`sso:manage`** (`internal/platform/authz`): an eleventh permission, "connect an
  identity provider, and require it". The `owner` has it, and the built-in `admin` is
  now every permission except `billing:manage` and `sso:manage`, because whoever holds
  it decides how everybody else logs in. A custom role can hold it only if the person
  making the role does. The table of who may do what, written out by hand in the test,
  gains its row.
  ([`11df320`](https://github.com/RISHII7/pulse/commit/11df320))
- **`totp_secrets` and `recovery_codes`** (migration `00009_two_factor.sql`): one secret
  per user, kept for the user and not for an organization, so it has no `tenant_id`
  and no row policy. `confirmed_at` stays null until a first code from the person's app
  has been seen, so a secret that was never finished does not count and cannot lock
  anybody out. `last_step` is the last accepted thirty-second step, and a code is only
  accepted for a later one, so it works once. Recovery codes keep only their SHA-256 and
  are deleted when used. The secret is stored as it is, and the migration says so. Its
  Down section drops both tables, and the Up, Down and Up again were run on an empty
  database with no error.
  ([`a4b1a06`](https://github.com/RISHII7/pulse/commit/a4b1a06))
- **`sso_connections` and `sso_identities`** (`00010_sso.sql`): one connection per
  organization with the provider's issuer, the client id and secret, the role a person
  gets at their first login (a built-in role by name or one of the organization's own
  by ID, never both and never neither, with the same composite foreign key as a member's
  role), and `enforced`. An identity is a provider's own stable subject for a person,
  unique within an organization, so a person is recognised by that and not by an
  address. Both tables are behind the tenant row policy. The client secret is stored as
  it is, and the migration says so. Applied, taken down and applied again with no error.
  ([`95f75f6`](https://github.com/RISHII7/pulse/commit/95f75f6))
- **Queries and generated code** (`two_factor.sql`, `sso.sql`): `StartTOTP` replaces a
  secret that was never confirmed and leaves a confirmed one, `UseTOTPStep` is one
  `UPDATE ... WHERE last_step < $2` so two requests with the same code cannot both win,
  recovery codes are inserted as an array and deleted by hash, and the connection is
  read with its default role's permissions joined from `roles`. `CreateSSOUser` makes a
  verified user with an empty password hash, which matches nothing, and
  `EndMemberSessions` ends every session in an organization except its owners'.
  `sqlc diff` is clean.
  ([`77a75af`](https://github.com/RISHII7/pulse/commit/77a75af))
- **Tenant test**: `sso_connections` and `sso_identities` join the table that
  `TestTenantTablesDoNotLeak` attacks eight ways each as the application's own role:
  read by ID, by tenant and by scanning everything, update, delete, insert for another
  tenant, move a row to another tenant, and no tenant at all.
  ([`1c235c7`](https://github.com/RISHII7/pulse/commit/1c235c7))

###### Second factor and single sign-on stores: [#46](https://github.com/RISHII7/pulse/pull/46) (`feature/second-factor-and-sso-stores`)

The code that reads and writes those tables, and the places that had to know about them.
Nothing calls it yet.

- **A stash for a few minutes** (`internal/identity/stash.go`): `Put`, `Get`, `Take` and
  `Drop` over Redis, holding a login that is waiting for its code, or a browser that is
  away at an identity provider. `Take` is `GETDEL`, so what it returns it returns once.
  A value is keyed by the SHA-256 of the token somebody holds for it, and by its kind,
  so a copy of Redis is as useless as a copy of the sessions table.
  ([`36eb38f`](https://github.com/RISHII7/pulse/commit/36eb38f))
- **The second factor** (`two_factor_store.go`): `User`, `StartTOTP` (replaces a secret
  that was never confirmed, and is `ErrTwoFactorOn` for one that was), `TOTP`,
  `UseTOTPStep` and `UseRecoveryCode` (each one statement, so a code works once),
  and `ConfirmTOTP`, which uses the step, confirms the secret and stores the recovery
  codes in one transaction.
  ([`97bd475`](https://github.com/RISHII7/pulse/commit/97bd475))
- **Single sign-on** (`sso_store.go`): `SetSSO` (enforcing it ends the sessions of
  everyone who is not an owner, in the same transaction), `SSO`, `RemoveSSO`, `SSOOf`
  (an organization without a connection and one that does not exist look the same),
  `PasswordAllowed` (an owner keeps a password, so a provider that is down cannot lock
  an organization out) and `SSOLogin`, which finds or creates the user, ties the
  provider's subject and adds the membership in one transaction. An address that has an
  account elsewhere is `ErrAccountExists`, not a takeover.
  ([`4643d66`](https://github.com/RISHII7/pulse/commit/4643d66))
- **Invitations** (`auth_store.go`): accepting an invitation as a new user is refused with
  `ErrSSORequired` in an organization that requires single sign-on, because it would
  create a password that does not open it.
  ([`1974094`](https://github.com/RISHII7/pulse/commit/1974094))
- **Statuses** (`handler.go`): `ErrTwoFactorOn` and `ErrAccountExists` are 409,
  `ErrNoUser` and `ErrNoSSO` are 404, `ErrNoSecret` is 412, `ErrSSORequired` is 403, and
  `ErrBadCode` and `ErrNotStashed` are 401.
  ([`34f760c`](https://github.com/RISHII7/pulse/commit/34f760c))

###### A development identity provider: [#47](https://github.com/RISHII7/pulse/pull/47) (`feature/dex-identity-provider`)

Single sign-on needs a provider to sign in with. Dex plays a customer's, on this
laptop.

- **Its configuration** (`deploy/dex/config.yaml`): a pretend company, Acme, at
  `http://localhost:5556/dex`, with its state in memory and no approval screen. Pulse is
  a client of it with the ID `pulse`, a development secret and one allowed redirect, the
  gateway's callback. Two people work there, `grace@acme.test` and `ada@acme.test`,
  with a fixed user ID each, which is the subject Pulse will know them by.
  ([`9a923e3`](https://github.com/RISHII7/pulse/commit/9a923e3))
- **A `dex` service** (`docker-compose.yml`): the image `dexidp/dex:v2.46.1`, pinned,
  with the configuration mounted read-only, port 5556 published, and a health check on
  its own `/dex/healthz`.
  ([`6885383`](https://github.com/RISHII7/pulse/commit/6885383))

###### Second factor and single sign-on in the identity service: [#48](https://github.com/RISHII7/pulse/pull/48) (`feature/two-factor-and-sso-identity`)

The identity service learns both ways in, besides a password.

- **`pulse totp <secret>`** (`cmd/pulse`): prints the six digits an authenticator app would
  show right now, so a second factor can be tried from a terminal. It brings
  `github.com/pquerna/otp` into `go.mod`.
  ([`d2b73e6`](https://github.com/RISHII7/pulse/commit/d2b73e6))
- **The service** (`auth.proto`, `sso.proto`, `two_factor.go`, `sso.go`, `auth.go`): five
  new calls on `AuthService`, all open to a caller with no permission, and a new
  `SSOService` that requires `sso:manage`.
    - **A second factor.** `EnrollTOTP` makes a secret and the `otpauth://` address for a QR
      code, and `ConfirmTOTP` turns it on with a first code and returns ten recovery codes,
      once. A code is right for the step it was made for and one step either side, and
      only the first time. A `LogIn` with the right password and two-factor on answers
      with a pending token, good for five minutes, and `FinishLogIn` turns it into a
      session with six digits or a recovery code. Guesses at a code are counted on the
      same limits as guesses at a password, and the organization is asked again whether it
      still takes passwords.
    - **Single sign-on.** `StartSSO` sends a browser to the organization's provider with a
      state, a nonce and a PKCE challenge. `FinishSSO` spends the state, trades the code
      for an ID token, verifies it, and only then reads the email, which the provider must
      have verified. What a provider says goes to the log, and a caller hears "isn't
      answering" or "doesn't check out".
    - **The connection.** `GetConnection` never returns the client secret. `SetConnection`
      refuses an issuer that is not `https` (except `localhost` in development), a role the
      caller cannot give, and an address where nothing speaks OpenID Connect.
      `RemoveConnection` makes passwords work again.
    - **Wiring and dependencies.** `NewAuthHandler` takes a stash, `Mount` takes the SSO
      handler, and `go.mod` gains `go-oidc`, `oauth2` and `go-jose`.
  ([`67e2f4b`](https://github.com/RISHII7/pulse/commit/67e2f4b))
- **Tests of the second factor**: the steps a code is right for, the whole life of a second
  factor from secret to last recovery code, and the counting of guesses.
  ([`217f41d`](https://github.com/RISHII7/pulse/commit/217f41d))
- **Tests of single sign-on**, against a provider that lives in the test: seven ID tokens
  that must each be refused, a first login and an account that follows its subject,
  enforcement that logs everyone out but the owners, and what an owner may type.
  ([`288b229`](https://github.com/RISHII7/pulse/commit/288b229))

###### Second factor and single sign-on in the gateway: [#49](https://github.com/RISHII7/pulse/pull/49) (`feature/two-factor-and-sso-gateway`)

The door a browser knocks on learns both ways in.

- **A login in two steps** (`internal/gateway/auth.go`): when a password is right and the
  account has a second factor, `POST /v1/login` answers `202` with
  `{"second_factor": "totp", "pending_token": "..."}` and no cookie. `POST /v1/login/code`
  takes the token and a code and sets the session cookie only when the code is right.
  `POST /v1/two-factor` and `/confirm` turn two-factor on, for somebody logged in.
  ([`fdf038c`](https://github.com/RISHII7/pulse/commit/fdf038c))
- **Single sign-on** (`sso.go`, `gateway.go`, `cmd/gateway`): `GET`, `PUT` and `DELETE`
  `/v1/sso` for an organization's connection, which never show the client secret.
  `GET /v1/sso/{slug}/start` sends the browser to the provider and sets the `pulse_sso`
  state cookie (`HttpOnly`, `SameSite=Lax`, `Secure` in production, path `/v1/sso/`, ten
  minutes). `GET /v1/sso/callback` refuses with `403`, without asking identity, a browser
  that has no cookie, another login's cookie or no state, and otherwise sets the session
  cookie, clears the state cookie and moves on with `303` so that the code does not stay
  in the address bar. Two small pages stand in for a frontend: the one where a login
  begins and the one where it ends. `New` takes the `SSOServiceClient`.
  Tests: `TestLoginInTwoSteps` and `TestSSOState`.
  ([`c9e4ec1`](https://github.com/RISHII7/pulse/commit/c9e4ec1))
- **`api/sso-login.sh`**: plays a browser through single sign-on with curl, and stops one
  step before the callback, to do it by hand or to see it refused.
  ([`2aa2ccc`](https://github.com/RISHII7/pulse/commit/2aa2ccc))
- **`api/gateway.http`**: now tells the story of a second factor and of single sign-on.
  ([`ddd2e2a`](https://github.com/RISHII7/pulse/commit/ddd2e2a))

#### Events and Background Work epic: [#84](https://github.com/RISHII7/pulse/pull/84) (`epic/events-and-background-work`)

How services tell each other what happened, and the work that happens because of it,
without a request to wait on. This epic starts from `develop`, which already holds the
Foundations epic and the Identity and Access epic. It brings four features. Events you can
trust: events that travel through NATS JetStream and are neither lost nor handled twice,
and a service that listens. Monitors and checks: the product itself, monitors of a
customer's addresses and the checks of them, behind a guard that lets Pulse connect to
public addresses only. Scheduling checks at scale: checks that run by themselves, on as
many probers as are started, from a work queue that retries what failed and parks what
cannot be done. Fair scheduling and housekeeping: a scheduler that shares the probers
between organizations and keeps the queue short, and a sweeper that clears the outbox.
Each feature below is recorded with its own pull request and commit links.

##### Events You Can Trust: [#58](https://github.com/RISHII7/pulse/pull/58) (`feature/events-you-can-trust`)

A service can say that something happened, and another service can act on it, without
either waiting for the other and without losing the event or acting on it twice. Events
travel through NATS JetStream in an envelope that names the organization they belong to.
The service that publishes writes the event into an outbox in the same transaction as
the change, and a relay publishes it afterwards, so an event exists when its change
does. The service that listens records each event it has handled in the same
transaction as its own work, so a second delivery changes nothing. The first event is
`OrganizationCreated`, and the first listener sends the owner a welcome email. It is
built from sub-features, each recorded below with its own pull request and commit links.

###### Event contracts: [#52](https://github.com/RISHII7/pulse/pull/52) (`feature/event-contracts`)

The shape of an event, and the first one. Nothing imports them yet.

- **The envelope** (`proto/pulse/events/v1/envelope.proto`): what every event travels in.
  `id` is a UUIDv7, and a consumer that has seen it has seen the event. `type` is the
  subject it was published on, which says which message is in the payload. `tenant_id`
  is the organization it belongs to: background work has no request and no token, so
  this is where it learns whose event it holds. `time` is when it happened, which can be
  long before it is delivered. `payload` is the bytes of the event's own message. It is
  in a package of its own, because it belongs to every service.
  ([`6111b62`](https://github.com/RISHII7/pulse/commit/6111b62))
- **`OrganizationCreated`** (`proto/pulse/identity/v1/events.proto`): published on
  `pulse.identity.organization.created` when somebody signs up and a new tenant exists.
  It carries the organization's ID, name and slug, and the owner's ID and email address.
  The file states the rule for every event after it: an event may be kept for a long
  time, so no token, no link and no password ever goes into one. `buf generate` into an
  empty directory reproduces both generated files.
  ([`dfb04bc`](https://github.com/RISHII7/pulse/commit/dfb04bc))

###### NATS in the stack: [#53](https://github.com/RISHII7/pulse/pull/53) (`feature/nats-infrastructure`)

The broker, and the setting that points to it. Nothing uses either yet.

- **A `nats` service** (`docker-compose.yml`): `nats:2.15.3-alpine`, pinned, with JetStream
  on and its store in `/data`. A plain NATS subject forgets a message the moment nobody is
  listening, and a JetStream stream keeps it until it is acknowledged. Port 4222 is where
  services connect, 8222 is the server's own monitoring page, and the health check asks
  its `/healthz`. The lists of the services that were there already gain a space inside
  their brackets, and their values are unchanged.
  ([`4dda65a`](https://github.com/RISHII7/pulse/commit/4dda65a))
- **`NATS_URL`** (`internal/platform/config`): `Config.NATSURL` and a `config.NATS` need,
  next to `Redis` and `Mail`. It defaults to `nats://localhost:4222` on a laptop, and in
  prod a service that needs it and has none fails at start-up with the other missing
  settings.
  ([`abc9ed9`](https://github.com/RISHII7/pulse/commit/abc9ed9))

###### Background work in the server: [#54](https://github.com/RISHII7/pulse/pull/54) (`feature/server-background-tasks`)

A service can run something all the time next to its HTTP server.

- **`Server.Go(name, run)`** (`internal/platform/server`): registers a piece of background
  work, such as a relay or a consumer. `Run` starts every task beside the listener, and
  the server and its tasks stop together, whichever goes first. A normal stop shuts the
  HTTP server down and then waits for every task to return. A task that fails stops the
  whole service, and `Run` returns its error with the task's name, so a relay that has
  died cannot sit behind a `/healthz` that still says "ok". A service with no tasks
  behaves as before.
  ([`2ece88b`](https://github.com/RISHII7/pulse/commit/2ece88b))

###### The events package: [#55](https://github.com/RISHII7/pulse/pull/55) (`feature/events-package`)

The one package every service publishes and listens with. Nothing calls it yet.

- **A connection and a stream** (`internal/platform/events/events.go`): `Connect` returns a
  `Bus` without waiting for NATS, and retries for as long as the service runs, so a
  service starts with the broker away. It keeps no reconnect buffer: while NATS is away a
  publish fails at once, because the outbox and not memory is the copy of an event. One
  stream, `PULSE`, holds every `pulse.>` subject, with file storage, thirty days and a
  two-minute duplicate window. `encode` and `decode` wrap an event in the envelope, and a
  reader refuses an envelope with no ID or no tenant. `publish` waits until JetStream has
  stored the event and sends its ID as `Nats-Msg-Id`, so a repeat is dropped. It brings
  `nats.go` into `go.mod`.
  ([`dbc2e7c`](https://github.com/RISHII7/pulse/commit/dbc2e7c))
- **An outbox and a relay** (`outbox.go`): `Add` writes an event into the service's outbox
  inside the caller's transaction, with the transaction's own tenant, so an event exists
  when its change does and never if it rolls back. A `Relay` publishes the outbox, a
  hundred rows at a time with `FOR UPDATE SKIP LOCKED` so two relays do not collide, marks
  what went out in the same transaction, and never gives up on a row. `LISTEN`/`NOTIFY`
  wakes it, and a lost notification costs five seconds. Rows leave in order of their IDs,
  and the code says that this is not a promise of order.
  ([`e481f3d`](https://github.com/RISHII7/pulse/commit/e481f3d))
- **A consumer** (`consume.go`): a durable JetStream consumer for one subject.
  `Handle` records `(consumer, event id)` in `processed_events` in the same transaction as
  the handler's own writes, as the event's tenant, so an event is handled once however
  many times it is delivered. A failed event waits one, two, five and fifteen seconds
  for its next try, and after the fifth it is parked with a reason. One that cannot be
  read is parked at once.
  ([`5fefe18`](https://github.com/RISHII7/pulse/commit/5fefe18))
- **Tests**: `TestEnvelope` and `TestEnvelopeNeedsATenant`, and `natstest.Connect`, which
  gives integration tests the Compose NATS and skips them, saying why, when there is none.
  ([`0645fea`](https://github.com/RISHII7/pulse/commit/0645fea))

###### Identity publishes through an outbox: [#56](https://github.com/RISHII7/pulse/pull/56) (`feature/identity-outbox`)

Identity becomes a publisher.

- **The `outbox` table** (migration `00011_outbox.sql`): where an event waits, with a
  UUIDv7 `id`, the `tenant_id`, the `type`, the `payload`, `created_at` and a
  `published_at` that is null until the relay has sent it. A partial index holds only the
  rows that still wait. There is no row policy, on purpose, because the relay publishes for
  every tenant. What protects it is that no query of ours reads it and that `identity_app`
  can add a row and mark one published and nothing else: `UPDATE` and `DELETE` are
  revoked, and `UPDATE` is granted back on `published_at` alone. Applied, taken down and
  applied again on an empty database with no error.
  ([`63ddc3f`](https://github.com/RISHII7/pulse/commit/63ddc3f))
- **A sign-up announces itself** (`auth_store.go`, `auth_test.go`): in the transaction that
  creates the user, the organization and the owner's membership, `SignUp` adds an
  `OrganizationCreated` event through `events.Add`, so the two cannot disagree and `SignUp`
  never waits for NATS. The test helper's cleanup marks its tenant's event published, so
  nothing it made can be sent later.
  ([`f733d5a`](https://github.com/RISHII7/pulse/commit/f733d5a))
- **Tests** (`outbox_test.go`): an event is gone with a rollback and exists once after a
  commit, a sign-up that works leaves one event with the right contents and one that fails
  leaves none, the application's role cannot change or delete an event, two relays side by
  side publish 250 rows exactly once between them, and a committed event wakes a waiting
  relay within two seconds.
  ([`b318cc5`](https://github.com/RISHII7/pulse/commit/b318cc5))
- **The relay runs in the service** (`cmd/identity/main.go`): identity asks for
  `config.NATS`, connects a `Bus`, and registers the relay as background work. There is no
  readiness check for NATS, because identity serves without it and the outbox waits.
  ([`f441887`](https://github.com/RISHII7/pulse/commit/f441887))

###### The notify service: [#57](https://github.com/RISHII7/pulse/pull/57) (`feature/notify-service`)

The service on the other end, and the first consumer.

- **A database of its own** (`deploy/postgres/init.sql`): `notify_owner` owns it and runs
  migrations, `notify_app` owns nothing and runs the service, default privileges give the
  app role the rows of whatever the owner creates, and nobody else may connect. It runs
  only on a new Postgres volume. Checked on a throwaway container.
  ([`7c40a17`](https://github.com/RISHII7/pulse/commit/7c40a17))
- **`processed_events`** (`internal/notify/migrations/00001_processed_events.sql`): a primary
  key on `(consumer, event_id)`, the record that makes a consumer handle an event once.
  `cmd/migrate` knows `notify`, and `make migrate` runs `identity notify`. Applied, taken
  down and applied again with no error.
  ([`077d4c0`](https://github.com/RISHII7/pulse/commit/077d4c0))
- **The welcome** (`internal/notify/mail.go`, `welcome.go`): a `Mailer` interface and an
  SMTP one that gives up when its context does, and `Welcome`, the handler for
  `pulse.identity.organization.created`, which sends the owner "Welcome to Pulse, <name>"
  as the last thing before the commit. If sending fails, the record rolls back and the
  event comes round again. The organization's name is escaped for HTML.
  ([`0312f15`](https://github.com/RISHII7/pulse/commit/0312f15))
- **Tests** (`welcome_test.go`): the same event three times is one email, and works as the
  tenant in the envelope, and a failed send leaves the event unrecorded so that its second
  try counts as the first.
  ([`b0a31ac`](https://github.com/RISHII7/pulse/commit/b0a31ac))
- **`cmd/notify`**: reads `config.Database`, `config.NATS` and `config.Mail`, listens on
  `:8086`, and has a readiness check for NATS, unlike identity, because it cannot work
  without the broker. It registers the `notify-welcome` consumer as background work.
  ([`328c740`](https://github.com/RISHII7/pulse/commit/328c740))
- **`api/inbox.sh`**: lists who has mail in Mailpit, one line each.
  ([`3a2453f`](https://github.com/RISHII7/pulse/commit/3a2453f))
- **`api/gateway.http`**: now tells a story about events, with the broker, the notify
  service and the mail server away.
  ([`3bd1272`](https://github.com/RISHII7/pulse/commit/3bd1272))

##### Monitors and Checks: [#68](https://github.com/RISHII7/pulse/pull/68) (`feature/monitors-and-checks`)

The product itself. An organization gives Pulse the address of something it runs, and Pulse
visits it and says whether it is up, and where the time went. A check is one visit: it
records the status code, why it failed in words a customer can read, the address that was
really connected to, and five durations (DNS, connect, TLS, first byte and total). A
monitor keeps what its latest check found, and when that changes, down or back up, an event
is added in the same transaction. Pulse sends requests to addresses that somebody else
chose, so every connection goes through a guard that only opens public addresses. Checks
run when somebody asks for one: nothing runs them on a schedule yet. It is built from
sub-features, each recorded below with its own pull request and commit links.

###### The monitor contract: [#59](https://github.com/RISHII7/pulse/pull/59) (`feature/monitor-contract`)

What the product says and what it is asked, written down before any of it runs.
Nothing imports it yet.

- **The events** (`proto/pulse/monitor/v1/events.proto`): `MonitorDown` (monitor ID, name,
  why, when it was checked) for a monitor that a check found down when it was not down
  before, and `MonitorUp` for one that answers again. Neither carries the monitor's URL:
  an address can have a key in it, and an event may stay in the stream for 30 days.
  ([`8cb7711`](https://github.com/RISHII7/pulse/commit/8cb7711))
- **`MonitorService`** (`proto/pulse/monitor/v1/monitors.proto`): `Monitor` and `Check`
  messages and nine calls. Create, update, pause, resume and delete a monitor, and `RunCheck`
  need `monitors:write`. Get, list and `ListChecks` need `monitors:read`. `RunCheck` needs the
  write permission because it makes Pulse send a request. `ListChecks` takes a limit: 20 when
  it is zero, and never more than 100. Both permissions were already in the catalog.
  ([`f6a794a`](https://github.com/RISHII7/pulse/commit/f6a794a))
- **The subjects** (`internal/platform/events`): `pulse.monitor.monitor.down` and
  `pulse.monitor.monitor.up`.
  ([`32bce15`](https://github.com/RISHII7/pulse/commit/32bce15))

###### A guard on outgoing connections: [#60](https://github.com/RISHII7/pulse/pull/60) (`feature/egress-guard`)

The rule that stops a customer from using Pulse to reach what is inside its network.
Nothing uses it yet.

- **The guard** (`internal/platform/egress`): a `net.Dialer` hook that refuses a connection
  unless its address is public, whatever name it came from. It runs after the name is
  resolved and before the first packet leaves, so it also catches a name that resolves to an
  internal address, a name that changes its answer between two lookups, and a redirect. The
  ranges that are not the public internet each have a name (loopback, private, link-local,
  carrier-grade NAT and the rest), so a refusal says what the address is. IPv4 inside IPv6 is
  unmapped first, and the IPv6 ranges that carry an IPv4 address are refused whole. An
  allowance is one address and one port, for a laptop, and is empty by default.
  ([`8cdd2f4`](https://github.com/RISHII7/pulse/commit/8cdd2f4))
- **Tests** (`egress_test.go`): 33 addresses on both sides of the boundaries, the allowance and
  its neighbours, DNS rebinding against a real name server that changes its answer, and the
  hook's refusal of anything that is not an IP and a port.
  ([`677a27a`](https://github.com/RISHII7/pulse/commit/677a27a))

###### Settings for the product, and a call that can wait longer: [#61](https://github.com/RISHII7/pulse/pull/61) (`feature/platform-for-monitors`)

Two shared pieces that the product needs. Nothing reads or calls them yet.

- **`MONITOR_URL` and `EGRESS_ALLOW`** (`internal/platform/config`): `config.Monitor` is a
  new Need, so a service that talks to monitor must have `MONITOR_URL` in prod, and in dev it
  defaults to `http://localhost:8082`. `EGRESS_ALLOW` is the allowance for the egress guard:
  exact addresses with ports, parsed into `Config.EgressAllow`, and empty by default. A name,
  a bare IP, a range or `*` is an error. Prod refuses it, whichever service reads it.
  ([`dddf986`](https://github.com/RISHII7/pulse/commit/dddf986))
- **`rpc.WithTimeout`** (`internal/platform/rpc`): one call can ask for more than the two
  seconds every call gets. It is a context value, so the next call on the same client is back
  to the default, and a caller with less time left keeps its own deadline. A check by hand
  will use it, since it waits on a customer's server.
  ([`624c992`](https://github.com/RISHII7/pulse/commit/624c992))

###### A database for the product: [#62](https://github.com/RISHII7/pulse/pull/62) (`feature/monitor-database`)

Where monitors and what was found about them are kept. Nothing connects to it yet.

- **A database of its own** (`deploy/postgres/init.sql`): `monitor_owner` owns it and runs
  migrations, `monitor_app` owns nothing and runs the service, default privileges give the
  app role the rows of whatever the owner creates, and nobody else may connect. It runs only
  on a new Postgres volume. Checked on a throwaway container.
  ([`1ec9cd5`](https://github.com/RISHII7/pulse/commit/1ec9cd5))
- **The schema** (`internal/monitor/migrations`): `monitors`, with the settings and what the
  latest check found, `check_results`, one row per visit with a status, a reason and five
  durations in microseconds, and an `outbox` like identity's. Row-level security is enabled
  and forced on the first two. A result belongs to a monitor of the same tenant and goes
  when it goes. Applied, taken down and applied again with no error.
  ([`c4f2d45`](https://github.com/RISHII7/pulse/commit/c4f2d45))
- **`cmd/migrate monitor`**: the migrations are compiled into the binary, and `make migrate`
  now runs `identity notify monitor`. Run with goose against a scratch database.
  ([`a1ac29a`](https://github.com/RISHII7/pulse/commit/a1ac29a))
- **Identity's generated models** (`internal/identity/db/models.go`): the `Outbox` struct that
  `sqlc diff` had been reporting as missing since identity's outbox arrived.
  ([`43d670e`](https://github.com/RISHII7/pulse/commit/43d670e))
- **Queries** (`internal/monitor/queries`, `internal/monitor/db`): ten, each naming the
  tenant, with the Go that `sqlc` generates from them. `LockMonitor` takes a row lock, so two
  checks of one monitor take turns. `sqlc.yaml` has a second database, and `sqlc diff` is
  clean for both.
  ([`3d32687`](https://github.com/RISHII7/pulse/commit/3d32687))

###### The probe: [#63](https://github.com/RISHII7/pulse/pull/63) (`feature/check-probe`)

One visit to a customer's address, and what it found. Nothing calls it yet.

- **The probe** (`internal/monitor/probe`): a `Prober` takes a `Target` (URL, timeout, the
  status that counts as up) and always returns a `Result`: up or down, the status code, why
  in words a customer can read, the address really connected to, and DNS, connect, TLS,
  first-byte and total durations. Every connection goes through the egress guard, redirects
  included. It opens a new connection for every visit, uses no proxy and no cookies, verifies
  certificates, follows at most three redirects and reads at most 1 MiB of the body, which it
  throws away. A timeout says what it was waiting for.
  ([`5f73a5c`](https://github.com/RISHII7/pulse/commit/5f73a5c))
- **Tests** (`probe_test.go`): an up visit and its timings, a certificate nobody trusts, the
  status rule, a timeout, a body that never ends, and four redirects, one of them to an
  internal server that must not be reached. `TestRefused` fails on Windows: that system does
  not resolve four of its seven spellings of 127.0.0.1 (`127.1`, `2130706433`, `0x7f.0.0.1`
  and `0`), so they come back as a failed lookup and not as `refused: `. Nothing is visited.
  ([`187ce25`](https://github.com/RISHII7/pulse/commit/187ce25))

###### Monitors: create, read, change, pause and delete: [#64](https://github.com/RISHII7/pulse/pull/64) (`feature/monitors-crud`)

Seven of the nine calls of `MonitorService`. Nothing mounts them yet.

- **Monitors** (`internal/monitor`): a `Monitor` and its `Settings`, with the rules in one
  function. A name of 1 to 100 characters, an `http` or `https` address with a host and no
  user name or password in it, an interval from 30 seconds to a day and a timeout from 1 to 20
  seconds, with defaults of a minute and ten seconds, and an expected status that is zero or
  100 to 599. A store keeps them in a transaction for the caller's tenant, and a monitor of
  another tenant is not found, which is the answer for one that does not exist, too. The
  handlers check each request and give an error the code a caller can act on.
  `monitor.go`, `store.go` and `handler.go` are one commit, because they cannot compile apart.
  ([`658e0f1`](https://github.com/RISHII7/pulse/commit/658e0f1))
- **Tests** (`monitor_test.go`): 17 cases for the rules, among them a 101-character name, a
  password in an address, an interval that is too short and one that is too long, and what is
  stored when the input is untidy.
  ([`7a08de7`](https://github.com/RISHII7/pulse/commit/7a08de7))

###### Checks, and the monitor service: [#65](https://github.com/RISHII7/pulse/pull/65) (`feature/monitor-checks-and-service`)

The service, complete, and the program that runs it. Nothing calls it yet.

- **Checks** (`internal/monitor/checks.go`): `RunCheck` visits a monitor's address with the
  probe and stores what it found, and `ListChecks` returns the latest ones, newest first, 20
  by default and never more than 100. `Store.Record` does four things in one transaction: it
  locks the monitor, adds the result, sets the monitor's status, and adds an event to the
  outbox when that status changed. No transaction is open while the visit waits. A late result
  is kept and changes nothing. `MonitorDown` is added when a check finds a monitor down that
  was not down before, and `MonitorUp` when it finds a down one up. A first check that finds
  all well, and a second down in a row, add nothing.
  ([`daa36a1`](https://github.com/RISHII7/pulse/commit/daa36a1))
- **`Mount`** (`internal/monitor/service.go`): the nine routes of `MonitorService`, behind the
  options the caller gives it.
  ([`c427489`](https://github.com/RISHII7/pulse/commit/c427489))
- **Tests** (`handler_test.go`), against the Compose Postgres as `monitor_app`: a monitor's
  lifecycle, with a second tenant failing every call on the first's monitor, a check by hand
  against a site that is up, then down, and then an address inside our network, the events,
  a late result, tenant isolation for both tables, a token on every call, and every call with
  every role. They are skipped when nothing listens on `localhost:5432`.
  ([`42975e7`](https://github.com/RISHII7/pulse/commit/42975e7))
- **`cmd/monitor`**: listens on `:8082`, reads `config.Database`, `config.JWKS` and
  `config.NATS`, makes the egress guard from `EGRESS_ALLOW` and logs a warning for each
  address in it, and runs the outbox relay as background work. It has a readiness check for
  Postgres and none for NATS, as identity.
  ([`e381724`](https://github.com/RISHII7/pulse/commit/e381724))

###### Monitors and checks on the public API: [#66](https://github.com/RISHII7/pulse/pull/66) (`feature/monitors-through-the-gateway`)

How a customer reaches the product.

- **Nine routes** (`internal/gateway/monitors.go`, `checks.go`): `GET` and `POST /v1/monitors`,
  `GET`, `PUT` and `DELETE /v1/monitors/{id}`, `POST` `/pause` and `/resume`, and `GET` and
  `POST /v1/monitors/{id}/checks`. All are behind the session check. The gateway signs a token
  for the monitor service that carries the session's tenant, user and permissions, so a body
  cannot name another tenant, and one that tries is a 400. The service's refusals come back
  with the same status and the same words. A check's durations are in milliseconds, with the
  microseconds behind the point. A check by hand gets 25 seconds through
  `rpc.WithTimeout`, and every other call keeps two. `gateway.New` takes a monitor client, and
  `cmd/gateway` asks for `config.Monitor`, so it needs `MONITOR_URL` in prod. These files
  change together, because none compiles without the others.
  ([`4f92c6b`](https://github.com/RISHII7/pulse/commit/4f92c6b))
- **Tests** (`monitors_test.go`): a request with no session never reaches the service, the
  token it gets carries the session's tenant, a body naming a tenant is refused, a 403 and a
  404 from the service come back as such, and a check's durations are in milliseconds.
  ([`0287169`](https://github.com/RISHII7/pulse/commit/0287169))

###### Trying it by hand: [#67](https://github.com/RISHII7/pulse/pull/67) (`feature/try-monitors-by-hand`)

- **`pulse target`** (`cmd/pulse/target.go`): a small site for checks to visit on a laptop, on
  `127.0.0.1:9900` or the address given with `-addr`. `/ok` answers 200, `/slow` answers after
  `?wait=` and after three seconds when it does not say, `/broken` answers 500, `/moved`
  redirects to a page of the same site, and `/inside` redirects to identity's port, which the
  guard must refuse. Started on a spare port and visited with curl.
  ([`c779088`](https://github.com/RISHII7/pulse/commit/c779088))
- **`api/gateway.http`**: now tells the story of monitors and checks, in place of the events
  story, whose five requests are gone from the file. Ada has her shop watched, Globex cannot
  see it, pages that are slow, broken and moved, and then Hank tries identity, Postgres, an
  address written as one number, a redirect to identity, and a cloud's metadata address.
  ([`59d596f`](https://github.com/RISHII7/pulse/commit/59d596f))

##### Scheduling Checks at Scale: [#77](https://github.com/RISHII7/pulse/pull/77) (`feature/scheduling-checks-at-scale`)

Checks that run by themselves. Until now a check ran when somebody asked for one. Now every
monitor that is not paused has a place on a schedule, with the time of its next turn. A
scheduler claims the monitors whose turn has come and adds a job for each, in the same
transaction that moves the monitor on to its next turn. Probers pick the jobs up from a
work queue and do them, and any number of them can run at once: they share one queue, and
each job goes to exactly one of them. A turn gets one result however many times its job is
delivered. A job that keeps failing is tried five times and then parked in a stream of its
own, where `pulse dead` lists it and can send it back. It is built from sub-features, each
recorded below with its own pull request and commit links.

###### The check job contract: [#69](https://github.com/RISHII7/pulse/pull/69) (`feature/check-job-contract`)

- **`CheckJob`** (`proto/pulse/monitor/v1/jobs.proto`): the message that asks a prober to
  check one monitor for one turn. It carries the monitor's ID and the turn (`due_at`), and
  nothing else about the monitor: the prober reads the address and the settings when it does
  the job, inside the job's own tenant. It travels in the same envelope as an event.
  ([`6e22586`](https://github.com/RISHII7/pulse/commit/6e22586))
- **Generated code** (`gen/pulse/monitor/v1/jobs.pb.go`): written by `buf generate`, and
  identical to the output of a run into a scratch folder.
  ([`f03bb07`](https://github.com/RISHII7/pulse/commit/f03bb07))

###### A work queue for jobs: [#70](https://github.com/RISHII7/pulse/pull/70) (`feature/job-queue`)

- **Two more streams** (`internal/platform/events/events.go`): `JOBS`, a work queue where a
  job stays until one worker has acknowledged it, kept for at most a day, and `DEAD`, where
  jobs that workers gave up on wait for a person, kept for 30 days. `PULSE` is unchanged. The
  three are one list, and every service makes all of them the first time it uses the bus.
  Also the `jobs.monitor.check` subject.
  ([`fef1f94`](https://github.com/RISHII7/pulse/commit/fef1f94))
- **`events.AddFor`** (`internal/platform/events/outbox.go`): adds an outbox event for work
  that has no tenant of its own, like a scheduler, which names the tenant. `Add` is unchanged
  and shares its code.
  ([`ca1cc0b`](https://github.com/RISHII7/pulse/commit/ca1cc0b))
- **The `Worker`** (`internal/platform/events/work.go`): does the jobs of one subject. Copies
  of a service with the same worker name share one durable consumer, so each job goes to one
  of them. It asks for a job only with a free slot, runs up to a given number at once, passes
  the job's tenant to the handler, and keeps a started job alive with a heartbeat. A failed
  job is tried again after 1, 2, 5 and 15 seconds. The fifth failure, a job that cannot be
  read, and a job whose last try never answered are parked in `DEAD` with a reason.
  ([`bcf74db`](https://github.com/RISHII7/pulse/commit/bcf74db))
- **`Parked` and `Replay`** (`internal/platform/events/dead.go`): list what is in `DEAD`,
  with the queue, the time, the tries, the reason and the job, and send a parked job back to
  its queue as a new delivery. It is published first and deleted from `DEAD` after.
  ([`ea50f37`](https://github.com/RISHII7/pulse/commit/ea50f37))
- **A test of the worker** (`internal/platform/events/work_test.go`): a job that keeps
  failing is tried five times and parked with its reason, and once the fault is gone it is
  sent back and done, with the job's tenant on every try. Runs against the Compose NATS.
  ([`b593d8c`](https://github.com/RISHII7/pulse/commit/b593d8c))

###### A schedule for every monitor, and one result for every turn: [#71](https://github.com/RISHII7/pulse/pull/71) (`feature/schedule-database`)

- **The `schedule` table** (`internal/monitor/migrations/00004_schedule.sql`): one row for
  every monitor that is to be checked, with its tenant, its interval (`every`) and the time of
  its next turn (`due_at`). A foreign key on tenant and monitor together, so a row can only
  name a monitor and its own tenant, and the row goes when the monitor goes. An index on
  `due_at` answers what is due, oldest first. No row-level security, like the outbox: the
  scheduler reads every tenant, and the table holds only IDs and times. The monitors that
  exist when it runs, the ones that are not paused, join the schedule in the same migration,
  each first due at a random moment of its first interval.
  ([`f1fdc51`](https://github.com/RISHII7/pulse/commit/f1fdc51))
- **The turn of a result** (`internal/monitor/migrations/00005_turns.sql`): `check_results`
  gets a `due_at`, empty for a check by hand, and a unique index on tenant, monitor and turn,
  so a turn has at most one result, however many times its job is delivered.
  ([`f9a4f5e`](https://github.com/RISHII7/pulse/commit/f9a4f5e))
- **The queries and their generated code** (`internal/monitor/queries/schedule.sql`,
  `checks.sql`, `internal/monitor/db/`): `Schedule`, `Unschedule` and `ClaimDue`, which takes
  the due monitors oldest first with `FOR UPDATE SKIP LOCKED` and moves each on to the first
  turn after now, so two schedulers never take the same turn and a missed turn is not owed.
  `AddCheckResult` takes the turn and does nothing when the turn has a result already.
  ([`dae1638`](https://github.com/RISHII7/pulse/commit/dae1638))

###### The turn of a check, and a schedule that follows the monitors: [#72](https://github.com/RISHII7/pulse/pull/72) (`feature/schedule-follows-monitors`)

- **`ErrRecorded`** (`internal/monitor/monitor.go`): what the store says when a turn has its
  result already, next to `ErrNotFound`.
  ([`20eb9e6`](https://github.com/RISHII7/pulse/commit/20eb9e6))
- **`Record` takes the turn** (`internal/monitor/checks.go`, `handler_test.go`): `Record` gets
  the turn a check was for, `nil` for a check by hand. A turn that has a result returns
  `ErrRecorded` and the whole transaction rolls back: no second result, no change of status,
  no second event. The existing tests pass `nil`.
  ([`662bfef`](https://github.com/RISHII7/pulse/commit/662bfef))
- **The schedule follows the monitors** (`internal/monitor/store.go`): in the transaction that
  changes the monitor, `Create` and `Update` put it on the schedule with its interval, pausing
  takes it off, resuming puts it back, and a paused monitor that is updated stays off. Delete
  needs nothing: the row goes with the monitor.
  ([`95d4c8a`](https://github.com/RISHII7/pulse/commit/95d4c8a))

###### A scheduler, and a checker for one job: [#73](https://github.com/RISHII7/pulse/pull/73) (`feature/scheduler-and-jobs`)

- **The `Scheduler`** (`internal/monitor/scheduler.go`): `Claim` takes the monitors that are
  due, moves each on to its next turn and adds a check job for it to the outbox, all in one
  transaction, so a claimed turn always has its job. `Run` claims every second, in batches of
  500, and again at once after a full batch. When Postgres is away it logs one warning, and one
  line when it is back. Any number of schedulers can run: they do not take the same turn.
  ([`ce986d6`](https://github.com/RISHII7/pulse/commit/ce986d6))
- **Tests of the schedule and the claim** (`internal/monitor/scheduler_test.go`): a monitor's
  row follows it through creation, a change, pausing, a change while paused, resuming and
  deletion, and two schedulers claiming 200 late monitors at once make 200 jobs for 200
  different monitors, each moved on to a turn in the future.
  ([`48eb09d`](https://github.com/RISHII7/pulse/commit/48eb09d))
- **The `Checker`** (`internal/monitor/jobs.go`): does one check job, the function a worker
  runs. It reads the monitor in the job's tenant, skips one that is gone or paused, visits its
  address with no transaction open, and records the result for the job's turn. A turn that is
  recorded already is not an error. A site that is down is a result, and only a failure to do
  its own part, like a database that is away, is returned for another try.
  ([`6d898fa`](https://github.com/RISHII7/pulse/commit/6d898fa))
- **A test of a job** (`internal/monitor/jobs_test.go`): a job delivered twice gives one
  result, and a job in another tenant's envelope that names a monitor visits nothing.
  ([`b42f074`](https://github.com/RISHII7/pulse/commit/b42f074))

###### The prober: [#74](https://github.com/RISHII7/pulse/pull/74) (`feature/prober-service`)

- **`cmd/prober`**: a program that checks the monitors on their schedule. In one process it
  runs the outbox relay, the scheduler, and a worker called `monitor-checks` that does up to
  32 checks at the same time. It uses the monitor service's database, NATS and guard settings,
  with the same refusal of `EGRESS_ALLOW` in prod, and has a health port of its own, `:8092`.
  It is ready when Postgres and NATS answer, and it stays alive when they do not. Any number
  of copies can run: they share one queue, and no two of them take the same turn. Started on
  scratch resources: ready, not ready with NATS stopped and ready again a second after it
  returned, and refused with `EGRESS_ALLOW` in prod.
  ([`46edb5d`](https://github.com/RISHII7/pulse/commit/46edb5d))

###### Seeing the jobs that were given up on: [#75](https://github.com/RISHII7/pulse/pull/75) (`feature/dead-letter-command`)

- **`pulse dead`** (`cmd/pulse/dead.go`): lists the jobs in `DEAD`, oldest first: their number,
  the time they were parked, their queue, their tries and their reason, cut at 64 characters,
  and a count. **`pulse dead -replay`** sends every parked job back to the queue it came from,
  as a new delivery with all its tries ahead of it. For use after the cause is fixed. Tried on
  scratch resources: a job that failed five times was listed with its reason, `-replay` sent it
  back, its turn was recorded, and the list was empty.
  ([`5556a3d`](https://github.com/RISHII7/pulse/commit/5556a3d))
- **Registered in the tool** (`cmd/pulse/main.go`): the `dead` subcommand, next to `target`
  and `token`.
  ([`ac2f954`](https://github.com/RISHII7/pulse/commit/ac2f954))

###### Watching the prober at work: [#76](https://github.com/RISHII7/pulse/pull/76) (`feature/load-and-lateness-tools`)

- **`api/seed.sh`**: adds as many monitors as it is told, through the gateway, for a session
  cookie file, each one on the target's slow page and every 30 seconds, eight requests at a
  time. For putting the prober under load.
  ([`a2177c5`](https://github.com/RISHII7/pulse/commit/a2177c5))
- **`api/lateness.sh` and `api/turns.sh`**: two questions for the monitor database, asked as
  its superuser. How many scheduled checks started in the last ten seconds, and how late, on
  average and at most, after the turn they were for. And, for every monitor on the schedule,
  how many results it has for the turns of a minute that is past: two each, for a monitor that
  runs every 30 seconds.
  ([`8d549fc`](https://github.com/RISHII7/pulse/commit/8d549fc))
- **`api/stuck-claim.sh`**: plays a scheduler that freezes in the middle of a claim: a
  transaction that claims the turns of the next three seconds and never commits. The real
  scheduler skips the locked rows and goes on with the others, and the frozen ones are
  claimed late and not lost when the script is stopped.
  ([`b158cf8`](https://github.com/RISHII7/pulse/commit/b158cf8))
- **`api/checks.http`**: the story of checks that run by themselves. Ada signs up, her shop,
  her slow reports page and her broken checkout are watched every 30 seconds, and the reports
  page is paused and resumed.
  ([`95a3131`](https://github.com/RISHII7/pulse/commit/95a3131))

##### Fair Scheduling and Housekeeping: [#83](https://github.com/RISHII7/pulse/pull/83) (`feature/fair-scheduling-and-housekeeping`)

Scheduling that stays fair and stays small. Until now a scheduler took every monitor that
was due, oldest first, and put a job on the queue for each. An organization with thousands
of monitors could fill every prober's slots, and everybody else waited behind it. The queue
had no limit when the probers were slow, and the outbox, which every job and event passes
through, was never cleared. Now the scheduler claims only as many turns as the queue has
room for, and claims them tenant by tenant: every tenant's oldest due turn first, then every
tenant's second, and so on. No tenant has more than 24 turns out at once, a result gives its
turn back, and so do two minutes without one. A sweeper, which every prober runs and of which
only one works at a time, deletes the outbox rows that went out a while ago. It is built from
sub-features, each recorded below with its own pull request and commit links.

###### Asking a worker how many jobs are waiting: [#78](https://github.com/RISHII7/pulse/pull/78) (`feature/queue-depth`)

- **`Worker.Waiting`** (`internal/platform/events/work.go`): how many jobs are in the worker's
  queue that no worker has taken, read from its durable consumer. The jobs a worker has in its
  hands are not waiting, and are not counted. Every call asks NATS and keeps no state.
  ([`ab7c012`](https://github.com/RISHII7/pulse/commit/ab7c012))
- **A test of it** (`internal/platform/events/work_test.go`): with one slot and three jobs, one
  in the handler and two with no slot, `Waiting` says two. Runs against the Compose NATS.
  ([`83b19bc`](https://github.com/RISHII7/pulse/commit/83b19bc))

###### Turns in flight, chores, and a door for pruning the outbox: [#79](https://github.com/RISHII7/pulse/pull/79) (`feature/fairness-and-chores-database`)

- **Turns in flight** (`internal/monitor/migrations/00006_in_flight.sql`): `schedule` gets
  `claimed_turn` and `claimed_at`, empty and nullable. A claim will set them and the result
  of the turn will clear them, so the rows that have a `claimed_at` are the turns out with the
  probers. A partial index on the tenant, over those rows only, serves the count per tenant.
  ([`a713520`](https://github.com/RISHII7/pulse/commit/a713520))
- **Chores and `prune_outbox`** (`internal/monitor/migrations/00007_chores.sql`): a `chores`
  table, for work that one copy of the service does now and then, claimed like a turn by
  whoever moves its due time on, with the first chore, `sweep`, every minute. And
  `prune_outbox(keep, batch)`, which deletes the outbox rows published longer ago than `keep`,
  oldest first and at most `batch` at a time, never an unpublished one. It runs with the
  owner's rights, and only `monitor_app` may execute it. The service itself still cannot
  delete from the outbox.
  ([`81791f5`](https://github.com/RISHII7/pulse/commit/81791f5))

###### A sweeper for the outbox: [#80](https://github.com/RISHII7/pulse/pull/80) (`feature/outbox-sweeper`)

- **The `Sweeper`** (`internal/monitor/sweep.go`): deletes the outbox rows that were published
  more than five minutes ago, through `prune_outbox`, a thousand at a time, so no lock is held
  for long. Every copy can run one, and only one works at a time: the sweep chore is taken by
  the copy whose `UPDATE` moves its due time a minute on. It looks every ten seconds and logs
  one line per sweep, with how many rows it deleted.
  ([`1f10728`](https://github.com/RISHII7/pulse/commit/1f10728))
- **Tests of the sweep** (`internal/monitor/sweep_test.go`): more than two batches of old rows
  go, the recent ones and the ones that never went out stay, and two sweepers asking for the
  chore at the same moment leave exactly one with it.
  ([`d588138`](https://github.com/RISHII7/pulse/commit/d588138))

###### Fair claiming, a short queue, and a sweeper in the prober: [#81](https://github.com/RISHII7/pulse/pull/81) (`feature/fair-claiming`)

- **Fair claiming** (`internal/monitor/queries/schedule.sql`, `db/schedule.sql.go`,
  `db/models.go`): `ClaimDue` puts every tenant's due turns in a line of their own, behind
  the turns that tenant already has in flight, and takes the best places first, so a tenant
  with one monitor is claimed in the first claim whatever the others have waiting. A tenant has
  at most 24 turns out at once. `TurnDone` is new, and the generated code is regenerated from
  the query and the two migrations.
  ([`69e1210`](https://github.com/RISHII7/pulse/commit/69e1210))
- **Results give places back** (`internal/monitor/checks.go`): `Record` clears the turn's claim
  in the same transaction as the result. A turn with no result stops counting after two
  minutes.
- **A short queue** (`internal/monitor/scheduler.go`): `NewScheduler` takes a `Queue` and
  claims what a hundred jobs leave room for, every 250 ms, and nothing when the queue is full.
  The turns that are due wait in the schedule until there is room.
- **The prober** (`cmd/prober/main.go`): gives the scheduler its worker as the queue, and
  starts the sweeper.
- **Tests** (`internal/monitor/fair_test.go`, `scheduler_test.go`): a tenant with one monitor
  is claimed next to one with two thousand, a tenant is held to 24 in flight and gets a place
  back with a result or after two minutes, a full queue gets nothing and a queue with room
  gets what fits, and two schedulers over twenty tenants still give every turn exactly one job.

###### Lateness per tenant: [#82](https://github.com/RISHII7/pulse/pull/82) (`feature/tenant-lateness-tools`)

- **`api/tenants.sh`**: the scheduled checks of the last minute for each tenant: how many
  monitors it has, how many checks ran, and the average and the largest delay after their turn.
  ([`3339591`](https://github.com/RISHII7/pulse/commit/3339591))
- **`api/checks.http`**: Hank signs up and Globex exists, a second tenant next to Ada and Acme.
  ([`59ffa64`](https://github.com/RISHII7/pulse/commit/59ffa64))

#### Billing epic: [#113](https://github.com/RISHII7/pulse/pull/113) (`epic/billing`)

What Pulse charges for, and what each organization pays. This epic starts from `develop`,
which already holds the Foundations epic, the Identity and Access epic and the Events and
Background Work epic. It brings four features. Plans and Subscriptions: a catalog of plans and
prices in whole cents, and a subscription for every organization that says where it is in its
life, from a two-week trial to paying, changing plan and canceling. Durable Workflows with
Temporal: a workflow for every subscription that ends its trial, reminds it and renews its
period by itself. Invoices and Payments: a numbered invoice for every period, an organization's
way to pay as a token and never a card number, a payment provider behind an interface with a
laptop one, payfake, and an adapter for Stripe, and webhooks that are checked and acted on
once. Failed Payments and Dunning: an unpaid invoice is tried again on a schedule, the
customer is told, an organization that does not pay is suspended across the services, and one
that does is restored at once. Each feature below is recorded with its own pull request and
commit links.

##### Plans and Subscriptions: [#92](https://github.com/RISHII7/pulse/pull/92) (`feature/plans-and-subscriptions`)

A product that is sold needs a catalog, a price that is never a float, and a subscription for
every organization that says where it is in its life. Pulse now has a billing service. It
holds the plans and their prices, in whole cents. Every new organization gets a trial of Pro
for two weeks, started by the event that says it signed up. A subscription moves through a
small set of states (trialing, active, past due and canceled) by rules that are written in
one place and proved with tables of cases. An organization can start paying, move up to a
bigger plan and pay only for the time that is left, move down at the end of its period, or
cancel and take it back. It is built from sub-features, each recorded below with its own
pull request and commit links.

###### Money as whole cents: [#85](https://github.com/RISHII7/pulse/pull/85) (`feature/money`)

An amount of money that is never a float, and the only place where one is rounded.

- **`Money`** (`internal/platform/money/money.go`): an amount in minor units, cents for USD,
  in an `int64`, and its currency. `Add` and `Sub` refuse two currencies with `ErrCurrency`.
  `Allocate` splits an amount in proportion to weights, rounds every part down and gives the
  cents that are left one each to the first parts, so the parts add up to the amount
  exactly. `String` reads an amount as `19.64 USD`.
  ([`f202878`](https://github.com/RISHII7/pulse/commit/f202878))
- **Tests** (`internal/platform/money/money_test.go`): adding, subtracting and reading
  amounts, currencies that never mix, and five ways of splitting an amount, each worked out
  by hand.
  ([`e5f3a88`](https://github.com/RISHII7/pulse/commit/e5f3a88))

###### The billing contract: [#86](https://github.com/RISHII7/pulse/pull/86) (`feature/billing-contract`)

What billing says, and what it can be asked. Nothing serves or calls it yet.

- **Subjects** (`internal/platform/events/events.go`): `pulse.billing.subscription.created`,
  `.changed` and `.canceled`, in the list of every subject.
  ([`b81325e`](https://github.com/RISHII7/pulse/commit/b81325e))
- **`SubscriptionChanged`** (`proto/pulse/billing/v1/events.proto`): the one message all three
  subjects carry: the subscription's ID, plan, price and status, whether it stops at the end of
  the period, and when the period ends. It has no amounts and nothing about how anybody pays,
  because an event may be kept for a long time.
  ([`51349ab`](https://github.com/RISHII7/pulse/commit/51349ab))
- **`BillingService`** (`proto/pulse/billing/v1/billing.proto`, with its generated code): seven
  calls. `ListPlans` is open; `GetSubscription` needs `billing:read`; `StartSubscription`,
  `PreviewChange`, `ChangePrice`, `CancelSubscription` and `UndoCancel` need `billing:manage`.
  Every amount is a whole number of cents with its currency. `buf generate` into an empty
  directory reproduces every generated file.
  ([`fffb67c`](https://github.com/RISHII7/pulse/commit/fffb67c))

###### The database of billing: [#87](https://github.com/RISHII7/pulse/pull/87) (`feature/billing-database`)

Where billing keeps what it sells and what each organization pays for. Nothing uses it yet.

- **Roles and database** (`deploy/postgres/init.sql`): `billing_owner`, which runs the
  migrations, `billing_app`, which the service runs as, and the `billing` database, which
  nobody else can connect to. The script runs once, when the volume is made.
  ([`f797f77`](https://github.com/RISHII7/pulse/commit/f797f77))
- **The catalog** (`internal/billing/migrations/00001_catalog.sql`): `plans`, `prices` and the
  `catalog` view. Starter, Pro and Business, monthly and yearly, in whole cents of USD. A price
  is never edited, only one is on offer for a plan, an interval and a currency, and the service
  can read the catalog and not change it.
  ([`a58f36d`](https://github.com/RISHII7/pulse/commit/a58f36d))
- **Subscriptions and pending charges** (`00002_subscriptions.sql`): one live subscription per
  organization, a status of trialing, active, past due or canceled, a downgrade that waits in
  `next_price_id`, and the charges that an invoice will pick up, with a credit as a negative
  amount. Both tables are behind row-level security on `app.tenant_id`, and a charge cannot
  point at another tenant's subscription.
  ([`3882596`](https://github.com/RISHII7/pulse/commit/3882596))
- **The outbox and handled events** (`00003_events.sql`): the events billing publishes, which
  the service can add and mark published but not edit or delete, and a record of every event a
  consumer has handled.
  ([`8d5deed`](https://github.com/RISHII7/pulse/commit/8d5deed))
- **Queries and generated code** (`sqlc.yaml`, `internal/billing/queries`,
  `internal/billing/db`): reading the catalog, starting a trial, reading and locking a
  subscription, saving it, and adding a charge. `sqlc diff` is clean.
  ([`e907747`](https://github.com/RISHII7/pulse/commit/e907747))
- **`migrate billing`** (`cmd/migrate/main.go`, `Makefile`): `cmd/migrate` knows the name, and
  `make migrate` runs it.
  ([`e8ee3f3`](https://github.com/RISHII7/pulse/commit/e8ee3f3))

###### The rules of a subscription: [#88](https://github.com/RISHII7/pulse/pull/88) (`feature/subscription-rules`)

What a subscription is, how it moves, and what a change of price costs, as plain functions with
no database in them.

- **States** (`internal/billing/states.go`): a status of trialing, active, past due or
  canceled, and whether it stops when the period ends. `Next` is the one place that moves a
  subscription: a canceled one refuses everything, and a cancel takes effect at the end of the
  period it was asked for, not before.
  ([`e8a95d0`](https://github.com/RISHII7/pulse/commit/e8a95d0))
- **Every state meets every event** (`states_test.go`): 49 pairs tried against a table of the
  22 moves that are allowed, and the other 27 must be refused.
  ([`4509823`](https://github.com/RISHII7/pulse/commit/4509823))
- **What a subscription is made of** (`internal/billing/billing.go`): `Interval` and the end of
  its period (a month from the 31st is the last day of a shorter month), `Price`,
  `Subscription`, and the four errors billing speaks in.
  ([`90af9e2`](https://github.com/RISHII7/pulse/commit/90af9e2))
- **`Quote`** (`internal/billing/quote.go`): what moving to another price costs. A move up
  happens now and credits the unused part of the old price by whole seconds, a move down waits
  for the period to end, and a trial costs nothing. Every amount is whole cents, rounded in
  `money.Allocate` and nowhere else.
  ([`b197a47`](https://github.com/RISHII7/pulse/commit/b197a47))
- **Tests of the quote** (`quote_test.go`): ten cases worked out by hand in cents, and the
  ends of months and years.
  ([`b717d87`](https://github.com/RISHII7/pulse/commit/b717d87))

###### The billing service: [#89](https://github.com/RISHII7/pulse/pull/89) (`feature/billing-service`)

The service that joins the contract, the database and the rules. Every new organization now
gets a trial of Pro for two weeks.

- **The `Store`** (`internal/billing/store.go`): reads the catalog and the organization's
  subscription, starts a trial from the sign-up event, applies an event to a subscription,
  moves it to another price, and writes what a change costs as pending charges and the event
  that says so, in one transaction, with the subscription locked so that two changes take
  turns.
  ([`3e5cfe3`](https://github.com/RISHII7/pulse/commit/3e5cfe3))
- **A trial for every sign-up** (`trials_test.go`): the same event delivered again and again is
  one trial, of Pro, from the moment of the sign-up for 14 days. The test fails on Windows most
  of the time, because it compares a time with nanoseconds to one that Postgres has rounded to
  microseconds, which is a fault of the test and not of the service.
  ([`68de19a`](https://github.com/RISHII7/pulse/commit/68de19a))
- **The `Handler`** (`handler.go`): the seven calls of `BillingService`, each reading the clock
  once, and one function that gives every error of billing the status a caller can act on.
  ([`b5e70cb`](https://github.com/RISHII7/pulse/commit/b5e70cb))
- **`Mount`** (`service.go`): serves the contract on a server, behind the interceptors that
  enforce who may call what.
  ([`daea762`](https://github.com/RISHII7/pulse/commit/daea762))
- **Tests of the service** (`billing_test.go`): a subscription's life through the handler, a
  catalog the service cannot change, two tenant tables that never leak, every call refusing a
  caller with no token, and the permission matrix.
  ([`5ca4bfc`](https://github.com/RISHII7/pulse/commit/5ca4bfc))
- **`cmd/billing`**: the program. It relays billing's events, consumes sign-ups to start trials,
  checks tokens against the gateway's keys, serves the contract on `:8083`, and is not ready
  without Postgres or NATS.
  ([`6f28ce7`](https://github.com/RISHII7/pulse/commit/6f28ce7))

###### Billing on the public API: [#90](https://github.com/RISHII7/pulse/pull/90) (`feature/billing-gateway`)

Plans and the subscription, behind the door that decides who somebody is.

- **`BILLING_URL`** (`internal/platform/config/config.go`): where billing is, with a
  `Billing` need that a service names when it talks to it. It defaults to `localhost:8083`,
  and in prod a service that asks for it and has none fails to start.
  ([`c246852`](https://github.com/RISHII7/pulse/commit/c246852))
- **Seven routes** (`internal/gateway/billing.go`, `gateway.go`, `cmd/gateway/main.go`):
  `GET /v1/plans` for anybody, `GET /v1/subscription` (`billing:read`), and
  `POST /v1/subscription/start`, `POST /v1/subscription/preview`,
  `PUT /v1/subscription/price`, `POST` and `DELETE /v1/subscription/cancel`
  (`billing:manage`, which only an owner has). Money is `{"amount": cents, "currency":
  "USD"}`, a whole number. What billing refuses comes back with its status: 404, 409, 503.
  ([`447c0c6`](https://github.com/RISHII7/pulse/commit/447c0c6))
- **Test** (`internal/gateway/billing_test.go`): plans with no session, a preview refused
  without one and never sent to billing, the token that billing receives naming the caller's
  organization, and a refusal from billing coming back word for word.
  ([`72c90b0`](https://github.com/RISHII7/pulse/commit/72c90b0))

###### Trying billing by hand: [#91](https://github.com/RISHII7/pulse/pull/91) (`feature/try-billing-by-hand`)

- **`api/billing.sh`**: every subscription and every pending charge of every tenant, read from
  the database as the superuser of a laptop. A tenant is shown by the last six characters of
  its id.
  ([`eb45ee0`](https://github.com/RISHII7/pulse/commit/eb45ee0))
- **`api/billing.http`**: a story for an editor's HTTP client. The pricing page, a trial that
  starts by itself, a preview and the move up that costs the same, a cancel and its undo, an
  admin who may read the subscription and not change it, and a second organization with its
  own trial.
  ([`c513887`](https://github.com/RISHII7/pulse/commit/c513887))

##### Durable Workflows with Temporal: [#97](https://github.com/RISHII7/pulse/pull/97) (`feature/durable-workflows-with-temporal`)

A subscription lives for months and has things to do on certain days: end a trial, renew a
period, remind an organization that its trial is about to run out. Until now nothing in Pulse
woke up by itself to do any of it. Billing now keeps one durable workflow for every
subscription, in Temporal. It is a story that sleeps until the trial or the period ends,
wakes up, does what is due, and sleeps again, for as long as the subscription lives and
whatever happens to the service in the meantime. A workflow only decides, and its activities
change the world and are safe to run twice. An organization that signs up gets a reminder
three days before its trial ends, and a trial that ends unpaid is canceled by itself. It is
built from sub-features, each recorded below with its own pull request and commit links.

###### Temporal, a client for it and settings for a trial: [#93](https://github.com/RISHII7/pulse/pull/93) (`feature/temporal-platform`)

The ground the workflows stand on. Nothing uses it yet.

- **Temporal in Compose** (`docker-compose.yml`): Temporal's development server, with port
  7233 for services, port 8233 for its web page and a health check like the other services.
  It keeps everything in memory, so a restart of the container forgets every workflow. The
  lists of the existing services lose the spaces inside their brackets.
  ([`a00b99d`](https://github.com/RISHII7/pulse/commit/a00b99d))
- **Settings** (`internal/platform/config/config.go`): `TEMPORAL_ADDR`, where Temporal lives,
  defaulting to `localhost:7233` on a laptop and required in prod by a service that asks for
  `config.Temporal`; and `TRIAL_LENGTH`, how long a new organization's trial lasts, defaulting
  to `336h`, two weeks, so that a demo can watch a trial end.
  ([`6c223a3`](https://github.com/RISHII7/pulse/commit/6c223a3))
- **`durable`** (`internal/platform/durable/durable.go`): `Dial` returns a lazy Temporal
  client that does not wait for the server, named after the service, with the SDK's log lines
  going through the service's logger. `Ping` tells a readiness check whether Temporal
  answers. `go.mod` and `go.sum` gain the Temporal Go SDK and what it needs.
  ([`0918de7`](https://github.com/RISHII7/pulse/commit/0918de7))
- **`durabletest`** (`internal/platform/durable/durabletest/durabletest.go`): `Dial(t)` gives
  an integration test a client for the Compose Temporal, and skips the test when nothing
  answers within a second.
  ([`82d1d46`](https://github.com/RISHII7/pulse/commit/82d1d46))

###### A trial that is reminded once: [#94](https://github.com/RISHII7/pulse/pull/94) (`feature/trial-reminder-database`)

What a reminder needs to be sent once, however many times a step runs. Nothing writes it yet.

- **Two subjects** (`internal/platform/events/events.go`): `TrialEnding`
  (`pulse.billing.trial.ending`), the event that says a trial is about to run out, and
  `Subscriptions` (`pulse.billing.subscription.>`), a filter for a consumer that wants a
  subscription's created, changed and canceled events together. The filter does not hear
  `TrialEnding`, which lives beside the subscription subjects and not below them.
  ([`b897b54`](https://github.com/RISHII7/pulse/commit/b897b54))
- **`trial_reminded_at`** (`internal/billing/migrations/00004_trial_reminder.sql`): a nullable
  timestamp on `subscriptions` that holds the moment the organization was told that its trial
  ends soon. It has no default, so no existing subscription is rewritten, and the migration has a
  Down.
  ([`65748c8`](https://github.com/RISHII7/pulse/commit/65748c8))
- **`MarkTrialReminded`** (`internal/billing/queries/subscriptions.sql` and the code sqlc
  generates): marks the tenant's trial as reminded and returns it, in one statement. It returns
  no row when the trial was marked already or is not a trial any more. `db.Subscription` gains
  `TrialRemindedAt`, and the queries that return a subscription return it.
  ([`bf5112b`](https://github.com/RISHII7/pulse/commit/bf5112b))

###### A workflow for every subscription: [#95](https://github.com/RISHII7/pulse/pull/95) (`feature/subscription-lifecycle`)

A subscription that wakes itself up to end a trial, remind it and renew a period.

- **The workflow** (`internal/billing/lifecycle.go`, `activities.go`, `workflows.go`,
  `store.go` and `cmd/billing/main.go`): `Lifecycle` is one workflow per subscription, with the
  ID `subscription/<tenant>/<subscription>`. It sleeps until the trial or the period ends,
  calls an activity, and sleeps again, until the subscription is canceled. It hears about a
  change as a signal and answers a query called `story`. Version 1 adds a reminder three days
  before a trial ends. Activities `EndTrial`, `RemindTrial` and `Renew` run as the tenant, look
  at the row first and change nothing when there is nothing to do, so a second run is harmless.
  `Workflows.Tell` turns every subscription event into a signal, starting the workflow with the
  first one and never starting a story that is over, and `RunWorker` runs it all from the
  `billing` task queue. `Store` gains `EndTrial`, `Renew` and `RemindTrial`, and `NewStore`
  takes the length of a trial. Billing dials Temporal, reports it on `/readyz`, runs the worker
  and a consumer `billing-workflows`. One commit, because the files cannot be built apart.
  ([`5402bbc`](https://github.com/RISHII7/pulse/commit/5402bbc))
- **Tests of the workflow** (`internal/billing/lifecycle_test.go`): a year and a month of a
  subscription on the real store with time skipped (a trial, paying from day three, a downgrade,
  a cancel and its undo, twelve renewals, and a hand-over to a new run), and a trial that ends
  with no payment.
  ([`c579557`](https://github.com/RISHII7/pulse/commit/c579557))
- **Tests of the activities and of the story** (`internal/billing/workflows_test.go`): an
  activity that runs twice changes nothing the second time, and an event for a story that is
  over starts nothing.
  ([`f0ec47a`](https://github.com/RISHII7/pulse/commit/f0ec47a))
- **Replay** (`internal/billing/replay_test.go`, `internal/billing/testdata/trial.json`): a
  recorded history of 25 events replayed on today's code, so a change that would break the
  workflows already running fails the build.
  ([`8a5c9ed`](https://github.com/RISHII7/pulse/commit/8a5c9ed))

###### Watching the workflows by hand: [#96](https://github.com/RISHII7/pulse/pull/96) (`feature/watch-workflows-by-hand`)

- **`api/story.sh`**: asks every running subscription workflow where it is in its story, and
  prints a line for each: the tenant by the last six characters of its id, the status, when the
  trial or period ends, and whether it will end then. It shows what the workflow believes, which
  is what it will act on.
  ([`3f4cc3b`](https://github.com/RISHII7/pulse/commit/3f4cc3b))
- **`api/history.sh`**: saves the history of the newest completed workflow to the file it is
  given, for the replay test, with the sticky task queue names, which hold the name of the
  computer, replaced.
  ([`aece83f`](https://github.com/RISHII7/pulse/commit/aece83f))
- **`api/lifecycle.http`**: a story for an editor's HTTP client. Two organizations sign up and
  their trials start, and one starts paying, cancels and takes the cancel back, while the
  workflow follows.
  ([`b44614a`](https://github.com/RISHII7/pulse/commit/b44614a))

##### Invoices and Payments: [#104](https://github.com/RISHII7/pulse/pull/104) (`feature/invoices-and-payments`)

Until now billing only wrote down what an organization owes: a trial that ended was canceled,
and no money moved. Billing now collects it. Every period that starts is billed with an
invoice, a numbered document with its lines that never changes once it is open, and the
numbers have no gaps. An organization gives a way to pay as a token from the payment
provider's own page, and a card number never reaches Pulse. Billing charges each invoice
once, through a provider that sits behind an interface: payfake, a provider for a laptop that
signs the webhooks it sends, and an adapter for Stripe that is checked against Stripe's own
mock. The provider's webhook comes in through a public door where its signature is the only
proof of who sent it, and each event is acted on once. The subscription's workflow waits to
hear how the charge went: paid keeps the subscription active, and anything else makes it past
due. It is built from sub-features, each recorded below with its own pull request and commit
links.

###### The tables and queries for invoices and payments: [#98](https://github.com/RISHII7/pulse/pull/98) (`feature/invoice-database`)

What getting paid is stored in. Nothing uses it yet.

- **Tenant-leak test helper** (`internal/platform/tenant/tenanttest/tenanttest.go`):
  `NoLeak` now accepts a Postgres `insufficient_privilege` error (SQLSTATE 42501) from an
  update or a delete that the role has no privilege for, because that reaches nothing as well.
  Any other error, and any row touched, still fails it. The tables that exist today grant
  all four statements, so for them nothing changes.
  ([`6789eb8`](https://github.com/RISHII7/pulse/commit/6789eb8))
- **Invoices** (`internal/billing/migrations/00005_invoices.sql`): `invoices` and
  `invoice_lines`, tenant tables with row security forced. An invoice has a status (draft,
  open, paid, void or uncollectible), its period, a total with its currency and the provider's
  payment ID once it is paid. It has a number only once it is finalized, there is one invoice
  per period of a subscription, and the service may not delete an invoice or change or delete
  a line. `invoice_numbers` holds the last number given, and the service cannot read it:
  `next_invoice_number()`, which only `billing_app` may run, takes the next one inside the
  caller's transaction, so a rollback gives the number back and the numbers have no gaps.
  ([`3d8e4e4`](https://github.com/RISHII7/pulse/commit/3d8e4e4))
- **Customers** (`internal/billing/migrations/00006_customers.sql`): `customers`, one row for
  each organization, with the provider's ID for the customer and for the way it pays, and
  nothing else. A card number is never kept.
  ([`ba89ce3`](https://github.com/RISHII7/pulse/commit/ba89ce3))
- **Provider events** (`internal/billing/migrations/00007_provider_events.sql`):
  `provider_events`, the ID of every event from the provider that has been acted on. The
  service may add a row and read one, and never change or delete one, so an event that is
  delivered twice can be told from a new one.
  ([`72fa8c0`](https://github.com/RISHII7/pulse/commit/72fa8c0))
- **Queries** (`internal/billing/queries/invoices.sql`, `payments.sql`, the code sqlc
  generates and `sqlc.yaml`): nine queries for invoices (find the one of a period, draft,
  move the pending charges onto it, finalize with the next number, list, get, lock, read its
  lines, mark paid) and three for payments (get and save a customer, record a provider event
  and say whether it was new). `sqlc.yaml` maps a nullable bigint to an `*int64`, for the
  number of a draft.
  ([`f1a6d3a`](https://github.com/RISHII7/pulse/commit/f1a6d3a))

###### A payment provider behind an interface, and payfake: [#99](https://github.com/RISHII7/pulse/pull/99) (`feature/payment-providers`)

Everything on the provider's side of the money. Billing does not use it yet.

- **Settings** (`internal/platform/config/config.go`): `PAYMENTS_URL`, `PAYMENTS_KEY` and
  `PAYMENTS_WEBHOOK_SECRET`, and a `config.Payments` need for a service that uses them. On a
  laptop they default to what payfake starts with, so nothing has to be set. In prod there are
  no defaults, and a service that asks for the need does not start without the key and the
  secret.
  ([`3bc3143`](https://github.com/RISHII7/pulse/commit/3bc3143))
- **payfake** (`internal/payfake/payfake.go`): a payment provider that runs in a process on a
  laptop, with its own state in memory. It makes customers and ways to pay from tokens, and
  never takes a card number: `tok_visa` always pays and `tok_declined` never does. It
  answers a charge at once as pending, decides a second later and tells our webhook with a
  signed request, tried again with longer waits until it gets a 2xx. A request with an
  idempotency key is answered once, word for word, and the same key with another request is
  refused. It lists its events and sends one again on request.
  ([`5c1f92d`](https://github.com/RISHII7/pulse/commit/5c1f92d))
- **The payfake command** (`cmd/payfake/main.go`): serves payfake on port 8090, with its key,
  its secret and the address of our webhook from `PAYFAKE_API_KEY`, `PAYFAKE_WEBHOOK_SECRET`
  and `PAYFAKE_WEBHOOK_URL`, and the same defaults as the settings above.
  ([`92f26b4`](https://github.com/RISHII7/pulse/commit/92f26b4))
- **The provider interface and its payfake adapter** (`internal/billing/pay/pay.go`,
  `payfake.go`): `pay.Provider`, the three things billing asks of any provider (`Customer`,
  `Attach` and `Charge`), the types around it, and `pay.Payfake`, which reaches payfake. A
  charge's key is the invoice's ID, so a try that runs again is the same charge.
  ([`3ef3b35`](https://github.com/RISHII7/pulse/commit/3ef3b35))
- **Signed webhooks** (`internal/billing/pay/webhook.go`, `webhook_test.go`):
  `pay.VerifyPayfake` checks the signature on the bytes that arrived, with a comparison that
  takes the same time whatever the answer, and only then the age: more than five minutes from
  our clock is refused as a replay. A test covers an event as sent, an edited body, an old
  delivery, another secret and no signature.
  ([`335d450`](https://github.com/RISHII7/pulse/commit/335d450))
- **stripe-mock in Compose** (`docker-compose.yml`): Stripe's own mock of its API on port
  12111, which checks that our calls have the right shape and keeps nothing.
  ([`d9c5c79`](https://github.com/RISHII7/pulse/commit/d9c5c79))
- **An adapter for Stripe and the contract** (`internal/billing/pay/stripe.go`,
  `contract_test.go`, `go.mod` and `go.sum`): `pay.Stripe` does the same three things
  through Stripe's Go library, and maps a payment intent to what billing knows. One contract
  test runs on payfake and on stripe-mock, and skips the second when it is not running.
  ([`ccb21fb`](https://github.com/RISHII7/pulse/commit/ccb21fb))

###### Invoicing and collecting every period: [#100](https://github.com/RISHII7/pulse/pull/100) (`feature/invoicing-and-collection`)

A subscription's workflow bills every period that starts, asks the provider for the money and
waits to hear how it went.

- **Subjects** (`internal/platform/events/events.go`): `InvoicePaid`
  (`pulse.billing.invoice.paid`), `InvoicePaymentFailed`
  (`pulse.billing.invoice.payment_failed`) and `Invoices` (`pulse.billing.invoice.>`), a
  filter for both. A consumer of `Subscriptions` does not hear an invoice, and a consumer of
  `Invoices` does not hear a subscription.
  ([`e23d9c0`](https://github.com/RISHII7/pulse/commit/e23d9c0))
- **`InvoicePayment`** (`proto/pulse/billing/v1/events.proto` and the code buf generates):
  the message that travels on those subjects: the invoice, its subscription, its number and
  why a payment failed. The change is additive.
  ([`c80888e`](https://github.com/RISHII7/pulse/commit/c80888e))
- **Invoices, accounts and the provider's events in the store** (`internal/billing/invoices.go`,
  `accounts.go`, `store.go` and `billing.go`): `Store.Invoice` bills the current period in
  one transaction: it moves everything pending onto an invoice, finalizes it with the next
  number and marks it paid at once when it totals nothing. A period that has its invoice gets
  that one back, and a period with nothing owed makes no invoice and takes no number.
  `Received` acts on an event from the provider once, because the event's ID is kept in the
  same transaction as what it did, refuses an amount that is not the invoice's, and announces
  the result; a late failure never takes a payment back. `EndTrial` now converts a trial that
  ends with a way to pay on file, and still cancels one without. `PayNow` ends a trial early,
  and `Settle` moves the subscription on from the invoice itself.
  ([`5bfdc1b`](https://github.com/RISHII7/pulse/commit/5bfdc1b))
- **Collecting** (`internal/billing/lifecycle.go`, `activities.go`, `workflows.go`,
  `handler.go`, `cmd/billing/main.go` and their tests): after a period starts the workflow
  bills it, charges the invoice with the invoice's ID as the key, and waits for a `payment`
  signal for an hour, then settles from the invoice itself: paid keeps the subscription active,
  anything else makes it past due. The step is behind a version. `Workflows.Paid` turns the
  invoice events into that signal, and billing runs a consumer, `billing-payments`, for it.
  `StartSubscription` ends the trial now and leaves the conversion and the charge to the
  workflow; it needs a way to pay. One commit, because `NewHandler` and `RunWorker` each gain
  an argument and `cmd/billing` calls both. The new tests cover an invoice that takes what is
  owed once, numbers with no gaps, events that act once, and a trial that ends paid, declined or
  unanswered.
  ([`59dd888`](https://github.com/RISHII7/pulse/commit/59dd888))

###### Attaching a way to pay, reading invoices and hearing from the provider: [#101](https://github.com/RISHII7/pulse/pull/101) (`feature/payments-contract`)

Billing's contract gains four calls and the handler answers them.

- **`AttachPaymentMethod`, `ListInvoices`, `GetInvoice` and `ReceivePaymentEvent`**
  (`proto/pulse/billing/v1/billing.proto`, the code buf generates, and
  `internal/billing/payments.go`): attaching takes a token from the provider's own page, never
  a card number, makes the organization a customer at the provider the first time, and saves its
  way to pay; it needs `billing:manage`. Listing and reading invoices, newest first and with
  their lines, need `billing:read`, and an ID that is malformed or another organization's is
  `NotFound`. `ReceivePaymentEvent` is the provider's webhook: it asks for no permission, takes
  the signature and the body as they arrived, checks the signature before anything else and acts
  on the event once, answering whether it was a duplicate. The change is additive. The proto, the
  generated code and the handler are one commit, because the generated interface asks for the
  four methods and the handler needs the generated types.
  ([`2c109d2`](https://github.com/RISHII7/pulse/commit/2c109d2))

###### Routing a way to pay, the invoices and the provider's webhook: [#102](https://github.com/RISHII7/pulse/pull/102) (`feature/payments-gateway`)

The gateway routes the four new billing calls.

- **Invoices and the handlers** (`internal/gateway/invoices.go`): an invoice is its ID, number,
  status, period, total, lines and, once paid, the time it was paid, in the same amount and
  currency pair as the subscription. Attaching a way to pay answers 204, listing answers
  `{"invoices": [...]}` and an empty list is `[]`, and reading one answers it as a flat object.
  ([`e9f8de2`](https://github.com/RISHII7/pulse/commit/e9f8de2))
- **Routes** (`internal/gateway/gateway.go`): `PUT /v1/payment-method`, `GET /v1/invoices` and
  `GET /v1/invoices/{id}` need a session, and what billing refuses comes back with its status.
  `POST /v1/webhooks/payfake` needs none: it passes the body, at most 64 KiB, to billing byte for
  byte with its signature, and billing, which holds the secret, is the one that checks it.
  ([`0c0e219`](https://github.com/RISHII7/pulse/commit/0c0e219))
- **`TestPaymentWebhook`** (`internal/gateway/billing_test.go`): the webhook gets through with no
  session and arrives untouched, and the same call from another site is refused.
  ([`ed5b770`](https://github.com/RISHII7/pulse/commit/ed5b770))

###### Trying payments by hand: [#103](https://github.com/RISHII7/pulse/pull/103) (`feature/try-payments-by-hand`)

Scripts in `api/` to see the feature work. No code changes.

- **`payments.http` and `payfake.http`**: an organization that gives a way to pay, and is invoiced
  and paid, and one that is declined, through the gateway; and payfake's own API, with a keyed
  charge. ([`e4775d6`](https://github.com/RISHII7/pulse/commit/e4775d6))
- **`replay.sh`**: sends one of payfake's deliveries again, as it was or edited, to show that a
  duplicate is recognised and an edited body is refused.
  ([`6760dbd`](https://github.com/RISHII7/pulse/commit/6760dbd))
- **`gap.sql` and `numbers.sql`**: a sequence that loses a number that was given back, and
  `next_invoice_number()` that does not, with its table out of the service's reach.
  ([`3bb20cf`](https://github.com/RISHII7/pulse/commit/3bb20cf))

##### Failed Payments and Dunning: [#112](https://github.com/RISHII7/pulse/pull/112) (`feature/failed-payments-and-dunning`)

Until now an invoice that was not paid stayed open: the subscription went past due, nothing tried
the card again, nobody was told, and nothing ever came of it. Billing now chases it. A failed
payment is tried again on a schedule, and the customer is told each time what happens next. When
the grace period is over the organization is suspended: its monitors stop being checked, the
gateway answers 402 to everything but seeing what it owes and paying it, and nothing is deleted.
Paying brings everything back at once, and an invoice that is never paid is written off and its
subscription canceled. The schedule is configuration, and a demo can run it in seconds. It is
built from sub-features, each recorded below with its own pull request and commits.

###### The subjects, columns, queries and settings that dunning needs: [#105](https://github.com/RISHII7/pulse/pull/105) (`feature/dunning-database-and-events`)

The foundations of chasing an invoice, before any behaviour.

- **Subjects** (`internal/platform/events/events.go`): `AttemptFailed`
  (`pulse.billing.dunning.attempt_failed`), `MethodAttached`
  (`pulse.billing.payment_method.attached`), `AccountSuspended` and `AccountRestored`
  (`pulse.billing.account.suspended` and `.restored`), and `Accounts`
  (`pulse.billing.account.>`), a filter that hears both of the last two.
  ([`76759ab`](https://github.com/RISHII7/pulse/commit/76759ab))
- **`AttemptFailed` and `PaymentMethodAttached`** (`proto/pulse/billing/v1/events.proto` and
  the code buf generates): the message for a failed try, with the try's number and, when they are
  ahead, the next try and the suspension; and the message for a new way to pay, which carries the
  subscription. The change is additive. ([`15e187c`](https://github.com/RISHII7/pulse/commit/15e187c))
- **Migration 00008** (`internal/billing/migrations/00008_dunning.sql`): `invoices.attempts`,
  how many tries have failed, and `subscriptions.suspended_at`, when billing suspended the
  organization. ([`2de3e1c`](https://github.com/RISHII7/pulse/commit/2de3e1c))
- **Queries** (`internal/billing/queries/` and the code sqlc generates): `CountAttempt`, which
  counts a failed try once, `WriteOff`, which marks an open invoice uncollectible, and
  `suspended_at` in `SaveSubscription`. ([`4270f8b`](https://github.com/RISHII7/pulse/commit/4270f8b))
- **`DUNNING_RETRIES`, `DUNNING_GRACE` and `DUNNING_GIVE_UP`**
  (`internal/platform/config/config.go`): the schedule, with the defaults 72h,96h,168h, 504h and
  720h. ([`f40d16b`](https://github.com/RISHII7/pulse/commit/f40d16b))

###### Chasing an unpaid invoice in the workflow: [#106](https://github.com/RISHII7/pulse/pull/106) (`feature/dunning-in-the-workflow`)

A subscription that is past due is chased on a schedule, and ends paid or canceled.

- **`GaveUp`** (`internal/billing/states.go`): a past-due subscription can be given up on, and goes
  to canceled. ([`7db4a1c`](https://github.com/RISHII7/pulse/commit/7db4a1c))
- **The store** (`internal/billing/store.go`, `invoices.go`, `accounts.go` and `billing.go`):
  `Failed` counts a failed try at an open invoice once, and announces it with what is ahead;
  `Suspend` marks a past-due subscription suspended; `GiveUp` looks at the invoice one last time,
  and either restores the subscription or writes the invoice off and cancels it. `change`
  announces `AccountSuspended` and `AccountRestored` in the transaction that saves the
  subscription, and `SaveAccount` announces `PaymentMethodAttached` while one is past due.
  ([`0af6697`](https://github.com/RISHII7/pulse/commit/0af6697))
- **Dunning in the workflow** (`internal/billing/dunning.go`, `lifecycle.go`, `activities.go`,
  `workflows.go`, `cmd/billing/main.go` and `TestDunning`): after a period's invoice is charged and
  not paid, the workflow lays out the steps of the schedule, tries again with a key for each try,
  tells the customer each time, suspends the organization when the grace period is over, and gives
  up when the time to give up is. A new way to pay is tried at once, news of a payment ends it, and
  the schedule is kept in the workflow's history. It is behind a version, and one commit, because
  `RunWorker` gains an argument and the tests need each other.
  ([`64e92f2`](https://github.com/RISHII7/pulse/commit/64e92f2))
- **Replay of every saved history** (`internal/billing/replay_test.go`, `api/history.sh` and
  `testdata/past_due.json`): `TestReplay` plays every file in `testdata`; `history.sh` can save a
  running workflow; `past_due.json` is the recorded history of a subscription in the middle of
  dunning. ([`0f3a4a9`](https://github.com/RISHII7/pulse/commit/0f3a4a9))

###### Sessions that say an organization is suspended: [#107](https://github.com/RISHII7/pulse/pull/107) (`feature/suspension-in-identity`)

Identity keeps billing's word on each organization, and a session lookup says whether it is suspended.

- **Migration 00012** (`internal/identity/migrations/00012_standings.sql`): `standings`, billing's
  word on each organization with the time it was said, and `processed_events`.
  ([`17cb408`](https://github.com/RISHII7/pulse/commit/17cb408))
- **Queries** (`internal/identity/queries/` and the code sqlc generates): `GetSession` joins the
  standing and returns `suspended`, false when billing has said nothing, and `SetStanding` stores
  a word unless a newer one is there. ([`b7071e2`](https://github.com/RISHII7/pulse/commit/b7071e2))
- **`Session.suspended`** (`proto/pulse/identity/v1/auth.proto` and the code buf generates): a new
  field. The change is additive. ([`3301035`](https://github.com/RISHII7/pulse/commit/3301035))
- **`LookupSession`** (`internal/identity/auth.go` and `auth_store.go`): answers with the standing.
  ([`a02816d`](https://github.com/RISHII7/pulse/commit/a02816d))
- **`Standing` and `TestSessionsSaySuspended`** (`internal/identity/standings.go`): the handler for
  billing's suspension and restoration, applied once, and an old word that arrives late changes
  nothing. ([`7fce029`](https://github.com/RISHII7/pulse/commit/7fce029))
- **The consumer** (`cmd/identity/main.go`): `identity-standings`, on `events.Accounts`.
  ([`d6386a1`](https://github.com/RISHII7/pulse/commit/d6386a1))

###### Monitors that stop while an organization is suspended: [#108](https://github.com/RISHII7/pulse/pull/108) (`feature/suspension-in-monitor`)

Monitor takes a suspended organization's monitors off the schedule, and puts them back.

- **Migration 00008** (`internal/monitor/migrations/00008_standings.sql`): `standings`, billing's
  word on each tenant with the time it was said, and `processed_events`.
  ([`8d54601`](https://github.com/RISHII7/pulse/commit/8d54601))
- **Queries** (`internal/monitor/queries/schedule.sql` and the code sqlc generates):
  `SetStanding`, which stores a word unless a newer one is there, `UnscheduleAll` and
  `ScheduleAll`, which puts back every monitor that is not paused, each first due at a random
  moment of its interval. ([`0682058`](https://github.com/RISHII7/pulse/commit/0682058))
- **`Standing` and `TestStandings`** (`internal/monitor/standings.go`): a suspension takes the
  tenant's monitors off the schedule and a restoration puts them back, nothing is deleted, what a
  tenant paused stays paused, and an old word that arrives late changes nothing.
  ([`44ae88e`](https://github.com/RISHII7/pulse/commit/44ae88e))
- **The consumer** (`cmd/monitor/main.go`): `monitor-standings`, on `events.Accounts`.
  ([`88861be`](https://github.com/RISHII7/pulse/commit/88861be))

###### The gateway refuses a suspended organization: [#109](https://github.com/RISHII7/pulse/pull/109) (`feature/suspension-at-the-gateway`)

A suspended organization is answered with 402 Payment Required, and can still see what it owes and pay.

- **402 in `identify`** (`internal/gateway/identify.go`): when the session says the organization is
  suspended, every route answers `payment_required` before a token is signed or a service is
  called, except `GET /v1/me`, `GET /v1/subscription`, `GET /v1/invoices`,
  `GET /v1/invoices/{id}` and `PUT /v1/payment-method`. A route that is added later is closed
  until it is listed. ([`f3ae394`](https://github.com/RISHII7/pulse/commit/f3ae394))
- **`TestSuspendedOrganization`** (`internal/gateway/suspended_test.go`): the five routes answer, and
  seven others, monitors, members, invitations, the price and the cancel, answer 402.
  ([`d2f0ae9`](https://github.com/RISHII7/pulse/commit/d2f0ae9))

###### Telling the customer: [#110](https://github.com/RISHII7/pulse/pull/110) (`feature/dunning-emails`)

notify writes to an organization's billing contact about its payments.

- **Contacts** (`internal/notify/migrations/00002_contacts.sql` and `contacts.go`): notify's own
  copy of who to write to about each organization's bills, with a forced row policy, filled by
  `SaveContact` from the sign-up event. ([`21186d2`](https://github.com/RISHII7/pulse/commit/21186d2))
- **The emails** (`internal/notify/billing.go`): one email for each failed try, saying when the
  next try is or, at the end, when the organization is suspended; one for a suspension; and one
  when it is paid up again. Each is sent once however many times the event arrives, and fails
  with "no contact yet" until the sign-up is read, so the consumer tries again.
  `TestBillingEmailsOnce` and `TestContactsDoNotLeak`. ([`34da0e5`](https://github.com/RISHII7/pulse/commit/34da0e5))
- **The consumers** (`cmd/notify/main.go`): `notify-contacts`, `notify-dunning` and
  `notify-accounts`. ([`1f8e38d`](https://github.com/RISHII7/pulse/commit/1f8e38d))

###### Trying dunning by hand: [#111](https://github.com/RISHII7/pulse/pull/111) (`feature/try-dunning-by-hand`)

Scripts in `api/` to watch dunning happen. No code changes.

- **`dunning.http`**: one organization whose card declines and one that pays, with their
  subscription, monitors and invoices read along the way, and a working card added afterwards. It
  needs billing started on a schedule in seconds. ([`d818cd5`](https://github.com/RISHII7/pulse/commit/d818cd5))
- **`checks.sh`**: every monitor, its checks of the last minute, and whether it is on the schedule,
  as the superuser so every tenant is seen. ([`e1671b8`](https://github.com/RISHII7/pulse/commit/e1671b8))

#### What a Plan Unlocks epic (`epic/what-a-plan-unlocks`)

What each plan lets an organization do. This epic starts from `develop`, which already holds the
Foundations epic, the Identity and Access epic, the Events and Background Work epic and the
Billing epic. Each feature below is recorded with its own pull request and commit links.

##### Entitlements: [#122](https://github.com/RISHII7/pulse/pull/122) (`feature/entitlements`)

A plan is only a name until something says what it lets an organization do. Pulse now has an
entitlements service that holds what each plan unlocks, as limits, which are numbers, and
features, which are on or off, and that lets staff give one organization a value of its own
until a date they choose. It keeps its own copy of who is on which plan from billing's events,
and tells every service the moment what an organization may do changes. Every other service
asks one question, may this organization do this, and never asks which plan it is on: the
answer is kept in memory for a short time and forgotten when the service says it changed. The
monitor service holds an organization to the number of monitors, the shortest interval and the
share of the probers that its plan allows, identity allows single sign-on only on a plan that
has it, and the gateway answers what a plan does not allow with a 402 and shows an organization
what it may do. It is built from eight sub-features, each recorded below with its own pull
request and commit links.

###### The words the services share: [#114](https://github.com/RISHII7/pulse/pull/114) (`feature/entitlements-contract`)

A subject, a permission and a contract, so every service is built against the same words. Nothing
uses them yet.

- **`EntitlementsChanged`** (`internal/platform/events/events.go`): the subject
  `pulse.entitlements.organization.changed` in the one list of subjects. It will carry an
  organization's whole set of entitlements.
  ([`2857b66`](https://github.com/RISHII7/pulse/commit/2857b66))
- **Staff permissions** (`internal/platform/authz/authz.go`): `entitlements:override`, and `Staff`,
  a list of its own next to `All`. No built-in role has a staff permission, and a role an
  organization makes for itself cannot be given one, because `Known` does not know it.
  ([`f29b279`](https://github.com/RISHII7/pulse/commit/f29b279))
- **The permission matrix** (`internal/platform/rpc/rpctest/rpctest.go`): accepts a permission
  that is in `Staff`.
  ([`9f0879e`](https://github.com/RISHII7/pulse/commit/9f0879e))
- **The contract** (`proto/pulse/entitlements/v1/entitlements.proto`) and its generated code:
  `EntitlementService` with `GetEntitlements`, which every member may call, and `SetOverride`,
  which needs `entitlements:override`. The `Entitlements` message holds the plan, the limits, the
  features and the overrides with the moment each ends, and `NotEntitled` names the key of a
  refusal.
  ([`91b6d90`](https://github.com/RISHII7/pulse/commit/91b6d90))

###### The database of entitlements, its roles, its schema and its queries: [#115](https://github.com/RISHII7/pulse/pull/115) (`feature/entitlements-database`)

The tables that the entitlements service answers from, and the queries to use them. No code reads
them yet.

- **`deploy/postgres/init.sql`**: the `entitlements` database, `entitlements_owner`, which runs the
  migrations, and `entitlements_app`, which the service logs in as. Only the app role may connect,
  and it may read and write the tables the owner makes, as in every other service. A Postgres
  that is already running has to be given the same statements, or have its volume made again.
  ([`2e285e5`](https://github.com/RISHII7/pulse/commit/2e285e5))
- **Migration `00001_catalog.sql`** (`internal/entitlements/migrations`): `features`, every key there
  is, as a limit or a feature and whether staff may override it, and `grants`, what each plan gives
  for each key. Five keys (`monitors`, `min_interval_seconds`, `members`, `checks_in_flight` and `sso`)
  and four plans, the three of billing and `none`, for an organization without a live subscription.
  The app role may only read both. `migrations.go` embeds the migrations.
  ([`143222b`](https://github.com/RISHII7/pulse/commit/143222b))
- **Migration `00002_subscriptions.sql`**: `subscriptions`, each organization's plan and status as
  billing last said it, with the moment it said it so that the newest word wins, behind a forced
  row policy. `processed_events`, so a consumer handles an event once, and `outbox`, for the events
  entitlements publishes, where the app role may set `published_at` and change nothing else.
  ([`3c66aa1`](https://github.com/RISHII7/pulse/commit/3c66aa1))
- **Migration `00003_overrides.sql`**: `overrides`, a value that staff gave one organization for one
  key, with a reason, who gave it and when it ends. Every override ends, and a reason cannot be
  empty. It has the same forced row policy.
  ([`d3bd7b7`](https://github.com/RISHII7/pulse/commit/d3bd7b7))
- **The queries** (`internal/entitlements/queries/entitlements.sql`, `sqlc.yaml` and the generated
  `internal/entitlements/db`): `SaveSubscription` keeps billing's word unless it is older than the one
  held, `Resolve` returns every key with what the organization gets right now, an override that has
  not ended or else its plan's grant, and `SetOverride` sets one for a key that exists and may be
  overridden.
  ([`b6e28b8`](https://github.com/RISHII7/pulse/commit/b6e28b8))
- **`cmd/migrate` and `make migrate`**: bring the entitlements database up to date with the others.
  ([`141f584`](https://github.com/RISHII7/pulse/commit/141f584))

###### The entitlements service: [#116](https://github.com/RISHII7/pulse/pull/116) (`feature/entitlements-service`)

The service that says what an organization may do. Nothing calls it yet.

- **The store** (`internal/entitlements/entitlements.go`): `Resolve` works out an organization's
  limits and features from its plan and any override that has not ended. `Subscribed` keeps
  billing's word on its plan and status, and when it is news, writes `EntitlementsChanged` to the
  outbox in the same transaction, while an older word changes nothing and says nothing.
  `SetOverride` does the same for a value that staff give, and refuses a key that does not exist or
  that nobody may override. Its tests cover every plan granting every key, seven steps of an
  organization from a trial to a cancellation with how many times the other services were told,
  the keys that cannot be overridden, and tenant isolation of subscriptions and overrides.
  ([`16bf4a1`](https://github.com/RISHII7/pulse/commit/16bf4a1))
- **The handler** (`internal/entitlements/handler.go` and `service.go`): `GetEntitlements` answers
  for the organization in the token, and `SetOverride` refuses a negative value, an empty reason and
  an expiry that is not in the future, and records the subject of the staff token as who gave it.
  Tests show that every call needs a token and that no role may override.
  ([`8fd85c3`](https://github.com/RISHII7/pulse/commit/8fd85c3))
- **`cmd/entitlements`**: the program, on `:8084`, with the outbox relay, a consumer of billing's
  subscription events and the contract behind the usual options.
  ([`f1f3a4f`](https://github.com/RISHII7/pulse/commit/f1f3a4f))

###### A client that asks once, remembers, and forgets when it changes: [#117](https://github.com/RISHII7/pulse/pull/117) (`feature/entitlement-client`)

What every service uses to ask what an organization may do. Nothing uses it yet.

- **`Bus.Watch`** (`internal/platform/events/watch.go`): calls a function with every event on a subject
  from now on, in every copy of a service, where a consumer shares the events among the copies. Each
  call has an ordered consumer of its own, with no name and no state on the server, and it begins
  again after a failure for as long as the context lives.
  ([`96af886`](https://github.com/RISHII7/pulse/commit/96af886))
- **`Entitlements` and `ENTITLEMENTS_URL`** (`internal/platform/config/config.go`): a need for the
  services that ask, with `http://localhost:8084` on a laptop and no default in production.
  ([`68d80b7`](https://github.com/RISHII7/pulse/commit/68d80b7))
- **`internal/platform/entitled`**: the keys (`Monitors`, `MinInterval`, `Members`, `ChecksInFlight`
  and `SSO`) and a `Client` whose `Limit` and `Has` ask the entitlements service, keep the answer for
  30 seconds, or less when an override ends sooner, use what it knew while the service is away,
  and say unavailable when it never knew. `Forget` and `Watch` drop an organization the moment its
  set changes, and an answer in flight at that moment is not kept. `Refuse` and `Refused` carry a
  refusal that names its key. `TestCache` covers the cache, the forgetting and the service
  being away.
  ([`7e3ccb2`](https://github.com/RISHII7/pulse/commit/7e3ccb2))

###### Limits in the monitor service: [#118](https://github.com/RISHII7/pulse/pull/118) (`feature/limits-in-monitor`)

The monitor service holds an organization to what its plan allows: how many monitors, how often
they are checked, and how many checks the probers do for it at once.

- **Migration `00009_allowances.sql`** (`internal/monitor/migrations`): `allowances`, how many checks a
  tenant may have in flight, with the moment it was said so that the newest word wins. It has no row
  policy, because the scheduler reads it for every tenant at once.
  ([`ed5c207`](https://github.com/RISHII7/pulse/commit/ed5c207))
- **The queries** (`internal/monitor/queries` and the generated `internal/monitor/db`):
  `CountMonitors`, `LockMonitors`, which takes the tenant's lock on its monitors until the transaction
  ends, and `SetAllowance`. `ClaimDue` now caps a tenant at its allowance and at the old constant when
  it has none.
  ([`ccbbcb7`](https://github.com/RISHII7/pulse/commit/ccbbcb7))
- **`Store.Allowance`** (`internal/monitor/allowances.go`): the handler of the entitlements service's
  `EntitlementsChanged` events, which keeps the tenant's `checks_in_flight`. A set without that key is
  an error.
  ([`f9c580c`](https://github.com/RISHII7/pulse/commit/f9c580c))
- **Monitors held to the plan** (`internal/monitor/store.go`, `monitor.go`, `handler.go`, the tests and
  `cmd/monitor`): `Create` takes the tenant's lock, counts, and returns `ErrLimit` at the plan's number,
  so twenty creates at once for a plan of five let five in. The handler refuses it, and an interval
  shorter than the plan's shortest, as a refusal that names the key, and gives a monitor that does not
  choose the plan's shortest interval when the default is shorter. `cmd/monitor` runs the consumer of
  the allowances and a client that forgets an organization when its plan changes. `TestMonitorLimitHolds`,
  `TestShortestInterval` and `TestInFlightFollowsThePlan` cover the three limits.
  ([`f23512f`](https://github.com/RISHII7/pulse/commit/f23512f))

###### Single sign-on comes with the plan: [#119](https://github.com/RISHII7/pulse/pull/119) (`feature/sso-in-identity`)

The first feature of a plan, as the monitor limits were the first numbers.

- **`SetConnection` asks for the feature `sso`** (`internal/identity/sso.go`): `NewSSOHandler` takes
  `Features`, one method, which `entitled.Client` has. A plan without it is refused with a refusal
  that names the key, and an error in the question is returned as it is and never guessed. Reading a
  connection and logging in through one that exists do not ask, so a connection that is set up keeps
  working after a move to a smaller plan. `cmd/identity` makes the client, runs `Watch` and passes
  the client to the handler. `TestSSOComesWithThePlan` sets a connection up, is refused through a
  plan with nothing in it, and logs a person in through the connection that is there.
  ([`48ed640`](https://github.com/RISHII7/pulse/commit/48ed640))

###### 402 for what a plan does not allow, and the entitlements on the public API: [#120](https://github.com/RISHII7/pulse/pull/120) (`feature/entitlements-at-the-gateway`)

The gateway says no in a way a client can act on, and says what an organization may do.

- **A 402 for a refusal of the plan** (`internal/gateway/errors.go`): a refusal made by `entitled.Refuse`
  is answered with 402 Payment Required in the gateway's problem document, with the code
  `plan_limit`, the service's own message, the `entitlement` key that was refused and an `upgrade`
  hint. Every other failed precondition is still a 409, and the two new fields are left out of
  every other problem.
  ([`81e6e09`](https://github.com/RISHII7/pulse/commit/81e6e09))
- **`GET /v1/entitlements`** (`internal/gateway/entitlements.go`, `gateway.go` and `cmd/gateway`): the
  plan, the limits, the features and the overrides with the moment each ends, for the organization in the
  session. Any signed-in member may ask, and a suspended organization may not. `New` takes the
  entitlements client, and `cmd/gateway` makes it. `TestPlanLimit` checks the 402 of a refusal.
  ([`83fa3c7`](https://github.com/RISHII7/pulse/commit/83fa3c7))

###### Trying entitlements by hand: [#121](https://github.com/RISHII7/pulse/pull/121) (`feature/try-entitlements-by-hand`)

Scripts in `api/` to watch what a plan unlocks. No code changes.

- **`entitlements.http`**: Acme signs up and has a trial of Pro, and moves down to Starter, and Globex picks
  Starter. The story reads what each may do, asks Globex for one more monitor, and tries to set up
  Globex's own single sign-on, which is refused. It needs the whole stack.
  ([`5912216`](https://github.com/RISHII7/pulse/commit/5912216))
- **`monitors.sh`** and **`upgrade.sh`**: the first asks for a number of new monitors and prints how many were
  made (201) and how many the plan refused (402). The second moves an organization to a price and asks for
  one more monitor until it is let in, and prints how long that took from the moment billing answered.
  ([`f5a2928`](https://github.com/RISHII7/pulse/commit/f5a2928))
- **`override.sh`**: gives an organization a value for a key until a moment, because of a reason, with a
  staff token signed with the gateway's key and a call straight to the entitlements service.
  ([`c653316`](https://github.com/RISHII7/pulse/commit/c653316))

[Unreleased]: https://github.com/RISHII7/pulse/commits/main
