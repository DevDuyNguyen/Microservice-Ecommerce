# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository layout

A microservice e-commerce system. Each top-level folder is an independent project with its own `go.mod` (no Go workspace), so run Go commands from inside the service folder.

| Folder | What it is |
|---|---|
| `API-GateWay-v2/` | Go HTTP API gateway: customer login (JWT cookie), auth middleware, calls Customer Service over mTLS; keeps its own copy of customer status from RabbitMQ events |
| `API-Gateway/` | Previous gateway, kept for reference and not in compose (only its database is). New work goes in `API-GateWay-v2/` |
| `Customer-Service/` | Go HTTP service: customer registration (Postgres, Mapbox address check, email verification), plus an internal mTLS port for `/check-login` |
| `Customer-Service-Message-Relayer/` | Go worker: reads the Customer Service outbox table and publishes to RabbitMQ |
| `Notification-Service/` | Go worker: consumes RabbitMQ commands and sends email (SMTP, MailHog in dev) |
| `Employee-Service/` | Go HTTP service: employee management (Postgres, sqlc) |
| `Order-Service/` | Go HTTP service: `POST /orders`, orchestrator of the order saga (Postgres, sqlc, RabbitMQ) |
| `Inventory-Service/` | Go worker: reserves and releases stock for the order saga (Postgres, sqlc, RabbitMQ) |
| `Payment-Service/` | Go worker: fake payment for the order saga, declines an amount over `PAYMENT_MAX_AMOUNT` (Postgres, sqlc, RabbitMQ) |
| `frontend/` | Next.js 16 (App Router) + TypeScript + Tailwind, calls services through an API gateway |
| `Project/` | `docker-compose.yaml`, the `*.dev.env` files for every container, `gen-certs.bat` (dev mTLS certificates into `Project/certs/`) |
| `Docs/Microservice-Ecommerce-Docs/` | Specs, e.g. `Asynchronous API Specification.md` (message channels and payloads) |

## Commands

Run the whole stack from `Project/`:

```
docker compose up --build
docker compose up --build employee-service-database employee-service   # one service + its DB
docker compose up -d api-gateway-v2                                    # after editing its *.dev.env (`restart` does not reload env_file)
```

