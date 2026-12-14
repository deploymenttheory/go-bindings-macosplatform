//go:build darwin

package acceptance_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/frameworks/appkit"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/frameworks/foundation"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/libraries/libproc"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/runtime/purego"
)

func TestGoAPIProcess(t *testing.T) {
	runIsolated(t, "public API process", func(t *testing.T) {
		pid := foundation.CurrentProcess().PID()
		if pid != os.Getpid() {
			t.Fatalf("PID = %d, want %d", pid, os.Getpid())
		}
		path, err := libproc.Path(pid)
		if err != nil {
			t.Fatal(err)
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		a, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(a, b) {
			t.Errorf("got %q, want %q", path, exe)
		}
		for _, invalid := range []int{-1, 0, 1<<32 + pid} {
			if _, err := libproc.Path(invalid); err == nil {
				t.Errorf("invalid PID accepted: %d", invalid)
			}
		}
		args := []string{"a b", "–", ""}
		task := foundation.NewTask()
		if task.WithArgs(args...) != task || !slices.Equal(task.Arguments(), args) {
			t.Fatal("task argument round trip")
		}
		if len(task.WithArgs().Arguments()) != 0 {
			t.Fatal("WithArgs must replace the list")
		}
	})
}

func TestGoAPIRequest(t *testing.T) {
	runIsolated(t, "public API request", func(t *testing.T) {
		const address = "https://example.com/a%2Fb?q=a%20b"
		req, err := foundation.NewHTTPRequest(address)
		if err != nil {
			t.Fatal(err)
		}
		body := []byte{0, 1, 2}
		if req.WithMethod("POST").WithBody(body).WithTimeout(1500*time.Millisecond) != req {
			t.Fatal("receiver changed")
		}
		body[1] = 99
		if req.URL() != address || req.HTTPMethod() != "POST" || req.TimeoutInterval() != 1.5 || !bytes.Equal(req.HTTPBody(), []byte{0, 1, 2}) {
			t.Fatal("request round trip")
		}
		task := foundation.SharedSession().NewDataTask(req)
		if task == nil {
			t.Fatal("nil data task")
		}
		defer task.Cancel()
		if original := task.OriginalRequest(); original == nil || original.URL() != address {
			t.Fatal("task lost the requested URL")
		}
		if req.WithBody(nil).HTTPBody() != nil {
			t.Fatal("body was not cleared")
		}
		for _, invalid := range []string{"file:///tmp/sample", "/tmp/sample", "https://", "https://example.com/%zz"} {
			if _, err := foundation.NewHTTPRequest(invalid); err == nil {
				t.Errorf("accepted %q", invalid)
			}
		}
		cfg := foundation.EphemeralSessionConfiguration().WithRequestTimeout(2500 * time.Millisecond).WithResourceTimeout(time.Minute)
		if cfg.TimeoutIntervalForRequest() != 2.5 || cfg.TimeoutIntervalForResource() != 60 {
			t.Fatal("timeout conversion")
		}
	})
}

func TestGoAPIReader(t *testing.T) {
	runIsolated(t, "public API reader", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "some text")
		if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
			t.Fatal(err)
		}
		h, err := foundation.FileHandleForReadingFromURL(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := h.CloseAndReturnError(); err != nil {
				t.Error(err)
			}
		}()
		if n, err := h.Read(nil); n != 0 || err != nil {
			t.Fatalf("empty read: %d, %v", n, err)
		}
		b, err := io.ReadAll(h)
		if err != nil || string(b) != "hello" {
			t.Fatalf("read: %q, %v", b, err)
		}
		if n, err := h.Read(make([]byte, 1)); n != 0 || err != io.EOF {
			t.Fatalf("end: %d, %v", n, err)
		}
	})
}

func TestGoAPILookup(t *testing.T) {
	runIsolated(t, "public API defaults", func(t *testing.T) {
		d := foundation.StandardUserDefaults()
		key := fmt.Sprintf("go-sdk-check-%d-%d", os.Getpid(), time.Now().UnixNano())
		if _, ok := d.LookupString(key); ok {
			t.Fatal("expected missing key")
		}
		defer d.RemoveObjectForKey(key)
		d.SetObjectForKey(foundation.NewStringWithString(""), key)
		if v, ok := d.LookupString(key); !ok || v != "" {
			t.Fatal("empty value treated as absent")
		}
	})
}

func TestGoAPIWindow(t *testing.T) {
	if _, err := appkit.NewWindow(appkit.WindowOptions{}); err == nil {
		t.Fatal("accepted invalid dimensions")
	}
	if os.Getenv("GO_BINDINGS_GUI_TEST") != "1" {
		t.Skip("set GO_BINDINGS_GUI_TEST=1 in a graphical login session")
	}
	runIsolated(t, "public API window", func(t *testing.T) {
		purego.Main(func() { _ = appkit.SharedApplication() })
		w, err := appkit.NewWindow(appkit.WindowOptions{Width: 820, Height: 480, Resizable: true, Title: "Library"})
		if err != nil {
			t.Fatal(err)
		}
		defer purego.Main(func() { w.Close(); w.Release() })
		if w.Title() != "Library" || !w.IsResizable() || w.IsReleasedWhenClosed() {
			t.Fatal("window options")
		}
		w.SetTitle("Updated")
		if w.Title() != "Updated" {
			t.Fatal("title did not change")
		}
	})
}
