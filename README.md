# Deployagram Go BookOverflow Demo (godog, Gherkin, Proxy, confluent-kafka-go)

BookOverflow tested with **Godog** (Cucumber for Go). It is an HTTP server, an HTTP client to ClassicBooks (an `httptest` double, reached through the Deployagram HTTP Proxy), and a Kafka producer (confluent-kafka-go). The scenarios are in `features/suggest_book.feature`.

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The confluent client needs librdkafka: `brew install librdkafka` on macOS, or `apt-get install librdkafka-dev` on Linux.

```bash
set -a; source .env; set +a
go test ./test -v
```

## Git history

1. `Add failing Gherkin scenarios for BookOverflow (confluent)`
2. `Add the BookOverflow application (confluent); the Gherkin scenarios pass`
3. `Instrument the BookOverflow tests with Deployagram`: the Proxy routes ClassicBooks calls to the double, `kafka-confluent` reports each acknowledged message, and `deployagram-go/godog` marks each scenario.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
