# HTTP API (FR-API-01 to FR-API-04)

The facility's driving HTTP API, implemented in `internal/adapters/http` and
called by `liqctl` (`internal/adapters/cli`). The machine-readable description
is the OpenAPI document below. Conventions follow it.

## Conventions

- Bodies are JSON (`Content-Type: application/json`), camelCase, strict: unknown
  members, duplicate members, trailing data and bodies over 64 KiB (413) are
  rejected with 400.
- Quantities, prices and money are decimal strings (`"12.5"`), never JSON
  numbers. Basis points (`...Bp`) are JSON integers. Instants are RFC 3339 with
  a zone and are returned in UTC.
- `X-API-Key` authenticates every route except `GET /healthz`. The server keeps
  only the SHA-256 of each key (config `auth.api_keys`). A key is bound to one
  provider or one venue; the acting provider or venue is always the key's
  principal. Missing or unknown key is 401, a key of the wrong kind or naming
  another principal is 403.
- `Idempotency-Key` (1 to 128 characters of `A-Za-z0-9._:~-`) is required on
  every POST. The same key and an equivalent body returns the original 2xx
  response without new side effects; the same key with a different body is 422
  `idempotency_key_reuse`. A key is scoped by caller, method and path. Failed
  responses are not cached.
- Every response carries `X-Request-Id` (a well-formed client value is honoured).
  Errors are `{"error":{"code","message"},"requestId"}`.

## Error mapping

