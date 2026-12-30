// Package pgstore keeps the shop's products and orders in Postgres.
package pgstore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/page"
)

// Store is a checkout.Store backed by a pool of Postgres connections.
// It's safe for many goroutines at once: the pool hands each query its
// own connection.
type Store struct {
	pool *pgxpool.Pool
}

// New wraps an open pool. Call Migrate first.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

const productCols = "sku, name, category, price_paise, stock"

func scanProduct(row pgx.Row) (catalog.Product, error) {
	var p catalog.Product
	err := row.Scan(&p.SKU, &p.Name, &p.Category, &p.Price, &p.Stock)
	return p, err
}

func (s *Store) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	p, err := scanProduct(s.pool.QueryRow(ctx, "SELECT "+productCols+" FROM products WHERE sku = $1", sku))
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Product{}, fmt.Errorf("get product %s: %w", sku, catalog.ErrNotFound)
	}
	return p, err
}

func (s *Store) ListProducts(ctx context.Context, offset, limit int) (page.Page[catalog.Product], error) {
	offset, limit = page.Bounds(offset, limit)
	out := page.Page[catalog.Product]{Offset: offset, Limit: limit, Items: []catalog.Product{}}
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM products").Scan(&out.Total); err != nil {
		return out, err
	}
	// $1, $2 are parameters: values never go into the SQL text itself,
	// so a value can't change what the query does (no SQL injection).
	rows, err := s.pool.Query(ctx, "SELECT "+productCols+" FROM products ORDER BY sku OFFSET $1 LIMIT $2", offset, limit)
	if err != nil {
		return out, err
	}
	out.Items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (catalog.Product, error) { return scanProduct(r) })
	return out, err
}

// UpsertProduct adds a product, or replaces the one with the same SKU.
func (s *Store) UpsertProduct(ctx context.Context, p catalog.Product) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO products (`+productCols+`) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (sku) DO UPDATE SET name = $2, category = $3, price_paise = $4, stock = $5`,
		p.SKU, p.Name, p.Category, p.Price, p.Stock)
	return err
}

// PlaceOrder saves a pending order and takes its stock in one
// transaction: either all of it happens, or none of it.
//
// SELECT … FOR UPDATE locks each product row until the transaction ends,
// so two checkouts can't both read "1 left" and both take it. Rows are
// locked in SKU order: if every transaction locks in the same order, two
// of them can never each hold a row the other one is waiting for (a
// deadlock).
func (s *Store) PlaceOrder(ctx context.Context, o order.Order) error {
	want := map[string]int{}
	for _, l := range o.Lines {
		want[l.SKU] += l.Qty
	}
	if o.CreatedAt.IsZero() {
		o.Touch(time.Now())
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, sku := range slices.Sorted(maps.Keys(want)) {
			var stock int
			err := tx.QueryRow(ctx, "SELECT stock FROM products WHERE sku = $1 FOR UPDATE", sku).Scan(&stock)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("place order: %s: %w", sku, catalog.ErrNotFound)
			}
			if err != nil {
				return err
			}
			if stock < want[sku] {
				return &checkout.OutOfStockError{SKU: sku, Want: want[sku], Have: stock}
			}
			if _, err := tx.Exec(ctx, "UPDATE products SET stock = stock - $2 WHERE sku = $1", sku, want[sku]); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO orders (id, customer_id, total_paise, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)`, o.ID, o.CustomerID, o.Total, o.Status, o.CreatedAt, o.UpdatedAt)
		if err != nil {
			return err
		}
		for i, l := range o.Lines {
			_, err := tx.Exec(ctx, `INSERT INTO order_lines (order_id, line_no, sku, qty, price_paise)
				VALUES ($1, $2, $3, $4, $5)`, o.ID, i, l.SKU, l.Qty, l.Price)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) GetOrder(ctx context.Context, id string) (order.Order, error) {
	var o order.Order
	err := s.pool.QueryRow(ctx, `SELECT id, customer_id, total_paise, status, created_at, updated_at
		FROM orders WHERE id = $1`, id).Scan(&o.ID, &o.CustomerID, &o.Total, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, fmt.Errorf("get order %s: %w", id, order.ErrNotFound)
	}
	if err != nil {
		return o, err
	}
	rows, err := s.pool.Query(ctx, "SELECT sku, qty, price_paise FROM order_lines WHERE order_id = $1 ORDER BY line_no", id)
	if err != nil {
		return o, err
	}
	o.Lines, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (order.Line, error) {
		var l order.Line
		err := r.Scan(&l.SKU, &l.Qty, &l.Price)
		return l, err
	})
	return o, err
}

// SetStatus moves an order on. Cancelling puts its stock back, once:
// the order row is locked first, so two cancels at the same moment
// can't both see "not cancelled yet".
func (s *Store) SetStatus(ctx context.Context, id string, st order.Status) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var cur order.Status
		err := tx.QueryRow(ctx, "SELECT status FROM orders WHERE id = $1 FOR UPDATE", id).Scan(&cur)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("set status %s: %w", id, order.ErrNotFound)
		}
		if err != nil {
			return err
		}
		if cur == order.Cancelled {
			return errors.New("set status: order is already cancelled")
		}
		if st == order.Cancelled {
			rows, err := tx.Query(ctx, "SELECT sku, sum(qty) FROM order_lines WHERE order_id = $1 GROUP BY sku ORDER BY sku", id)
			if err != nil {
				return err
			}
			type back struct {
				sku string
				qty int
			}
			give, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (back, error) {
				var b back
				err := r.Scan(&b.sku, &b.qty)
				return b, err
			})
			if err != nil {
				return err
			}
			for _, b := range give { // SKU order again, same as PlaceOrder
				if _, err := tx.Exec(ctx, "UPDATE products SET stock = stock + $2 WHERE sku = $1", b.sku, b.qty); err != nil {
					return err
				}
			}
		}
		if st == order.Paid { // the receipt's event, in the same transaction (Topic 42)
			if _, err := tx.Exec(ctx, "INSERT INTO outbox (topic, order_id) VALUES ('order.paid', $1)", id); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE orders SET status = $2, updated_at = now() WHERE id = $1", id, st)
		return err
	})
}

var _ checkout.Store = (*Store)(nil) // the compiler checks Store has every method
