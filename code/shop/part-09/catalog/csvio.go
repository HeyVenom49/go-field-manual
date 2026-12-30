package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/you/dukaan/internal/sku"
	"github.com/you/dukaan/money"
)

// ErrTooBig means a file was bigger than the limit it was read with.
var ErrTooBig = errors.New("file is bigger than the limit")

// ReadCSV streams a catalog file: fn gets each product as soon as its
// line is read, so a 10 MB file never sits in memory at once. It reads
// at most limit bytes (a negative limit means no limit), and stops at
// the first mistake with an error naming its line. It returns how many
// products fn accepted.
func ReadCSV(r io.Reader, limit int64, fn func(Product) error) (int, error) {
	if limit >= 0 {
		r = &limitReader{r: r, left: limit}
	}
	cr := csv.NewReader(r) // csv reads through a bufio.Reader: one small buffer, refilled
	cr.FieldsPerRecord = len(csvHeader)
	cr.ReuseRecord = true // one slice for every line, not a new one each time
	header, err := cr.Read()
	if err != nil {
		return 0, fmt.Errorf("line 1: %w", err)
	}
	if !slices.Equal(header, csvHeader) {
		return 0, errors.New("line 1: header must be sku,name,category,price,stock")
	}
	n := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			return n, nil
		}
		if errors.Is(err, ErrTooBig) {
			return n, err
		}
		if pe, ok := errors.AsType[*csv.ParseError](err); ok {
			return n, fmt.Errorf("line %d: %w", pe.StartLine, pe.Err)
		}
		if err != nil {
			return n, err
		}
		line, _ := cr.FieldPos(0) // the real line, even after a quoted field with a newline in it
		p, err := parseRecord(rec)
		if err != nil {
			return n, fmt.Errorf("line %d: %w", line, err)
		}
		if err := fn(p); err != nil {
			return n, fmt.Errorf("line %d: %w", line, err)
		}
		n++
	}
}

func parseRecord(rec []string) (Product, error) {
	code, err := sku.Normalize(rec[0])
	if err != nil {
		return Product{}, err
	}
	price, err := money.Parse(rec[3])
	if err != nil {
		return Product{}, err
	}
	stock, err := strconv.Atoi(rec[4])
	if err != nil || stock < 0 {
		return Product{}, fmt.Errorf("bad stock %q", rec[4])
	}
	return Product{SKU: code, Name: rec[1], Category: rec[2], Price: price, Stock: stock}, nil
}

// limitReader is io.LimitReader, except that going past the limit is an
// error (ErrTooBig) rather than a quiet end of file that would look like
// a complete, shorter catalog.
type limitReader struct {
	r    io.Reader
	left int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	if l.left < 0 {
		return 0, ErrTooBig
	}
	if int64(len(p)) > l.left+1 {
		p = p[:l.left+1] // one byte more than allowed tells "too big" from "exactly the limit"
	}
	n, err := l.r.Read(p)
	l.left -= int64(n)
	if l.left < 0 {
		return n, ErrTooBig
	}
	return n, err
}

// WriteCSV writes products in the format ReadCSV reads. products is a
// sequence of (product, error) pairs, so a store failing halfway through
// stops the export with its error.
func WriteCSV(w io.Writer, products iter.Seq2[Product, error]) error {
	cw := csv.NewWriter(w) // buffered: call Flush, then check Error
	cw.Write(csvHeader)
	for p, err := range products {
		if err != nil {
			return err
		}
		cw.Write([]string{p.SKU, p.Name, p.Category, plain(p.Price), strconv.Itoa(p.Stock)})
	}
	cw.Flush()
	return cw.Error()
}

// plain writes a price the way the file has it: "199.50", no ₹ sign.
func plain(p money.Paise) string {
	return fmt.Sprintf("%d.%02d", p/100, p%100)
}

// ExportFile writes the products to path all at once, or not at all. It
// writes a temporary file in the same folder, then renames it over path.
// A rename within one folder is atomic: anyone reading path sees the old
// file or the new one, never half of one. On any error the old file is
// left alone and the temporary file is removed.
func ExportFile(path string, products iter.Seq2[Product, error]) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if err := WriteCSV(tmp, products); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil { // on disk before the rename makes it visible
		return err
	}
	if err := tmp.Close(); err != nil { // a write error can show up only here
		return err
	}
	return os.Rename(tmp.Name(), path)
}
