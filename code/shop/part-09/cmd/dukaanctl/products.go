package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"

	"github.com/spf13/cobra"

	"github.com/you/dukaan/catalog"
)

// maxImport is the biggest catalog file import reads: 10 MiB is about
// 300,000 products, far more than one shop has.
const maxImport = 10 << 20

func productsCmd(d *deps) *cobra.Command {
	products := &cobra.Command{Use: "products", Short: "Import and export the catalog", Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return usageError{errors.New("say what to do with products")}
		}}
	products.AddCommand(&cobra.Command{
		Use:   "import FILE",
		Short: "Add or update products from a CSV file (- reads stdin)",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var in io.Reader = d.stdin
			if args[0] != "-" {
				f, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer f.Close() // only read, so Close can't lose anything
				in = f
			}
			store, closeStore, err := d.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeStore()
			n, err := catalog.ReadCSV(in, maxImport, func(p catalog.Product) error {
				return store.UpsertProduct(cmd.Context(), p)
			})
			if err != nil {
				return fmt.Errorf("%s: %w (the %d products before it were imported)", args[0], err, n)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "imported %d products\n", n)
			return nil
		},
	})
	products.AddCommand(&cobra.Command{
		Use:   "export [FILE]",
		Short: "Write every product as CSV, to FILE or to stdout",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, closeStore, err := d.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeStore()
			all := allProducts(cmd.Context(), store)
			if len(args) == 0 {
				return catalog.WriteCSV(cmd.OutOrStdout(), all)
			}
			return catalog.ExportFile(args[0], all)
		},
	})
	return products
}

// allProducts walks the store page by page, so a big catalog is never
// loaded at once.
func allProducts(ctx context.Context, store ctlStore) iter.Seq2[catalog.Product, error] {
	return func(yield func(catalog.Product, error) bool) {
		for offset := 0; ; {
			p, err := store.ListProducts(ctx, offset, 100)
			if err != nil {
				yield(catalog.Product{}, err)
				return
			}
			for _, prod := range p.Items {
				if !yield(prod, nil) {
					return
				}
			}
			offset += len(p.Items)
			if len(p.Items) == 0 || offset >= p.Total {
				return
			}
		}
	}
}
