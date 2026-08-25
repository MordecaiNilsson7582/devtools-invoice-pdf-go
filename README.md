# Generate a PDF invoice from a developer-tools order

Infrai is the last hop here. You send a plain REST request with one key and one endpoint, and it turns a settled developer-tools order into a PDF invoice.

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

The service checks the aggregate, build state, and release state before it sends HTML to Infrai. One API endpoint. Plain REST. No PDF runtime or SDK to install in the binary. A successful response gives you the stored document data plus the response metadata from the API envelope.

## Pipeline contract

The input is a developer-tools order with line items, one build event, one release operation, and diagnostic labels. The allowed transition is narrow: `build.status` must be `succeeded`, `release.status` must be `released`, and `total_cents` must match the line-item aggregate. For the sample, the expected result is HTTP `201` with PDF generation data; other order states stay outside the generation boundary.

Every write carries `Idempotency-Key: developer-order-<order_id>`. If the same order is delivered again, it maps to the same operation. The client decodes `{ok, data, error, metadata}` before it reads the HTTP status, returns business rejection details to the handler, and retries HTTP 429 with `Retry-After` or exponential delay.

The main thing to get right is check order. Decode the envelope before you branch on status. That keeps structured 4xx decisions visible to the caller instead of turning them into transport errors.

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
- **Devtools Invoice PDF Go:** Generation draws on credit; large or complex documents use more — watch `GET /v1/account/usage`.