package export_wasi_cli_0_3_0_run

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	. "wit_component/wasi_clocks_0_3_0_monotonic_clock"

	. "go.bytecodealliance.org/pkg/wit/types"
	"go.bytecodealliance.org/wasi/wasihttp"
)

const (
	targetURL     = "http://127.0.0.1:8080/"
	requestCount  = 200
	clockWaitEach = 5 // send a wasi:clocks sleep every N requests
)

func Run() Result[Unit, Unit] {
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
			WaitFor(10000000)
		}
	}

	fmt.Printf("done: %d/%d requests failed\n", failures, requestCount)
	if failures > 0 {
		return Err[Unit, Unit](Unit{})
	} else {
		return Ok[Unit, Unit](Unit{})
	}
}