The full `docker compose up` clashes on host port `5434`: `api-gateway-database` (the old gateway's DB) and `employee-service-database` both publish it. Name the services you need instead.

Run `Project\gen-certs.bat` once before the first `docker compose up`: Customer Service and the gateway mount their certificates from `Project/certs/` (gitignored, so a fresh clone has none). It needs `openssl` (it adds Git's `mingw64\bin` to `PATH`) and skips the CA if `ca.crt` exists; leaf certificates last 90 days, rerun it to renew.

Host ports: API Gateway `8080`, Customer Service `3001`, Employee Service `3002`, Order Service `3003` (all listen on `3000` in the container), Employee gRPC `50051` (published, but the server is currently off, see below), Customer DB `5433`, Employee DB `5434`, API Gateway DB `5435`, Order DB `5436`, Inventory DB `5437`, Payment DB `5438`, RabbitMQ `5673` (management UI `15673`), MailHog SMTP `1025` / UI `8025`. Customer Service's internal mTLS port `3443` is not published: only reachable inside the compose network.

Go service, from its folder (e.g. `Employee-Service/`):

```
go build ./...
go vet ./...
go test ./...
go test ./Application/Domain/Services/ -run TestCreateEmployee_ValidationErrors -v   # single test
go run .        # local run: needs a .env in the service folder (copy .env.example), DB from compose
sqlc generate   # Employee Service and API-GateWay-v2: regenerates Adapters/Out/EmployeeDB or CustomerDB from SQL/
```

Employee Service's DAO tests need a real Postgres: they are skipped unless `TEST_DSN` is set (they use a temporary schema, existing tables are untouched).

Frontend, from `frontend/`: `npm install`, `npm run dev`, `npm run build`, `npm run lint`.

## Architecture

### Hexagonal (ports and adapters) in every Go service

All Go services share the same layout; follow it when adding features:

- `Application/Domain/Domain-Objects/`: plain structs (JSON tags live here).
- `Application/Domain/Services/`: use cases. They depend only on port interfaces.
- `Application/Ports/In/`: interfaces the services implement (`For...` naming, e.g. `ForCreatingNewEmployee`).
- `Application/Ports/Out/`: interfaces the services need (`ForCRUDEmployee`, `ForCheckingValidPhysicalAddress`...).
- `Adapters/In/`: drivers (chi HTTP adapter, RabbitMQ consumer).
- `Adapters/Out/`: driven implementations (DAOs, `DatabaseManager`, Mapbox, RabbitMQ publisher, mail).
- `helpers/Logger/`: `LoggerI` + JSON logger, copied per service.
- `main.go` is the composition root: it builds every adapter and service by hand and injects them. Constructors `log.Panic` on nil dependencies.

Exception: `API-GateWay-v2/` uses a flatter layout: `Application/Domain-Objects/`, `Application/Services/`, and `Ports/In`, `Ports/Out` at the top level (not under `Application/`). Its module name is `API-GateWay-v2` (exact casing in imports) and its logger is in `Helpers/Logger` (capital H).

Unit tests target domain services with hand-written fakes of the out ports (see `Employee-Service/Application/Domain/Services/creating-new-employee_test.go`).

### Error flow across layers

Each layer has its own `error.go` with sentinel errors. Adapters log the technical cause and return a sentinel (`ErrSomethingWentWrong`, `ErrEmailAlreadyExisted`, `ErrCircuitBreakerIsOpened`); services translate them into domain errors (`*ValidationError` carrying `Field`/`Mess`, `ServiceNotAvailableError`, `ErrSomethingWentWrong`); the HTTP adapter maps them to status codes (validation → 400, others → 500). An unexpected error type is treated as a bug and triggers `log.Panicf`. Check with `errors.Is` / `errors.As`.

HTTP responses always use the `jsonResponse` envelope `{is_has_error, message, data}`, and requests must send exactly `Content-Type: application/json` (`readJSON` compares the header literally).

### Async messaging: transactional outbox

Customer Service never talks to RabbitMQ directly. When it registers a customer it inserts the customer, the verification token and a JSON command into the `RelayEventMessage` table (with an `EventType`) in the same DB transaction (`CustomerDAO.go`); it also writes new-customer and status-update events there. `Customer-Service-Message-Relayer` polls that table and publishes to RabbitMQ, choosing exchange and routing key by `EventType`; `Notification-Service` consumes it from a quorum queue (exchange, queue and binding key come from env `EMAIL_NOTIFICATION_*`) and sends the mail. Message formats are defined in `Docs/Microservice-Ecommerce-Docs/Asynchronous API Specification.md`; keep it in sync when changing a payload.

The event types come from env and must have the same value in both services: `VERIFICATION_EMAIL_NOTIFICATION_COMMAND_*`, `CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_*` and `CUSTOMER_STATUS_UPDATE_EVENT_*` (`_TYPE` in Customer Service and the relayer; `_EXCHANGE`, `_ROUTING_KEY`, `_EXCHANGE_TYPE` in the relayer). The gateway's exchange and `*_BIND_KEY` values must match the relayer's. The local `Project/*.dev.env` files do not define the relayer variables yet and the gateway's are still `TODO`, so in dev no activation email is sent and the gateway's copy of customers stays empty.

### Order saga (orchestration)

- `Order-Service` owns the flow: `Application/Domain/Services/order_saga_state_machine.go` maps (state, reply) to the next state, command and order status. `POST /orders` stores the order, the saga and the first command in one transaction and answers 202.
- Commands (`stock.reserve`, `stock.release`, `payment.charge`) and replies (`saga.reply`) go through topic exchange `ORDER_SAGA_EXCHANGE`; `event_type` in `relay_event_message` is the routing key. Unlike Customer Service, each saga service relays its own outbox in a goroutine (`Adapters/Out/outbox_relayer.go`), with no separate relayer project. A message with no bound queue stays in the outbox and is retried every 10 seconds.
- Participants must be idempotent: `Inventory-Service` stores each (`saga_id`, command) in `processed_command` and sends the stored reply again on a duplicate; `Payment-Service` does the same with `payment`, whose primary key is `saga_id`.
- Not done yet: resending the command of a stuck saga, and a gateway route (`customer_id` is still taken from the request body, so do not expose Order Service publicly).

### Authentication and service-to-service mTLS

- Login flow: client → gateway `POST /customer-login` → gateway calls Customer Service `POST /check-login` at `CHECK_CUSTOMER_LOGIN_ENDPOINT` (`https://customer-service:3443/check-login`) through the circuit breaker and an mTLS client (`Adapters/Out/mtls_client.go`) → on a match the gateway issues a JWT (`JWT_SECRET`, `JWT_TTL` in hours) and sets it as an HTTP-only cookie named `JWT_TOKEN_NAME` (`Secure` only when `ENVIRONMENT=production`).
- Protected gateway routes go in the `r.Group` using `requireCustomer` (`Adapters/In/auth_middleware.go`): it verifies the cookie, requires role `Customer`, and puts the customer id in the request context. Read it with `customerIDFrom(ctx)`, never from a client-supplied id. Example: `GET /me`.
- Customer Service runs two servers: the public one on `PORT` (`Routes()`) and an internal one on `INTERNAL_PORT` (`InternalRoutes()`, `Adapters/In/internal_routes.go`) with `tls.RequireAndVerifyClientCert` (`Adapters/In/mtls.go`). Its `onlyAPIGateway` middleware allows only a client certificate whose SAN URI is `spiffe://bookstore.local/api-gateway`. `/check-login` lives only there; put any gateway-only endpoint there too, never on the public router.
- Employee Service has a gRPC adapter (`Adapters/In/grpc_adapter.go`, generated code in `Adapters/In/EmployeeGRPC` from `proto/`), but starting the server is commented out in `main.go` and it has no mTLS or caller check yet. `gen-certs.bat` already issues an `employee-service` certificate, not mounted in compose. The gateway has no gRPC client for it.
- A new customer is `UnActivated`, and Customer Service rejects any non-`Active` account before comparing the password. The gateway answers the same 401 for wrong email, wrong password and inactive account on purpose.
- Both sides use TLS 1.3 and trust only the dev CA. Certificate paths come from env `TLS_CERT_FILE`, `TLS_KEY_FILE`, `TLS_CA_FILE` (mounted at `/certs/` in compose). Certificates carry `DNS:<service>`, `DNS:localhost` and `IP:127.0.0.1`, so the compose service name is the hostname to call. To add a service, add a `call :issue <name> serverAuth|clientAuth` line in `gen-certs.bat`.
- The gateway's DB (`API-GateWay-v2/SQL/Create-Data.sql`: `Customer(ID, Status, LastPasswordUpdate)`) is a local copy kept up to date by its RabbitMQ consumer (`Adapters/In/rabbitMQ_adapter.go`), which listens for new-customer, status-update and password-update events (bind keys from env `NEW_CUSTOMER_BIND_KEY`, `CUSTOMER_STATUS_UPDATE_BIND_KEY`, `CUSTOMER_PASSWORD_UPDATE_BIND_KEY`).

### Database access

- Every service owns its own Postgres container (database per service).
- `DatabaseManager.ConnectToDatabase()` retries on startup, tuned by env `WaitTimeInSecondEnv` (default 5) and `RepeatTime` (default 10); this, not `depends_on`, is what tolerates a slow DB.
- Customer Service uses hand-written SQL. Employee Service and `API-GateWay-v2` use sqlc (`sqlc.yaml`: schema `SQL/Create-Data.sql`, queries `SQL/queries/`, output `Adapters/Out/EmployeeDB` or `Adapters/Out/CustomerDB`, `database/sql` + `pgx`); edit the SQL and regenerate, never the generated files.
- The `SQL/Create-Data.sql` of Employee Service and `API-GateWay-v2` is mounted into `docker-entrypoint-initdb.d`, so it runs only when `Project/container-volumes/employee-service-db/` (or `api-gateway-v2-db/`) is empty. Delete that folder to apply schema changes. `Customer-Service/SQL/Create-Data.sql` is not mounted: run it by hand on a new database.

### Configuration

- Containers get config from `Project/<service>.dev.env` (`env_file` in compose). Customer Service, the relayer, Employee Service and the gateway check `IS_CONTAINERIZED`: when it is unset, `main.go` loads `.env` from the service folder via `godotenv`. Inside compose, DSNs use the compose service name as host and port `5432`; local runs use `localhost` and the mapped host port.
- `.gitignore` ignores `*.env` and `*.env.*`, so the `Project/*.dev.env` files and `.env.example` files are not tracked; don't assume a fresh clone has them.

### Circuit breaker

`Customer-Service/Adapters/Out/CircuitBreaker.go` wraps calls to Mapbox: callers pass a `ProtectedCall func(ctx) (interface{}, error)` to `Call`, the breaker applies `INVOCATION_TIMEOUT` and opens after `FAILURE_THRESHOLD` failures for `RESET_TIMEOUT` (all in seconds, from env). The current implementation is marked not concurrency-safe in its own comment and only counts `context.DeadlineExceeded` as a failure. `API-GateWay-v2/Adapters/Out/CircuitBreaker.go` is a separate, mutex-protected version for calls to Customer Service: every error counts as a failure except valid answers (no matching account, inactive account; see `isServiceFailure`).

## Gotchas

- Compose builds the relayer from `./../customer-service-message-relayer/` while the folder is `Customer-Service-Message-Relayer/`; it only works on case-insensitive filesystems (Windows/macOS).
- `frontend/AGENTS.md`: this Next.js version has breaking changes from what you may know. Read the guide in `frontend/node_modules/next/dist/docs/` before writing frontend code. That block is regenerated by `next dev`.
- `frontend/README.md` conventions: `src/app/` is routing only; each feature in `src/features/<name>/` (`api/` server-only calls, `components/`, `types.ts`, `index.ts` as its public API) maps to one microservice/domain.
- The gateway recognises some Customer Service failures by their message text (`API-GateWay-v2/Ports/Out/errors.go`), including the misspelled `Cusomter account is not active`. Change both sides together.
- `frontend/.env.example` defaults to `MOCK_API=true` (in-memory API, no backend). To use the real gateway set it to `false` and make `AUTH_COOKIE_NAME` equal the gateway's `JWT_TOKEN_NAME`.
- `CLAUDE.md` is listed in `.gitignore`, so changes to it stay local.
