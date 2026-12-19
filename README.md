<div align="center">

# Go SDK for the Agentic Commerce Protocol

[![Go Reference](https://pkg.go.dev/badge/github.com/sumup/acp.svg)](https://pkg.go.dev/github.com/sumup/acp)
[![CI Status](https://github.com/sumup/acp/workflows/CI/badge.svg)](https://github.com/sumup/acp/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/sumup/acp)](./LICENSE)

</div>

Go SDK for the [Agentic Commerce Protocol](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol) (ACP), targeting the stable API version [`2026-04-17`](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol/tree/main/spec/2026-04-17).

```bash
go get github.com/sumup/acp
```

## Packages

| Package | Use |
| --- | --- |
| [`acpcheckout`](https://pkg.go.dev/github.com/sumup/acp/acpcheckout) | Serve seller-hosted checkout sessions. |
| [`acpcart`](https://pkg.go.dev/github.com/sumup/acp/acpcart) | Serve seller-hosted pre-checkout carts. |
| [`acppayment`](https://pkg.go.dev/github.com/sumup/acp/acppayment) | Serve delegated payment tokenization. |
| [`acpauthentication`](https://pkg.go.dev/github.com/sumup/acp/acpauthentication) | Serve delegated 3DS authentication. |
| [`acpfeed`](https://pkg.go.dev/github.com/sumup/acp/acpfeed) | Call an agent-hosted Feed API. |
| [`acpdiscovery`](https://pkg.go.dev/github.com/sumup/acp/acpdiscovery) | Serve `/.well-known/acp.json`. |
| [`acpwebhook`](https://pkg.go.dev/github.com/sumup/acp/acpwebhook) | Send signed order lifecycle events. |
| [`acpauth`](https://pkg.go.dev/github.com/sumup/acp/acpauth) | Implement bearer-token authorization. |
| [`signature`](https://pkg.go.dev/github.com/sumup/acp/signature) | Verify optional signed ACP requests. |
| [`acpdiscount`](https://pkg.go.dev/github.com/sumup/acp/acpdiscount), [`acpextension`](https://pkg.go.dev/github.com/sumup/acp/acpextension) | Use generated extension models. |

## Server handlers

The checkout, cart, payment, and authentication packages expose a `Provider` interface and a `net/http` handler. Implement the interface, supply an `acpauth.Authorizer`, and mount the handler directly or into an existing `http.ServeMux` with `WithServeMux`.

These handlers validate JSON payloads and ACP headers. Send `API-Version: 2026-04-17` and `Authorization: Bearer <token>` on authenticated service requests. Mutating checkout, cart, and delegated-payment requests also require `Idempotency-Key`; the OpenAPI definitions describe endpoint-specific exceptions. Discovery is public and does not use those headers.

Providers own persistence, idempotent replay, and conflicts between concurrent requests. The handlers require the idempotency header and pass it through `acp.RequestContext`; they do not store or replay responses. When returning a cached checkout or delegated payment result, set `acp.RequestContextFromContext(ctx).IdempotentReplayed = true` before returning. The handler then sends `Idempotent-Replayed: true`.

### Preview fields

Checkout uses the stable schema by default. To accept the [draft checkout fields](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol/blob/7fdd78df677a94dce04c770644b0fbbb1401272b/spec/unreleased/openapi/openapi.agentic_checkout.yaml), configure the handler with:

```go
handler := acpcheckout.NewHandler(provider, authorizer, acpcheckout.WithUnreleasedFields())
```

Continue sending `API-Version: 2026-04-17`. Items can include a product URL and a suggested price. Verify the price against the referenced feed and observation time before honoring it. Enable this option only if your provider applies final `fulfillment_details` in `CompleteSession` before processing payment.

The feed client also reads optional [feed update IDs](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol/blob/7fdd78df677a94dce04c770644b0fbbb1401272b/spec/unreleased/openapi/openapi.feed.yaml). Compare the upsert response’s `FeedUpdateId` with each product’s `LastUpdateId` on a subsequent read. Both can be nil. Upserts omit the read-only field `last_update_id`.

### Checkout example

Run the in-memory example:

```bash
go run ./examples/checkout
```

Create and complete a session with spec-valid minimal payloads:

```bash
curl -sS -X POST http://localhost:8080/checkout_sessions \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer demo-key' \
  -H 'API-Version: 2026-04-17' \
  -H 'Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000' \
  -d '{
        "line_items": [{"id": "latte"}],
        "currency": "eur",
        "capabilities": {}
      }'

curl -sS -X POST http://localhost:8080/checkout_sessions/<session_id>/complete \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer demo-key' \
  -H 'API-Version: 2026-04-17' \
  -H 'Idempotency-Key: 550e8400-e29b-41d4-a716-446655440001' \
  -d '{
        "payment_data": {
          "handler_id": "card_tokenized",
          "instrument": {
            "type": "card",
            "credential": {"type": "spt", "token": "spt_demo"}
          }
        }
      }'
```

### Delegated payment example

```bash
go run ./examples/delegated_payment
```

In another terminal:

```bash
curl -sS -X POST http://localhost:8080/agentic_commerce/delegate_payment \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer demo-key' \
  -H 'API-Version: 2026-04-17' \
  -H 'Idempotency-Key: 550e8400-e29b-41d4-a716-446655440002' \
  -d '{
        "payment_method": {
          "type": "card",
          "card_number_type": "fpan",
          "number": "4242424242424242",
          "exp_month": "11",
          "exp_year": "2030",
          "display_last4": "4242",
          "display_card_funding_type": "credit",
          "metadata": {"issuer": "demo-bank"}
        },
        "allowance": {
          "reason": "one_time",
          "max_amount": 2000,
          "currency": "eur",
          "checkout_session_id": "cs_000001",
          "merchant_id": "demo-merchant",
          "expires_at": "2027-12-31T23:59:59Z"
        },
        "risk_signals": [],
        "metadata": {"source": "sample"}
      }'
```

## Feed client

The stable Feed API is hosted by agents and called by merchants. It is a push model: merchants create feed metadata and partially upsert products by `Product.id`.

```go
country := "US"
client, err := acpfeed.NewClientWithResponses(agentURL)
if err != nil {
	return err
}

response, err := client.CreateFeedWithResponse(ctx, acpfeed.CreateFeedRequest{
	TargetCountry: &country,
})
if err != nil {
	return err
}
if response.JSON201 == nil {
	return fmt.Errorf("create feed: %s", response.Status())
}
```

See the executable examples on [pkg.go.dev](https://pkg.go.dev/github.com/sumup/acp) for discovery, webhooks, request signing, and feed upserts.

## Development

The vendored specs were checked against upstream's stable `spec/2026-04-17/` snapshot at [commit `7fdd78d`](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol/tree/7fdd78df677a94dce04c770644b0fbbb1401272b/spec/2026-04-17). Cart and webhook specifications bundle upstream cross-file references into local components. Checkout models are generated from the additive draft snapshot at the same commit. Both checkout schemas are vendored for request validation. The feed generator adds the two optional response fields through an overlay. The discovery helper follows the separate [discovery proposal](https://github.com/agentic-commerce-protocol/agentic-commerce-protocol/blob/7fdd78df677a94dce04c770644b0fbbb1401272b/rfcs/rfc.discovery.md).

Generated models and gomock providers use the pinned Go tools in `go.mod`. Edit the specs, provider interfaces, or generator configuration, then run:

```bash
make generate
make fmt
make lint
make test
make vet
make tidy-check
```

Tests use isolated parallel cases, `t.Context()`, and `testing/synctest` for time-dependent behavior. Real HTTP tests and executable examples use local `httptest` servers. CI runs race-enabled tests in shuffled order on Go 1.26.6 (the module minimum) and Go 1.27, and checks module tidiness and generated-code consistency. Run `make generate-check` on a clean checkout to reproduce the generation check.

## License

[Apache 2.0](./LICENSE)
