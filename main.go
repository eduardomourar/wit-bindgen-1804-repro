// Minimal reproduction for
// https://github.com/bytecodealliance/wit-bindgen/issues/1804.
//
// The guest makes many sequential wasi:http/client.send calls (plus
// interleaved wasi:clocks waits) within one component instance, using
// go.bytecodealliance.org/wasi's wasihttp.DefaultClient - the officially
// maintained net/http adapter componentize-go's own README points to for
// building wasi:http components.
//
// Pacing the loop with wasi:clocks/monotonic-clock#wait-for rather than
// time.Sleep: the latter is a blocking WASIp1 API that hasn't been
// upstreamed into the Go runtime for WASIp3 yet (see
// https://github.com/bytecodealliance/componentize-go/issues/91) and on
// its own produces an unrelated "export failed to produce a result"
// trap, which would otherwise mask whatever this repro is actually
// trying to isolate.
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"

	"github.com/eduardomourar/wit-bindgen-1804-repro/internal/wasi/wasi_clocks_monotonic_clock"
	"go.bytecodealliance.org/wasi/wasihttp"
)

const (
	targetURL     = "http://127.0.0.1:8080/"
	requestCount  = 200
	clockWaitEach = 5 // send a wasi:clocks sleep every N requests
)

func runMain() int {
	client := wasihttp.DefaultClient

	failures := 0
	for i := 0; i < requestCount; i++ {
		body := bytes.NewReader([]byte(fmt.Sprintf(`{"seq":%d}`, i)))
		req, err := http.NewRequest(http.MethodPost, targetURL, body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "request %d: build error: %v\n", i, err)
			failures++
			continue
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			failures++
			fmt.Fprintf(os.Stderr, "request %d: FAILED: %v\n", i, err)
		} else {
			resp.Body.Close()
			fmt.Printf("request %d: ok (status %d)\n", i, resp.StatusCode)
		}

		if i%clockWaitEach == 0 {
			wasi_clocks_monotonic_clock.WaitFor(10_000_000) // 10ms, in nanoseconds
		}
	}

	fmt.Printf("done: %d/%d requests failed\n", failures, requestCount)
	if failures > 0 {
		return 1
	}
	return 0
}
