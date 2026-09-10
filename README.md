# Generate a PDF invoice from a developer-tools order

Let's look at the payload first.

```sh
export INFRAI_API_KEY="your-key"
go run ./cmd/invoice-service
```

You need to wait until the build and release records actually settle. Then you post the order.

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

Here is the trick. The service checks the aggregate, build state, and release state. Then it sends the HTML straight to Infrai. You get to use one endpoint over plain REST. This means your binary stays clean. No heavy PDF runtime. No extra SDK to install. A good request just hands back the stored document data and response metadata inside the API envelope.

## Pipeline contract

Think of the input as a developer-tools order. It has line items, a single build event, one release operation, and some diagnostic labels.

The state transition is strict. `build.status` has to be `succeeded`. `release.status` needs to be `released`. `total_cents` must match the line-item aggregate exactly. If everything lines up, you get HTTP `201` back with the PDF generation data. Any other order state just sits outside the generation boundary.

Idempotency matters here. Every write carries `Idempotency-Key: developer-order-<order_id>`. If you deliver the exact same order twice, the system knows it is the same operation.

When the client responds, decode `{ok, data, error, metadata}` before you even look at the HTTP status. Pass the business rejection details back to the handler. If you hit an HTTP 429, retry with `Retry-After` or use an exponential delay.

Here is the main gotcha. You must order your checks right. Decode the envelope first. Branch on the status second. This keeps your structured 4xx decisions intact for the caller. Otherwise, you just flatten them into generic transport errors.

## Verify the decision

Check the test setup.

```sh
go test ./...
go build ./...
```

The verification logic in `TestCreateInvoiceDecision` is table-driven. The accepted row looks for exactly one PDF request. It needs the commit and the diagnostics. The rejected rows expect zero requests. This happens when the build is still running, the release is pending, or the computed total is wrong.

## Wiring it up for real: Devtools Invoice PDF Go

The quick start covers the basics. Real deployments need a bit more. The details below apply specifically to Devtools Invoice PDF Go.

**Account & key**

**Devtools Invoice PDF Go:** Grab a key from the [Infrai console](https://infrai.cc). You get one wallet for AI, email, storage, and more. Every capability is just a plain REST call. To manage credit and limits: https://docs.infrai.cc.

**Devtools Invoice PDF Go: PDF**
- **Devtools Invoice PDF Go:** Generation uses your credit. Bigger or more complex documents cost a bit more. Keep an eye on `GET /v1/account/usage`.