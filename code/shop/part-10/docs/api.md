# dukaan HTTP API

JSON in, JSON out. Prices are whole paise (`25000` = ₹250.00); responses
also carry the text version (`price_display`, `total_display`).

Every error has one shape ("problem details", RFC 9457), with
`Content-Type: application/problem+json`:

```json
{"type":"about:blank","title":"Conflict","status":409,"detail":"not enough MUG-02: want 5, have 1"}
```

Every response carries `X-Request-ID` (yours, if you sent a short plain
one) and security headers. Request bodies over 1 MiB get 413; unknown
JSON fields get 400. Cross-site browser POSTs get 403.

## Health

| Request | Response |
|---|---|
| `GET /healthz` | `200 ok`: the program is running (liveness) |
| `GET /readyz` | `200 ready`, or `503` while shutting down or when the database doesn't answer (readiness) |

## Products (public)

| Request | Response |
|---|---|
| `GET /v1/products?offset=0&limit=20` | `200 {"items":[product…],"offset":0,"limit":20,"total":5}`. Limit 0 means 20; at most 100. `400` if offset or limit isn't a whole number. |
| `GET /v1/products/{sku}` | `200 product`, or `404` |

A product:

```json
{"sku":"TEA-01","name":"Assam tea 250g","category":"Tea","price":25000,"price_display":"₹250.00","stock":40}
```

## Accounts

| Request | Response |
|---|---|
| `POST /v1/signup` `{"email","password"}` | `201 {"id","email"}`. `400` bad email, or password not 10–72 bytes. `409` email taken. |
| `POST /v1/login` `{"email","password"}` | `204` with a `dukaan_session` cookie (HttpOnly, Secure, SameSite=Lax, 7 days). `401 "email or password is wrong"` for either mistake. `429` with `Retry-After` after 5 tries a minute from one IP. |
| `POST /v1/logout` | `204`; the session is deleted and the cookie cleared |

## Orders (logged in)

All need the session cookie: `401 "log in first"` without it.

| Request | Response |
|---|---|
| `POST /v1/orders` `{"lines":[{"sku","qty"}]}` with header `Idempotency-Key` | `201 order` and `Location: /v1/orders/{id}`. Same key and body again: the same order. See errors below. |
| `GET /v1/orders` | `200 {"items":[order…]}`, newest first, at most 50 |
| `GET /v1/orders/{id}` | `200 order`; `404` if it doesn't exist *or isn't yours* |

An order:

```json
{"id":"ord_3f9c…","status":"paid","total":33000,"total_display":"₹330.00",
 "lines":[{"sku":"DAL-06","qty":2,"price":16500}],"created_at":"2026-12-30T14:03:11Z"}
```

Errors from `POST /v1/orders`:

| Status | When |
|---|---|
| `400` | no `Idempotency-Key`; empty cart; quantity below 1; a SKU the shop doesn't sell; bad JSON |
| `409` | not enough stock (`detail` says how many there are), or the first request with this key is still running (`Retry-After: 1`) |
| `422` | this key was already used for a different order |
| `502` | the payment didn't go through; nothing was charged |

## Admin (admin accounts only)

`401` without a session, `403 "admins only"` for other accounts.
`dukaanctl users promote EMAIL` makes an account an admin.

| Request | Response |
|---|---|
| `POST /v1/admin/products` `{"sku","name","category","price","stock"}` | `201 product` and `Location`. `400` invalid, `409` SKU exists. |
| `PATCH /v1/admin/products/{sku}` with any of `{"name","category","price","stock"}` | `200 product`. Fields you leave out don't change. `404` no such SKU. |

## Metrics

`GET /metrics` on the metrics port (`DUKAAN_METRICS_ADDR`, default
`:9090`), never on the public port: `dukaan_http_requests_total`,
`dukaan_http_request_duration_seconds`, `dukaan_orders_total`,
`dukaan_outbox_pending`, plus Go runtime metrics.
