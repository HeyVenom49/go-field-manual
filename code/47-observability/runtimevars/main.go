// Built-in observability with no dependencies: expvar publishes counters as
// JSON on /debug/vars, and runtime/metrics exposes the runtime's own
// measurements (GC, scheduler, memory) by stable name.
package main

import (
	"encoding/json"
	"expvar"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime/metrics"
)

var (
	linksCreated = expvar.NewInt("links_created")
	cacheHits    = expvar.NewMap("cache")
)

func main() {
	linksCreated.Add(3)
	cacheHits.Add("hit", 41)
	cacheHits.Add("miss", 9)

	// expvar registers itself on http.DefaultServeMux at /debug/vars.
	// In production, serve it (and pprof) on an internal-only port.
	srv := httptest.NewServer(http.DefaultServeMux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/debug/vars")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var vars map[string]json.RawMessage
	json.NewDecoder(resp.Body).Decode(&vars)
	fmt.Println("links_created:", string(vars["links_created"]))
	fmt.Println("cache:        ", string(vars["cache"]))
	_, hasMem := vars["memstats"]
	_, hasCmd := vars["cmdline"]
	fmt.Println("also published automatically: memstats", hasMem, "cmdline", hasCmd)

	// runtime/metrics: read a few runtime measurements by name.
	samples := []metrics.Sample{
		{Name: "/gc/gogc:percent"},
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/memory/classes/heap/objects:bytes"},
	}
	metrics.Read(samples)
	fmt.Println("GOGC:", samples[0].Value.Uint64(), "(the default)")
	fmt.Println("goroutines > 0:", samples[1].Value.Uint64() > 0)
	fmt.Println("heap object bytes > 0:", samples[2].Value.Uint64() > 0)

	n := 0
	for _, d := range metrics.All() {
		if d.Name != "" {
			n++
		}
	}
	fmt.Println("runtime/metrics publishes", map[bool]string{true: "over 50", false: "fewer than 50"}[n > 50], "metrics")
}
