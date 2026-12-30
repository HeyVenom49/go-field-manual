# How dukaan would scale

Numbers marked *estimate* are back-of-the-envelope (Topic 53), not
measurements. Measure before acting on any of them (Topic 49).

## Where it stands

- One Go program, run as 3+ copies (pods) behind a Kubernetes Service.
  Each copy keeps no state of its own that matters: sessions, orders,
  stock and the outbox are in Postgres; the product cache is in Redis.
- One exception: the login rate limiter counts in memory, per copy.
- Measured: serving one page of products from the memory store takes
  about 7 µs inside the program (Topic 49's benchmark). The Go code is
  not where the time goes; the network and the database are.

## The load, roughly (*estimate*)

A busy regional shop: 200,000 visits a day, 10 product pages per visit,
2% of visits buy.

| | per day | average per second | peak (10× average) |
|---|---|---|---|
| product reads | 2,000,000 | ~23 | ~230 |
| orders | 4,000 | ~0.05 | ~1 |

Reads outnumber writes about 500 to 1. So: serve reads from the cache,
and keep checkout correct before making it fast.

## What breaks first, in order

1. **Database connections.** pgxpool's default pool size is the larger of
   4 and `runtime.NumCPU()`, and `NumCPU` counts the *node's* cores, not
   the pod's CPU limit. On a 32-core node every pod opens up to 32
   connections; 10 pods (the HPA's maximum) is 320, and Postgres allows
   100 by default. Fix: set `pool_max_conns` in the URL (4–8 per pod is
   plenty here), and put PgBouncer in front when there are many pods.
2. **One hot product.** Checkout locks the product row (`FOR UPDATE`). In a
   flash sale on one SKU, every order for it waits its turn. Each lock is
   held for one short transaction, so this is fine up to a few hundred
   orders a second for one item (*estimate*). Beyond that: take stock with
   a single conditional `UPDATE … WHERE stock >= $1`, or split the stock
   into buckets.
3. **The login limiter.** It counts per pod: with 3 pods an attacker gets
   15 tries a minute, not 5. Fix: count in Redis (`INCR` with `EXPIRE`),
   shared by every pod.
4. **The outbox.** Every pod runs a worker; `FOR UPDATE SKIP LOCKED` keeps
   them from sending twice. At much higher volume, publish to a broker
   (NATS, Kafka, SQS) from the outbox instead of emailing directly, and
   let separate services react to `order.paid`.

## Next steps, when the numbers say so

- **Read replicas** for product listing when cache misses load the primary.
- **A CDN or HTTP caching** for public product pages (they're the same for
  everyone; orders and accounts are not).
- **Split a service out** only when a part needs to scale or deploy on its
  own. Inventory would go first; `docs/grpc.md` sketches the contract.
- **Sharding** (orders by customer) is last: a single well-tuned Postgres
  takes thousands of simple writes a second (*estimate*), far beyond this
  shop's peak.
