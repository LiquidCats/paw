# paw

paw is a set of Go services in one Go module. A client sends signed requests to the gateway, and the gateway sends them to the tower service. The rater service gives exchange rates.

## Services

| Service | Function | Interface | Status |
|---|---|---|---|
| [gateway](docs/gateway/index.md) | Changes HTTP requests into gRPC requests for the tower service. | HTTP, port 8080 | Implemented |
| [tower](docs/tower/index.md) | Receives signed activities. | gRPC, port 50051 | Not complete. No method gives a successful response. |
| [rater](docs/rater/index.md) | Gives the exchange rate of a currency pair. | gRPC, port 50051 | Implemented |
| watcher | None. The code contains only the structure of the module. | None | Not implemented |

```mermaid
flowchart LR
    client[Client] -->|HTTP| gateway
    gateway -->|gRPC| tower
    tower --> tower_db[(Postgres)]
    rater --> rater_db[(Postgres)]
    rater --> redis[(Redis)]
    rater -->|HTTPS| providers[Rate providers]
```

The tower service also has gRPC clients for a policer service and a notary service. This repository contains the protobuf definitions of these two services, but not their code.

## Start the services

You must have Docker with Compose. The ports 8080, 5432, and 6379 must be free on your computer.

1. Start the services:

   ```bash
   docker compose up --build
   ```

   At the first start, each service downloads its modules and compiles its code. This can continue for some minutes.

2. Wait until the log shows `gateway started`, and shows `database migrated` for the tower and rater services.

3. Send a request to the gateway:

   ```bash
   curl -i -X POST http://localhost:8080/v1/activities/create_tower -d '{}'
   ```

   The gateway returns the status `401` and the message `exactly one stamp required`. This response shows that the gateway and the tower service operate correctly.

When you change a Go file, the related containers compile the code again and restart.

To send a request to the rater service, refer to [the rater document](docs/rater/index.md#send-a-request).

## Configuration

The services read environment variables. The values for local development are in `docker-compose.yaml`. The document of each service gives its variables.

If a variable is not set, the service reads the same name without the prefix. For example, if `DATABASE_USER` is not set, the service reads `USER`. Set all the variables that have no default value.

## Development

You must have Go 1.27.4 or a later version to do the tests on your computer.

```bash
go test ./...
```

The `make` targets run their tools in Docker:

| Target | Function |
|---|---|
| `make help` | Shows the targets. |
| `make generate-proto` | Deletes `pkg/paw`. Then generates the Go code in `pkg/paw` and the OpenAPI file in `docs/openapi`. |
| `make generate-sql` | Generates the Go code for the SQL queries. |
| `make generate-mocks` | Generates the mocks. |
| `make proto-lint` | Does a check of the protobuf files. |

Two targets fail at this time:

- `make generate-mocks` fails because `.mockery.yaml` contains the package `pkg/paw/enclave/v1`, which does not exist.
- `make generate-sql` fails because the queries of the tower service use columns that are not in its migrations.

## Build an image

Set `MODULE_NAME` to the name of a directory in `cmd`:

```bash
docker build -f build/docker/Dockerfile --build-arg MODULE_NAME=gateway -t paw-gateway .
```

The image contains only the program. The rater service must also have its [configuration file](docs/rater/index.md#configuration).

The `Dockerfile` in the root directory builds the services with Nix. The comments in that file give the commands.

## Repository structure

| Path | Contents |
|---|---|
| `cmd` | The entry point of each service. |
| `internal/kernel` | Values, entities, and interfaces that the services share. |
| `internal/modules` | The code of each service. |
| `pkg` | Shared packages and the generated protobuf code. |
| `protos` | The protobuf definitions. |
| `configs` | The configuration files. |
| `docs` | The documents and the [OpenAPI file](docs/openapi/paw.swagger.yaml). |

## License

This software is proprietary. Refer to [LICENSE](LICENSE).
