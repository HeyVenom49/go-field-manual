// The protobuf wire format, encoded and decoded by hand with protowire, for
// the ReserveRequest message in inventory.proto. Generated code does exactly
// this for you.
package main

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/encoding/protowire"
)

func main() {
	// ReserveRequest{sku: "KETTLE-1", quantity: 3, order_id: "A1"}
	var b []byte
	b = protowire.AppendTag(b, 1, protowire.BytesType) // field 1, length-delimited
	b = protowire.AppendString(b, "KETTLE-1")
	b = protowire.AppendTag(b, 2, protowire.VarintType) // field 2, varint
	b = protowire.AppendVarint(b, 3)
	b = protowire.AppendTag(b, 3, protowire.BytesType)
	b = protowire.AppendString(b, "A1")
	fmt.Printf("protobuf: % x  (%d bytes)\n", b, len(b))

	j, _ := json.Marshal(map[string]any{"sku": "KETTLE-1", "quantity": 3, "order_id": "A1"})
	fmt.Printf("JSON:     %s  (%d bytes)\n", j, len(j))

	// Each field starts with a tag byte: (field_number << 3) | wire_type.
	fmt.Printf("tag 0x0a = field %d, type %d (bytes)\n", 0x0a>>3, 0x0a&7)
	fmt.Printf("tag 0x10 = field %d, type %d (varint)\n", 0x10>>3, 0x10&7)

	// A newer client adds field 5 (say, warehouse). An old server that doesn't
	// know field 5 skips it, which is why adding fields is backward compatible.
	b = protowire.AppendTag(b, 5, protowire.BytesType)
	b = protowire.AppendString(b, "BLR-2")
	decode(b)

	// Varints use 1 byte for small numbers and grow as needed.
	for _, v := range []uint64{1, 127, 128, 300, 1 << 20} {
		fmt.Printf("varint %-7d → % x\n", v, protowire.AppendVarint(nil, v))
	}
}

// decode reads the fields an "old" server knows (1–3) and skips the rest.
func decode(b []byte) {
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		b = b[n:]
		switch {
		case num == 1 && typ == protowire.BytesType:
			v, n := protowire.ConsumeString(b)
			fmt.Println("  sku:", v)
			b = b[n:]
		case num == 2 && typ == protowire.VarintType:
			v, n := protowire.ConsumeVarint(b)
			fmt.Println("  quantity:", v)
			b = b[n:]
		case num == 3 && typ == protowire.BytesType:
			v, n := protowire.ConsumeString(b)
			fmt.Println("  order_id:", v)
			b = b[n:]
		default:
			n := protowire.ConsumeFieldValue(num, typ, b)
			fmt.Printf("  (skipped unknown field %d, %d bytes)\n", num, n)
			b = b[n:]
		}
	}
}
