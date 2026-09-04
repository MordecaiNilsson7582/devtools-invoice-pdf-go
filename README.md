# Generate a PDF invoice from a developer-tools order

```sh
export INFRAI_API_KEY="your-key"
go run ./cmd/invoice-service
```

Post the order after its build and release records have settled:

```sh
curl --request POST http://localhost:8080/invoice \
  --header 'Content-Type: application/json' \
  --data '{
    "order_id":"ord-build-1042",
    "customer":"Pipeline Labs",
    "currency":"USD",
    "total_cents":4800,
    "items":[{"description":"CI runner minutes","quantity":2,"unit_cents":2400}],
    "build":{"pipeline":"release-linux","commit":"8ab72d1","status":"succeeded","at":"2026-08-24T09:10:00Z"},
    "release":{"version":"v1.8.0","environment":"production","status":"released","at":"2026-08-24T09:18:00Z"},
    "diagnostics":{"artifact":"invoice-service-linux-amd64","tests":"128 passed"}
  }'
```

The service validates the aggregate, build state, and release state before sending HTML to Infrai. It uses one API endpoint through plain REST, so the binary has no PDF runtime or SDK to install. A successful request returns the stored document data and response metadata from the API envelope.

## Pipeline contract

The input is a developer-tools order with line items, one build event, one release operation, and diagnostic labels. The accepted transition is narrow: `build.status` must be `succeeded`, `release.status` must be `released`, and `total_cents` must equal the line-item aggregate. The expected result for the sample is HTTP `201` with PDF generation data; other order states remain outside the generation boundary.

Every write carries `Idempotency-Key: developer-order-<order_id>`. A repeated delivery of the same order therefore identifies the same operation. The client decodes `{ok, data, error, metadata}` before interpreting the HTTP status, returns business rejection details to the handler, and retries HTTP 429 with `Retry-After` or exponential delay.

The one real gotcha is ordering the checks: decode the envelope before branching on status. That keeps structured 4xx decisions available to the caller instead of flattening them into transport errors.

## Verify the decision

```sh
go test ./...
go build ./...
```

`TestCreateInvoiceDecision` is table-driven. Its accepted row expects exactly one PDF request containing the commit and diagnostics. Its rejected rows expect no request when the build is running, the release is pending, or the computed total differs.

## Wiring it up for real: Devtools Invoice PDF Go

Quick start is above. For a real deployment you'll also need: The details below apply to Devtools Invoice PDF Go.

**Account & key**

**Devtools Invoice PDF Go:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Devtools Invoice PDF Go: PDF**
- **Devtools Invoice PDF Go:** Generation draws on credit; large/complex documents cost more — watch `GET /v1/account/usage`.
