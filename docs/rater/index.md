# Rater service

The rater service gives the exchange rate of a currency pair. It gets the current rate from an external provider and keeps the rates in Postgres. It uses Redis as a cache.

## Interface

The service has one gRPC method, `paw.v1.RaterService/GetRate`, on port 50051. The definition is in `protos/paw/v1/service_rater.proto`.

Request:

| Field | Contents |
|---|---|
| `symbol` | The currency pair, for example `BTC_USD`. You can use uppercase or lowercase letters. |
| `date` | Optional. A date in the format `YYYY-MM-DD`. |

Response:

| Field | Contents |
|---|---|
| `pair` | The two currencies (`from` and `to`) and the `symbol`. |
| `price` | The rate, as decimal text. |

> **CAUTION:** Make sure that the `symbol` value contains the character `_`. A value without this character, for example `BTCUSD`, stops the full service.

## Send a request

In local development, the port of the rater service is available only in the Docker network.

1. Start the services with `docker compose up --build`.
2. In the root directory of the repository, run this command:

   ```bash
   docker run --rm --network paw_default \
     -v "$PWD/protos:/protos:ro" \
     fullstorydev/grpcurl -plaintext \
     -import-path /protos -proto paw/v1/service_rater.proto \
     -d '{"symbol":"BTC_USD"}' \
     rater:50051 paw.v1.RaterService/GetRate
   ```

   The command shows a response with this format:

   ```json
   {
     "pair": {
       "from": "BTC",
       "to": "USD",
       "symbol": "BTC_USD"
     },
     "price": "50000"
   }
   ```

The network name `paw_default` comes from the name of the repository directory. If your directory has a different name, change the network name.

## Current rates

If the request has no date, the service does these steps:

1. It looks for the rate in Redis. If the rate is there, it returns this rate.
2. It gets the rate from each provider that is on.
3. It writes the rate to Postgres, if there is no rate for this pair and time.
4. It writes the rate to Redis for 5 seconds, and returns the rate.

The service rounds the time to an interval of 5 minutes. Thus Postgres contains a maximum of one rate for each pair in each interval.

If the write operation to Postgres fails, the service records the error in the log and returns the rate. If the write operation to Redis fails, the service returns an error.

A date in the future also gives the current rate.

## Historical rates

If the request has a date in the past or the date of today, the service reads the rate from Postgres. It looks only for the rate at 00:00 UTC on that date. It does not get historical rates from a provider.

The service writes a rate only when a client asks for the current rate. No scheduled task collects the rates. As a result, a historical rate is available only if a client asked for the current rate near 00:00 UTC on that date.

The service writes the time in the time zone of its process. Run the service in UTC, because the time in the request is always UTC. The containers use UTC.

## Currency pairs

The migration adds these pairs to the `pairs` table:

- `BTC_USD`
- `BTC_EUR`
- `ETH_USD`
- `ETH_EUR`

The service can also return the current rate of a different pair, if the provider has that pair. But it cannot write this rate to Postgres until you add the pair to the `pairs` table.

## Providers

| Name | Secret | Note |
|---|---|---|
| `cex` | Not used | This provider is on in the initial configuration. |
| `coingate` | Not used | |
| `coingecko` | Not used | The first currency of the pair must be `BTC` or `ETH`. |
| `coinapi` | API key | |
| `coinmarketcap` | API key | |

Set only one provider to `enabled: true`. The service calls all the providers that are on, in a random sequence, and uses the last result. If the last provider fails, the service returns an error, although a different provider gave a rate.

## Errors

| gRPC code | Message | Cause |
|---|---|---|
| `InvalidArgument` | `invalid field` | The date does not have the format `YYYY-MM-DD`. |
| `Internal` | `exchange rate is not available right now` | The provider did not give a rate. |
| `Internal` | `historical rate is not available for this time` | Postgres has no rate for this pair and date. |

Other failures, for example a Redis failure, also return `Internal`.

## Configuration

A variable without a default value is mandatory.

| Variable | Default | Function |
|---|---|---|
| `DATABASE_HOST` | None | The host name of Postgres. |
| `DATABASE_PORT` | None | The port of Postgres. |
| `DATABASE_DATABASE` | None | The name of the database. |
| `DATABASE_USER` | None | The database user. |
| `DATABASE_PASSWORD` | None | The password of the database user. |
| `REDIS_HOST` | None | The host name of Redis. |
| `REDIS_PORT` | None | The port of Redis. |
| `REDIS_DB` | `0` | The number of the Redis database. |
| `REDIS_PROTOCOL` | `3` | The version of the Redis protocol. |
| `REDIS_PASSWORD` | Empty | The Redis password. |
| `LOGGING_LEVEL` | `info` | The minimum level of the log messages. |

The service also reads `COLLECT_SCHEDULE`, but it does not use this value. It ignores `DATABASE_SSL`, and its connection to Postgres is never encrypted.

The service reads the providers from the file `configs/rater.config.yaml`. This path is relative to the working directory:

```yaml
providers:
  - enabled: true
    name: cex
    url: https://cex.io/api/ticker
```

The image from `build/docker/Dockerfile` does not contain this file. When you run the image, mount the file at `/configs/rater.config.yaml`. If the file is not there, the service stops at the start.

> **CAUTION:** Do not commit an API key to `configs/rater.config.yaml`. A person with access to the repository can read the key.

## Database

When the service starts, it applies the migrations automatically.

| Table | Contents |
|---|---|
| `pairs` | The currency pairs. |
| `providers` | The names of the providers. |
| `rates` | One rate for each pair and time, with the name of the provider. |
