// Custom JSON for a type: money stored as integer paise, sent as a decimal
// string. Plus UseNumber, to keep large IDs exact.
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Money int64 // paise; never float64 for money

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(fmt.Sprintf("%d.%02d", m/100, m%100))
}

func (m *Money) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("money must be a string like \"12.50\"")
	}
	rupees, paise, _ := strings.Cut(s, ".")
	r, err1 := strconv.ParseInt(rupees, 10, 64)
	p, err2 := strconv.ParseInt(paise+"00"[len(paise):], 10, 64)
	if err1 != nil || err2 != nil || len(paise) > 2 {
		return fmt.Errorf("invalid money %q", s)
	}
	*m = Money(r*100 + p)
	return nil
}

type Invoice struct {
	Total Money `json:"total"`
}

func main() {
	b, _ := json.Marshal(Invoice{Total: 149950})
	fmt.Println("marshal:  ", string(b))

	var inv Invoice
	fmt.Println("unmarshal:", json.Unmarshal([]byte(`{"total":"12.5"}`), &inv), int64(inv.Total), "paise")
	fmt.Println("bad input:", json.Unmarshal([]byte(`{"total":12.5}`), &inv))

	// Into `any`, JSON numbers become float64 and lose precision past 2^53.
	big := `{"id": 9007199254740993}`
	var m map[string]any
	json.Unmarshal([]byte(big), &m)
	fmt.Printf("float64:   %.0f\n", m["id"])

	dec := json.NewDecoder(strings.NewReader(big))
	dec.UseNumber()
	dec.Decode(&m)
	fmt.Println("UseNumber:", m["id"])
}
