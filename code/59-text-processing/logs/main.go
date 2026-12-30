// Parsing a few log lines with logparse, then summarizing them.
package main

import (
	"fmt"
	"strings"

	"goguide/59-text-processing/logparse"
)

const logs = `2026-12-29T10:00:00Z level=info msg="server started" port=8080
2026-12-29T10:00:05Z level=warn msg="disk 91% full" host=db1
2026-12-29T10:00:09Z level=error msg="payment failed" order=ORD-2026-0042 reason="card \"declined\""
this line is garbage
2026-12-29T10:01:00Z level=warn msg="slow query" ms=1250`

func main() {
	counts := map[string]int{}
	for i, line := range strings.Split(logs, "\n") {
		e, err := logparse.Parse(line)
		if err != nil {
			fmt.Printf("line %d: %v\n", i+1, err)
			continue
		}
		counts[e.Level]++
		fmt.Printf("line %d: %-5s %-15q %v\n", i+1, e.Level, e.Msg, e.Fields)
	}
	fmt.Println("info:", counts["info"], "warn:", counts["warn"], "error:", counts["error"])
}
