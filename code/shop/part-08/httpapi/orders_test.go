package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

var errDeclinedForTest = errors.New("card declined")

func TestCreateOrder(t *testing.T) {
	s := newShop(t)
	w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":2},{"sku":"JAR-03","qty":1}]}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", w.Code, w.Body)
	}
	var o map[string]any
	json.Unmarshal(w.Body.Bytes(), &o)
	if o["status"] != "paid" || o["total"] != 51250.0 || o["total_display"] != "₹512.50" {
		t.Errorf("order = %v", o)
	}
	loc := w.Header().Get("Location")
	if loc != "/v1/orders/"+o["id"].(string) {
		t.Errorf("Location = %q, want /v1/orders/%v", loc, o["id"])
	}
	// The Location really does lead to the order.
	if g := s.do(t, "GET", loc, ""); g.Code != http.StatusOK || !strings.Contains(g.Body.String(), `"status":"paid"`) {
		t.Errorf("GET %s = %d %s", loc, g.Code, g.Body)
	}
}

func TestCreateOrderOutOfStock(t *testing.T) {
	w := newShop(t).do(t, "POST", "/v1/orders", `{"lines":[{"sku":"MUG-02","qty":2}]}`)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"detail":"not enough MUG-02: want 2, have 1"`) {
		t.Errorf("status = %d body %s, want 409 saying what's short", w.Code, w.Body)
	}
}

func TestCreateOrderBadInput(t *testing.T) {
	s := newShop(t)
	for _, c := range []struct {
		name, body string
		want       int
	}{
		{"unknown field", `{"lines":[{"sku":"TEA-01","qty":1}],"price":1}`, http.StatusBadRequest},
		{"not JSON", `{"lines":`, http.StatusBadRequest},
		{"two objects", `{"lines":[]} {"lines":[]}`, http.StatusBadRequest},
		{"empty cart", `{"lines":[]}`, http.StatusBadRequest},
		{"qty 0", `{"lines":[{"sku":"TEA-01","qty":0}]}`, http.StatusBadRequest},
		{"unknown sku", `{"lines":[{"sku":"NOPE-1","qty":1}]}`, http.StatusBadRequest},
	} {
		if w := s.do(t, "POST", "/v1/orders", c.body); w.Code != c.want {
			t.Errorf("%s: status = %d, want %d; body %s", c.name, w.Code, c.want, w.Body)
		}
	}
}

func TestCreateOrderTooBig(t *testing.T) {
	big := `{"lines":[` + strings.Repeat(`{"sku":"TEA-01","qty":1},`, 60000) + `{"sku":"TEA-01","qty":1}]}`
	if w := newShop(t).do(t, "POST", "/v1/orders", big); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", w.Code)
	}
}

func TestCreateOrderPaymentDeclined(t *testing.T) {
	s := newShop(t)
	s.pay.Fail = errDeclinedForTest
	if w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`); w.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502 (the payment provider said no)", w.Code)
	}
}

func TestGetOrderMissing(t *testing.T) {
	if w := newShop(t).do(t, "GET", "/v1/orders/ord_nope", ""); w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestListPaging(t *testing.T) {
	s := newShop(t)
	w := s.do(t, "GET", "/v1/products?offset=1&limit=1", "")
	// JSON field names are lowercase, like every other field the API sends.
	for _, key := range []string{`"items":`, `"offset":1`, `"limit":1`, `"total":3`} {
		if !strings.Contains(w.Body.String(), key) {
			t.Errorf("body %s is missing %s", w.Body, key)
		}
	}
	var p struct {
		Items                []map[string]any
		Offset, Limit, Total int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("%v: %s", err, w.Body)
	}
	// Products come in SKU order: JAR-03, MUG-02, TEA-01.
	if p.Total != 3 || p.Offset != 1 || p.Limit != 1 || len(p.Items) != 1 || p.Items[0]["sku"] != "MUG-02" {
		t.Errorf("page = %+v", p)
	}
	if w := s.do(t, "GET", "/v1/products?limit=abc", ""); w.Code != http.StatusBadRequest {
		t.Errorf("limit=abc: status = %d, want 400", w.Code)
	}
}
