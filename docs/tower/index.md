# Tower service

The tower service receives activities. An activity is a signed request to create or change a tower. A tower is a record that contains users, credentials, wallets, and policies.

This service is not complete. It does the checks of a request, but no method gives a successful response.

## Methods

The definition of the gRPC interface is in `protos/paw/v1/service_tower.proto`.

| Method | Status |
|---|---|
| `CreateTower` | Always returns the error `create tower: not implemented`. |
| `UpdateAdminQuorum` | Returns the gRPC code `Unimplemented`. |
| `CreatePolicy` | Returns the gRPC code `Unimplemented`. |
| `UpdatePolicy` | Returns the gRPC code `Unimplemented`. |
| `DeletePolicy` | Returns the gRPC code `Unimplemented`. |
| `ApproveActivity` | Returns the gRPC code `Unimplemented`. |
| `RejectActivity` | Returns the gRPC code `Unimplemented`. |

The request messages of the last five methods have no fields yet. These methods accept only the body `{}`.

## Request sequence

The service does these steps before it calls a method:

1. It gets the signed body and the stamp from the gRPC metadata.
2. It makes sure that the stamp has the correct format.
3. It makes the request message again from the signed body. It ignores the message that the client sent.
4. It makes sure that the fields of the request obey their rules.

If a step fails, the service does not call the method.

| gRPC code | Cause |
|---|---|
| `Unauthenticated` | There is no signed body, there is not exactly one stamp, or it is not possible to decode the stamp. |
| `InvalidArgument` | A field of the stamp or the request does not obey its rules, or the signed body contains an unknown field. |

When a field does not obey its rules, the error gives the name of the field and the rule.

## Stamps

A stamp contains the signature of the request body and the data that identifies the key. Each request must have exactly one stamp.

> **CAUTION:** Do not use a stamp as proof of identity. The service does a check of the format only, and does not make sure that the signature is correct. The policer service must do that check.

To make a stamp header, write the stamp as JSON. Then encode the JSON as base64url without padding. In the JSON, write each byte field as base64.

The signatures use ML-DSA-65 (FIPS 204).

### API key stamp

Use the HTTP header `X-Stamp`. The signature applies to the exact bytes of the request body.

| Field | Contents |
|---|---|
| `publicKey` | The public key, 1952 bytes. |
| `signature` | The signature, 3309 bytes. |

### WebAuthn stamp

Use the HTTP header `X-Stamp-WebAuthn`. The WebAuthn challenge is the SHA-256 hash of the request body, written as hexadecimal text.

| Field | Contents |
|---|---|
| `credentialId` | The identifier of the credential, a minimum of 1 byte. |
| `authenticatorData` | The authenticator data, a minimum of 37 bytes. |
| `clientDataJson` | The client data, a minimum of 1 byte. |
| `signature` | The signature, 3309 bytes. |

### gRPC metadata

The gateway writes these metadata keys. A client that calls the tower service directly must write them.

| Key | Contents |
|---|---|
| `x-stamp` | The API key stamp. |
| `x-stamp-webauthn` | The WebAuthn stamp. |
| `x-paw-body-bin` | The signed body, as JSON bytes. |

## Request fields

### CreateTower

| Field | Rule |
|---|---|
| `type` | Must be `ACTIVITY_TYPE_CREATE_TOWER`. |
| `tower_id` | Must be empty. |
| `issued_at_ms` | The time of the request in milliseconds. Must be more than 0. |
| `params.tower_name` | 5 to 250 characters. |
| `params.root_email` | An email address, 5 to 250 characters. |
| `params.root_authenticator` | Must be present. |

Example of a body:

```json
{
  "type": "ACTIVITY_TYPE_CREATE_TOWER",
  "issued_at_ms": "1746736509954",
  "params": {
    "tower_name": "my tower",
    "root_email": "root@example.com",
    "root_authenticator": {"authenticator_name": "key"}
  }
}
```

### UpdateAdminQuorum

| Field | Rule |
|---|---|
| `type` | Must be `ACTIVITY_TYPE_UPDATE_ADMIN_QUORUM`. |
| `tower_id` | Must be a UUID. |
| `issued_at_ms` | The time of the request in milliseconds. Must be more than 0. |
| `params.admin_quorum` | 1 to 100. |

## Database

The service uses Postgres. The migrations use the function `uuidv7()`, which is available in Postgres 18 and later versions. When the service starts, it applies the migrations automatically.

| Table | Contents |
|---|---|
| `towers` | The name, the admin quorum, and the version of each tower. |
| `tower_versions` | The signed data of each tower version, with its digest and the digest of the version before it. |
| `activities` | The activities and their status. Each `fingerprint` value is unique. |
| `votes` | The signed votes for an activity. Each user can have one vote for each activity. |

The SQL queries do not agree with these tables. For example, the queries use `towers.version`, but the migration makes `towers.version_id`. The service does not use the queries yet. Correct the queries or the migrations before you implement a method that uses the database.

## Configuration

A variable without a default value is mandatory.

| Variable | Default | Function |
|---|---|---|
| `TOWER_POLICER_ADDR` | None | The address of the policer service. |
| `TOWER_NOTARY_ADDR` | None | The address of the notary service. |
| `DATABASE_HOST` | None | The host name of Postgres. |
| `DATABASE_PORT` | None | The port of Postgres. |
| `DATABASE_DATABASE` | None | The name of the database. |
| `DATABASE_USER` | None | The database user. |
| `DATABASE_PASSWORD` | None | The password of the database user. |
| `DATABASE_SSL` | `false` | If the value is `false`, the connection to Postgres is not encrypted. |
| `LOGGING_LEVEL` | `info` | The minimum level of the log messages. |

The gRPC port is always 50051. The policer and notary services are not necessary to start the tower service, because it does not call them yet.

## Security

> **CAUTION:** Keep the tower, policer, and notary services in one private network. The gRPC connections between them are not encrypted, and a person with access to the network can read the requests.
