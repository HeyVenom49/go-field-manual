# Where gRPC would fit in dukaan

dukaan is one program with a JSON API, and that's the right shape for a
shop this size: one thing to deploy, one database, no network calls
inside a checkout.

gRPC earns its place when the shop is split into services that call each
other many times a second. The first split most shops make is
**inventory**: stock lives in its own service, owned by the warehouse
team, and the shop asks it to reserve and release stock.

## What would change

| Now | With an inventory service over gRPC |
|---|---|
| `checkout.Store.PlaceOrder` takes stock in the same Postgres transaction as the order | the shop calls `Inventory.Reserve` over the network, then saves the order |
| one transaction: all or nothing | two systems: a reservation can succeed while the order insert fails, so reservations need a timeout and a `Release` call (a saga) |
| `ErrOutOfStock` is a Go value | it's a gRPC status: `codes.FailedPrecondition` with the SKU in the details |
| a function call: nanoseconds, can't fail on its own | a network call: needs a deadline (`context.WithTimeout`), retries for `codes.Unavailable` only, and the circuit breaker from Topic 43 |

## The contract

```proto
syntax = "proto3";
package dukaan.inventory.v1;

service Inventory {
  // Reserve takes stock for an order, all lines or none.
  // Same order_id twice reserves once (the call is idempotent).
  rpc Reserve(ReserveRequest) returns (ReserveResponse);
  rpc Release(ReleaseRequest) returns (ReleaseResponse);
}

message Line {
  string sku = 1;
  int32 qty = 2;
}

message ReserveRequest {
  string order_id = 1;
  repeated Line lines = 2;
}
message ReserveResponse {}

message ReleaseRequest { string order_id = 1; }
message ReleaseResponse {}
```

Field numbers, not names, go on the wire: a field can be renamed freely,
but its number must never be reused for something else.

## Why not now

Splitting adds a network hop, a second deploy, and partial failure to
every checkout. Do it when a team boundary or a scaling need demands it,
not before. The `checkout.Store` interface is the seam that makes the
split possible later without touching checkout itself.
