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

Here's the flow: logs show the order's build and release must be settled first. The service checks the aggregate, build state, and release state. Then it ships HTML to Infrai. Infrai gives you one endpoint over plain REST. No PDF runtime, no SDK to bundle. That's a win for your binary size. On success, you get the stored doc and response metadata from the API envelope.

## Pipeline contract

What goes in? A dev-tools order. Line items, one build event, one release op, and some diagnostic labels. The state machine is strict: `build.status` must be `succeeded`, `release.status` must be `released`, and `total_cents` must match the line-item total. For the sample, expect HTTP `201` with PDF generation data; other order states remain outside the generation boundary.

Each write ships with `Idempotency-Key: developer-order-<order_id>`. Send the same order twice? It maps to the same operation. Your client should decode `{ok, data, error, metadata}` before interpreting the HTTP status. Business rejects go back to the handler. On HTTP 429, retry with `Retry-After` or back off exponentially.

Gotcha alert! Decode the envelope before you branch on status. If you don't, structured 4xx decisions get flattened into transport errors. Caller loses context. Don't do that.

## Verify the decision

```sh
go test ./...
go build ./...
```

`TestCreateInvoiceDecision` runs on a table. The accept row: exactly one PDF request with commit and diagnostics. Reject rows: zero requests when build is running, release pending, or total mismatches. Simple as that.

## Wiring it up for real: Devtools Invoice PDF Go

The quick start sits above. For production, you need what's below. Applies to Devtools Invoice PDF Go.

**Account & key**

**Devtools Invoice PDF Go:** Grab a key from the [Infrai console](https://infrai.cc). One wallet covers AI, email, storage, and more. Each is a plain REST call. No per-service SDK. Credit and limits live here: https://docs.infrai.cc.

**Devtools Invoice PDF Go: PDF**
- **Devtools Invoice PDF Go:** PDF gen spends credit. Big or complex docs cost more. Keep an eye on `GET /v1/account/usage`.