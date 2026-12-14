//go:build darwin

package idiomatic_test

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/frameworks/foundation"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/libraries/libproc"
)

func Example_process() {
	pid := foundation.CurrentProcess().PID()
	path, err := libproc.Path(pid)
	if err != nil {
		panic(err)
	}
	fmt.Println(pid == os.Getpid(), path != "")
	// Output: true true
}

func Example_arguments() {
	args := []string{"a file.txt", "--verbose"}
	task := foundation.NewTask().WithArgs(args...)
	fmt.Printf("%q\n", task.Arguments())
	// Output: ["a file.txt" "--verbose"]
}

func Example_request() {
	req, err := foundation.NewHTTPRequest("https://example.org/a%2Fb?name=Mac%20Mini")
	if err != nil {
		panic(err)
	}
	req.WithMethod(http.MethodPost).
		WithBody([]byte("hello")).
		WithTimeout(15 * time.Second)

	// Inspect the request without sending it.
	fmt.Println(req.HTTPMethod(), req.URL(), string(req.HTTPBody()))
	// Output: POST https://example.org/a%2Fb?name=Mac%20Mini hello
}
