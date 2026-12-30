// Struct tags control how fields become JSON keys.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Order struct {
	ID        string    `json:"id"`
	Customer  string    `json:"customer_id"`         // renamed
	Items     []Item    `json:"items"`               // nil slice → null (see v2 below)
	Note      string    `json:"note,omitempty"`      // omitted when ""
	Discount  int       `json:"discount,omitzero"`   // omitted when 0
	ShippedAt time.Time `json:"shipped_at,omitzero"` // omitempty never omits a struct; omitzero does
	CardToken string    `json:"-"`                   // never serialized
	internal  int       // unexported: invisible to encoding/json
}

type Item struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

func main() {
	o := Order{ID: "A1", Customer: "c-9", Items: []Item{{"KETTLE-1", 2}}, CardToken: "tok_secret", internal: 7}
	b, _ := json.MarshalIndent(o, "", "  ")
	fmt.Println(string(b))

	// Decoding: keys match field names case-insensitively in v1; unknown keys
	// are silently ignored, unless you ask the Decoder to reject them.
	body := `{"id":"B2","customer_id":"c-1","items":[],"coupon":"FREE"}`
	var in Order
	fmt.Println("lenient:", json.Unmarshal([]byte(body), &in), "→ id", in.ID)

	dec := json.NewDecoder(strings.NewReader(body))
	dec.DisallowUnknownFields()
	fmt.Println("strict: ", dec.Decode(&in))
}