| Domain error | Status | Code |
|---|---|---|
| `ErrMarketOpen` | 409 | `market_open` |
| `ErrWindowBinding` | 409 | `window_binding` |
| `ErrInsufficientEscrow` | 422 | `insufficient_escrow` |
| `ErrNotFound` | 404 | `not_found` |
| `ErrConflict` (after the use case's retries) | 409 | `conflict` |
| `ErrInvalidTransition` | 409 | `invalid_transition` |
| `ErrStalePrice` | 503 | `stale_price` |
| validation (`ErrInvalidValue`, malformed input) | 400 | `invalid_request` |
| anything else | 500 | `internal` |

Adapter codes: `unauthorized` 401, `forbidden` 403, `idempotency_key_required`
400, `idempotency_key_reuse` 422, `payload_too_large` 413,
`unsupported_media_type` 415, `method_not_allowed` 405.

## OpenAPI

```yaml
openapi: 3.0.3
info:
  title: Committed Liquidation Capacity Facility API
  version: "1"
servers:
  - url: http://localhost:8080
security:
  - ApiKey: []
paths:
  /healthz:
    get:
      summary: Liveness; the only unauthenticated route.
      security: []
      responses:
        "200": {description: ok}
  /v1/providers:
    post:
      summary: Register a provider or liquidator (provider key).
      parameters: [{$ref: "#/components/parameters/IdempotencyKey"}]
      requestBody: {$ref: "#/components/requestBodies/RegisterProvider"}
      responses:
        "201": {description: registered, content: {application/json: {schema: {$ref: "#/components/schemas/ProviderCreated"}}}}
        "400": {$ref: "#/components/responses/Error"}
        "401": {$ref: "#/components/responses/Error"}
        "403": {$ref: "#/components/responses/Error"}
        "422": {$ref: "#/components/responses/Error"}
  /v1/commitments:
    post:
      summary: Post a commitment (provider key; the provider is the key's principal).
      parameters: [{$ref: "#/components/parameters/IdempotencyKey"}]
      requestBody: {$ref: "#/components/requestBodies/PostCommitment"}
      responses:
        "201": {description: posted, content: {application/json: {schema: {$ref: "#/components/schemas/CommitmentCreated"}}}}
        "400": {$ref: "#/components/responses/Error"}
        "409": {$ref: "#/components/responses/Error"}
        "422": {$ref: "#/components/responses/Error"}
        "503": {$ref: "#/components/responses/Error"}
  /v1/commitments/{id}/cancel:
    post:
      summary: Cancel a Posted commitment before its window starts (provider key).
      parameters:
        - {$ref: "#/components/parameters/IdempotencyKey"}
        - {name: id, in: path, required: true, schema: {type: string}}
      requestBody: {$ref: "#/components/requestBodies/AssetOnly"}
      responses:
        "204": {description: cancelled}
        "404": {$ref: "#/components/responses/Error"}
        "409": {$ref: "#/components/responses/Error"}
  /v1/capacity/curve:
    get:
      summary: Available capacity per discount tier (any key).
      parameters:
        - {name: symbol, in: query, required: true, schema: {type: string}}
        - {name: chain, in: query, required: true, schema: {type: string}}
        - {name: address, in: query, required: true, schema: {type: string}}
        - {name: at, in: query, required: false, schema: {type: string, format: date-time}}
      responses:
        "200": {description: curve, content: {application/json: {schema: {$ref: "#/components/schemas/Curve"}}}}
        "400": {$ref: "#/components/responses/Error"}
        "503": {$ref: "#/components/responses/Error"}
  /v1/liquidations:
    post:
      summary: Submit a liquidation request (venue key).
      parameters: [{$ref: "#/components/parameters/IdempotencyKey"}]
      requestBody: {$ref: "#/components/requestBodies/SubmitLiquidation"}
      responses:
        "201": {description: accepted, content: {application/json: {schema: {$ref: "#/components/schemas/RequestCreated"}}}}
        "400": {$ref: "#/components/responses/Error"}
        "409": {$ref: "#/components/responses/Error"}
    get:
      summary: Requests of the calling venue for a position (venue key).
      parameters:
        - {name: positionId, in: query, required: true, schema: {type: string}}
      responses:
        "200": {description: requests, content: {application/json: {schema: {$ref: "#/components/schemas/RequestList"}}}}
        "400": {$ref: "#/components/responses/Error"}
  /v1/liquidations/{id}:
    get:
      summary: Request status (venue key; another venue's request is 404).
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses:
        "200": {description: request, content: {application/json: {schema: {$ref: "#/components/schemas/Request"}}}}
        "404": {$ref: "#/components/responses/Error"}
  /v1/liquidations/{id}/cure:
    post:
      summary: The borrower repaid or added collateral (venue key; body empty or {}).
      parameters:
        - {$ref: "#/components/parameters/IdempotencyKey"}
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        "204": {description: cured}
        "404": {$ref: "#/components/responses/Error"}
        "409": {$ref: "#/components/responses/Error"}
  /v1/liquidations/{id}/cancel:
    post:
      summary: Cancel a request (venue key).
      parameters:
        - {$ref: "#/components/parameters/IdempotencyKey"}
        - {name: id, in: path, required: true, schema: {type: string}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [reason]
              additionalProperties: false
              properties:
                reason: {type: string, enum: [venue_cancelled, liquidated_elsewhere]}
      responses:
        "204": {description: cancelled}
        "404": {$ref: "#/components/responses/Error"}
        "409": {$ref: "#/components/responses/Error"}
  /v1/auctions/bids:
    post:
      summary: Place a bid in the asset's open auction (provider key).
      parameters: [{$ref: "#/components/parameters/IdempotencyKey"}]
      requestBody: {$ref: "#/components/requestBodies/PlaceBid"}
      responses:
        "201": {description: placed, content: {application/json: {schema: {$ref: "#/components/schemas/BidCreated"}}}}
        "404": {$ref: "#/components/responses/Error"}
        "422": {$ref: "#/components/responses/Error"}
  /v1/auctions/indicative:
    get:
      summary: Indicative clearing price and volume of the open auction (any key).
      parameters:
        - {name: symbol, in: query, required: true, schema: {type: string}}
        - {name: chain, in: query, required: true, schema: {type: string}}
        - {name: address, in: query, required: true, schema: {type: string}}
      responses:
        "200": {description: indicative view, content: {application/json: {schema: {$ref: "#/components/schemas/Indicative"}}}}
        "404": {$ref: "#/components/responses/Error"}
  /v1/escrow/{providerId}/deposits:
    post:
      summary: Deposit into the caller's escrow (provider key; providerId is the principal).
      parameters:
        - {$ref: "#/components/parameters/IdempotencyKey"}
        - {name: providerId, in: path, required: true, schema: {type: string}}
      requestBody: {$ref: "#/components/requestBodies/Amount"}
      responses:
        "204": {description: deposited}
        "403": {$ref: "#/components/responses/Error"}
  /v1/escrow/{providerId}/withdrawals:
    post:
      summary: Withdraw free escrow (provider key; providerId is the principal).
      parameters:
        - {$ref: "#/components/parameters/IdempotencyKey"}
        - {name: providerId, in: path, required: true, schema: {type: string}}
      requestBody: {$ref: "#/components/requestBodies/Amount"}
      responses:
        "204": {description: withdrawn}
        "422": {$ref: "#/components/responses/Error"}
  /v1/escrow/{providerId}/balance:
    get:
      summary: Escrow balances (provider key; providerId is the principal).
      parameters: [{name: providerId, in: path, required: true, schema: {type: string}}]
      responses:
        "200": {description: balance, content: {application/json: {schema: {$ref: "#/components/schemas/Balance"}}}}
        "404": {$ref: "#/components/responses/Error"}
  /v1/reconciliation:
    get:
      summary: Reconciliation report, the caller's own breaks only (provider key).
      responses:
        "200": {description: report, content: {application/json: {schema: {$ref: "#/components/schemas/Report"}}}}
components:
  securitySchemes:
    ApiKey: {type: apiKey, in: header, name: X-API-Key}
  parameters:
    IdempotencyKey:
      name: Idempotency-Key
      in: header
      required: true
      schema: {type: string, minLength: 1, maxLength: 128, pattern: "^[A-Za-z0-9._:~-]+$"}
  responses:
    Error:
      description: Error (see the mapping table; 401, 403, 404, 409, 422, 503 among others).
      content: {application/json: {schema: {$ref: "#/components/schemas/Error"}}}
  requestBodies:
    RegisterProvider:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [displayName, settlementAddress]
            additionalProperties: false
            properties:
              displayName: {type: string}
              settlementAddress: {type: string}
    AssetOnly:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [asset]
            additionalProperties: false
            properties:
              asset: {$ref: "#/components/schemas/Asset"}
    PostCommitment:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [asset, windowStart, windowEnd, quantity, discountBp]
            additionalProperties: false
            properties:
              providerId: {type: string, description: "optional; must equal the key's principal"}
              asset: {$ref: "#/components/schemas/Asset"}
              windowStart: {type: string, format: date-time}
              windowEnd: {type: string, format: date-time}
              quantity: {$ref: "#/components/schemas/Decimal"}
              discountBp: {type: integer, minimum: 0, maximum: 10000}
              feeBp: {type: integer, minimum: 0, maximum: 10000, default: 0}
    SubmitLiquidation:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [positionId, asset, quantity, maxDiscountBp, eligibleAt, healthFactorBp]
            additionalProperties: false
            properties:
              venueId: {type: string, description: "optional; must equal the key's principal"}
              positionId: {type: string}
              asset: {$ref: "#/components/schemas/Asset"}
              quantity: {$ref: "#/components/schemas/Decimal"}
              maxDiscountBp: {type: integer, minimum: 0, maximum: 10000}
              eligibleAt: {type: string, format: date-time}
              healthFactorBp: {type: integer, minimum: 0, maximum: 10000}
              estimatedShortfall: {$ref: "#/components/schemas/Decimal"}
    PlaceBid:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [asset, limitPrice, quantity]
            additionalProperties: false
            properties:
              providerId: {type: string, description: "optional; must equal the key's principal"}
              asset: {$ref: "#/components/schemas/Asset"}
              limitPrice: {$ref: "#/components/schemas/Decimal"}
              quantity: {$ref: "#/components/schemas/Decimal"}
    Amount:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [amount]
            additionalProperties: false
            properties:
              amount: {$ref: "#/components/schemas/Decimal"}
  schemas:
    Decimal: {type: string, description: "exact decimal string, e.g. 12.5; never a JSON number"}
    Asset:
      type: object
      required: [symbol, chain, address]
      additionalProperties: false
      properties:
        symbol: {type: string}
        chain: {type: string}
        address: {type: string}
    Error:
      type: object
      properties:
        error:
          type: object
          properties:
            code: {type: string}
            message: {type: string}
        requestId: {type: string}
    ProviderCreated: {type: object, properties: {providerId: {type: string}}}
    CommitmentCreated: {type: object, properties: {commitmentId: {type: string}}}
    RequestCreated: {type: object, properties: {requestId: {type: string}}}
    BidCreated: {type: object, properties: {bidId: {type: string}}}
    Curve:
      type: object
      properties:
        asset: {$ref: "#/components/schemas/Asset"}
        at: {type: string, format: date-time}
        tiers:
          type: array
          items:
            type: object
            properties:
              discountBp: {type: integer}
              quantity: {$ref: "#/components/schemas/Decimal"}
              cumulative: {$ref: "#/components/schemas/Decimal"}
    Request:
      type: object
      properties:
        requestId: {type: string}
        parentRequestId: {type: string}
        venueId: {type: string}
        positionId: {type: string}
        asset: {$ref: "#/components/schemas/Asset"}
        state: {type: string, enum: [pending, reserved, queued, in_auction, settling, filled, auctioned, returned_to_venue, cured, cancelled]}
        cancelReason: {type: string, enum: [venue_cancelled, liquidated_elsewhere]}
        quantity: {$ref: "#/components/schemas/Decimal"}
        filledQuantity: {$ref: "#/components/schemas/Decimal"}
        maxDiscountBp: {type: integer}
        eligibleAt: {type: string, format: date-time}
        sequence: {type: integer}
        shortfall: {$ref: "#/components/schemas/Decimal"}
        fillIds: {type: array, items: {type: string}}
        updatedAt: {type: string, format: date-time}
    RequestList:
      type: object
      properties:
        requests: {type: array, items: {$ref: "#/components/schemas/Request"}}
    Indicative:
      type: object
      properties:
        auctionId: {type: string}
        asset: {$ref: "#/components/schemas/Asset"}
        state: {type: string, enum: [scheduled, collecting]}
        referencePrice: {$ref: "#/components/schemas/Decimal"}
        hasIndicative: {type: boolean}
        indicativePrice: {$ref: "#/components/schemas/Decimal"}
        indicativeVolume: {$ref: "#/components/schemas/Decimal"}
        collectUntil: {type: string, format: date-time}
        publishedAt: {type: string, format: date-time}
    Balance:
      type: object
      properties:
        providerId: {type: string}
        total: {$ref: "#/components/schemas/Decimal"}
        locked: {$ref: "#/components/schemas/Decimal"}
        free: {$ref: "#/components/schemas/Decimal"}
        accruedFees: {$ref: "#/components/schemas/Decimal"}
    Report:
      type: object
      properties:
        ranAt: {type: string, format: date-time}
        providersChecked: {type: integer}
        breaks:
          type: array
          items:
            type: object
            properties:
              providerId: {type: string}
              field: {type: string, enum: [total, locked]}
              ledger: {$ref: "#/components/schemas/Decimal"}
              settlement: {$ref: "#/components/schemas/Decimal"}
              difference: {$ref: "#/components/schemas/Decimal"}
```

## Observability (NFR-10)

One JSON log line per request (`log/slog`) with `request_id`, `aggregate_id`,
`method`, `route`, `status`, `duration_ms` and, on failure, `error_code`.
Prometheus series (`Metrics.Handler()`, served by cmd on a separate listener):
`liq_queue_depth`, `liq_available_capacity`, `liq_fills_total`,
`liq_auction_volume`, `liq_reservation_expiries_total` (label `asset`) and
`liq_http_request_duration_seconds` (labels `method`, `route`, `status`).
OpenTelemetry spans (one per request, named `METHOD route`; per-use-case spans
are not emitted, see D-L10-01) go to the stdout exporter when a trace writer is
configured. In `cmd/liqfacility` the business series are fed from the event bus
after each event (fills, auction volume, TTL expiries, queue depth, available
capacity) and `/metrics` is served on the API listener.

## Starting the server (API keys required)

`configs/liqfacility.example.yaml` ships with `auth.api_keys: []`. The server
refuses to start with an empty key set (`http.New` rejects it): this is
intended, an API with no credentials would either be open or unusable. Add at
least one key before starting, as `kind` (`provider` or `venue`), `principal`
and `sha256_hex` of the secret, for example `printf %s "$SECRET" | sha256sum`.
