// What a gRPC unary call looks like on the wire, built with only net/http
// (unencrypted HTTP/2, Go 1.24+) and protowire: a POST to
// /package.Service/Method, a length-prefixed protobuf body, and the status in
// HTTP trailers. Real code uses google.golang.org/grpc and generated stubs;
// this shows what they do underneath.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"

	"google.golang.org/protobuf/encoding/protowire"
)

// frame adds gRPC's 5-byte prefix: 1 byte "compressed" flag + 4-byte length.
func frame(msg []byte) []byte {
	out := make([]byte, 5, 5+len(msg))
	binary.BigEndian.PutUint32(out[1:], uint32(len(msg)))
	return append(out, msg...)
}

func unframe(b []byte) []byte {
	n := binary.BigEndian.Uint32(b[1:5])
	return b[5 : 5+n]
}

var stock = map[string]int32{"KETTLE-1": 10}

func reserve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	msg := unframe(body)
	var sku string
	var qty int32
	for len(msg) > 0 { // decode ReserveRequest
		num, typ, n := protowire.ConsumeTag(msg)
		msg = msg[n:]
		switch num {
		case 1:
			sku, n = protowire.ConsumeString(msg)
		case 2:
			var v uint64
			v, n = protowire.ConsumeVarint(msg)
			qty = int32(v)
		default:
			n = protowire.ConsumeFieldValue(num, typ, msg)
		}
		msg = msg[n:]
	}

	w.Header().Set("Content-Type", "application/grpc")
	w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
	avail, ok := stock[sku]
	if !ok {
		w.Header().Set("Grpc-Status", "5") // NOT_FOUND
		w.Header().Set("Grpc-Message", "sku "+sku+" unknown")
		return
	}
	if avail < qty {
		w.Header().Set("Grpc-Status", "9") // FAILED_PRECONDITION
		w.Header().Set("Grpc-Message", "insufficient stock")
		return
	}
	stock[sku] -= qty
	var resp []byte // ReserveResponse{reservation_id: "R-1", remaining: …}
	resp = protowire.AppendTag(resp, 1, protowire.BytesType)
	resp = protowire.AppendString(resp, "R-1")
	resp = protowire.AppendTag(resp, 2, protowire.VarintType)
	resp = protowire.AppendVarint(resp, uint64(stock[sku]))
	w.Write(frame(resp))
	w.Header().Set("Grpc-Status", "0") // OK, sent as a trailer after the body
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /inventory.v1.Inventory/Reserve", reserve)

	var protos http.Protocols
	protos.SetUnencryptedHTTP2(true) // gRPC requires HTTP/2
	srv := &http.Server{Handler: mux, Protocols: &protos}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go srv.Serve(ln)
	defer srv.Close()

	client := &http.Client{Transport: &http.Transport{Protocols: &protos}}
	call := func(sku string, qty uint64) {
		var req []byte
		req = protowire.AppendTag(req, 1, protowire.BytesType)
		req = protowire.AppendString(req, sku)
		req = protowire.AppendTag(req, 2, protowire.VarintType)
		req = protowire.AppendVarint(req, qty)

		hreq, _ := http.NewRequest("POST", "http://"+ln.Addr().String()+"/inventory.v1.Inventory/Reserve", bytes.NewReader(frame(req)))
		hreq.Header.Set("Content-Type", "application/grpc")
		hreq.Header.Set("Te", "trailers")
		resp, err := client.Do(hreq)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body) // trailers are available after the body is read
		fmt.Printf("Reserve(%s, %d) over %s: grpc-status=%s", sku, qty, resp.Proto, resp.Trailer.Get("Grpc-Status"))
		if m := resp.Trailer.Get("Grpc-Message"); m != "" {
			fmt.Printf(" message=%q", m)
		}
		if len(body) > 0 {
			fmt.Printf(" response=% x", unframe(body))
		}
		fmt.Println()
	}
	call("KETTLE-1", 3)
	call("KETTLE-1", 50)
	call("TOASTER-9", 1)
}
