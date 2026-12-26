# Gateway service

The gateway service is the HTTP interface of the tower service. It changes each HTTP request into a gRPC request and sends it to the tower service. It does not have a database.

## Request sequence

The gateway does these steps for each request:

1. It reads the full request body. If the body is larger than the limit, it returns the status `413`.
2. It removes the data that identifies the client.
3. It parses the JSON body and makes the gRPC request.
4. It adds the stamp and the initial body bytes to the gRPC metadata.
5. It sends the gRPC request to the tower service and returns the response as JSON.

The signature of the client applies to the initial body bytes. For this reason, the gateway sends these bytes without a change. The tower service uses these bytes and ignores the message that the gateway parsed.

The gateway does not make sure that a stamp is correct. The tower service does the checks that [the tower document](../tower/index.md#stamps) gives.

## Privacy

The gateway sends only these client headers to the tower service:

- `X-Stamp`
- `X-Stamp-WebAuthn`

The gateway ignores all other client headers. It also removes the client address and the host name from the request, thus the tower service does not receive them.

## Endpoints

All endpoints use the `POST` method and a JSON body. The [OpenAPI file](../openapi/paw.swagger.yaml) gives the fields.

| Path | Method of the tower service |
|---|---|
| `/v1/activities/create_tower` | `CreateTower` |
| `/v1/activities/update_admin_quorum` | `UpdateAdminQuorum` |
| `/v1/activities/create_policy` | `CreatePolicy` |
| `/v1/activities/update_policy` | `UpdatePolicy` |
| `/v1/activities/delete_policy` | `DeletePolicy` |
| `/v1/activities/approve_activity` | `ApproveActivity` |
| `/v1/activities/reject_activity` | `RejectActivity` |

The tower service does not implement these methods fully. Refer to [the status of the methods](../tower/index.md#methods).

There is no health endpoint.

## Errors

An error response from the tower service or from the JSON parser has this format:

```json
{"code": 16, "message": "exactly one stamp required"}
```

The `code` field is the gRPC status code. The response to a body that is too large is plain text.

| HTTP status | gRPC code | Cause |
|---|---|---|
| `400` | 3 | The JSON is not correct, or a field does not obey its rules. |
| `401` | 16 | The body is empty, there is not exactly one stamp, or it is not possible to decode the stamp. |
| `404` | 5 | The path does not exist. |
| `413` | None | The body is larger than `GATEWAY_TOWER_MAX_BODY_BYTES`. |
| `500` | 2 | The tower service returned an error that has no gRPC code. |
| `501` | 12 | The tower service does not implement the method, or the HTTP method is not `POST`. |
| `503` | 14 | The tower service is not available. |

## Configuration

| Variable | Default | Function |
|---|---|---|
| `GATEWAY_PORT` | `8080` | The HTTP port. |
| `GATEWAY_TOWER_ADDR` | `localhost:50051` | The address of the tower service. |
| `GATEWAY_TOWER_MAX_BODY_BYTES` | `1048576` | The maximum size of a request body, in bytes. |

The gateway also reads `GATEWAY_RATER_ADDR` and `GATEWAY_RATER_MAX_BODY_BYTES`, but it does not use them. The log level is always `debug`, because the gateway does not read `LOGGING_LEVEL`.

## Security

> **CAUTION:** Keep the gateway and the tower service in one private network. The gRPC connection between them is not encrypted, and a person with access to the network can read the requests.
