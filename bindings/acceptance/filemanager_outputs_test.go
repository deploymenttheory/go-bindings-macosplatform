//go:build darwin

package acceptance_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/frameworks/foundation"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/runtime/errkit"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/runtime/purego"
	"github.com/deploymenttheory/go-bindings-macosplatform/bindings/runtime/rt"
	"github.com/ebitengine/purego/objc"
)

// A native test double exercises the actual message send and writes through
// both pointer arguments. No user files are moved or published.
func TestFileManagerObjectOutputs(t *testing.T) {
	runIsolated(t, "FileManager object outputs", func(t *testing.T) {
		const domain = "GoBindingsOutputTest"
		const dst = "/tmp/moved file"
		expires := time.Unix(1700000000, 0)
		var success, withError bool
		var calls int
		writeOutput := func(out, failure *objc.ID) {
			if out == nil || failure == nil || out == failure || *out != 0 || *failure != 0 {
				t.Error("expected two separate, empty output slots")
				return
			}
			calls++
			*out = rt.FileURL(dst)
			if withError {
				*failure = objc.ID(objc.GetClass("NSError")).Send(objc.RegisterName("errorWithDomain:code:userInfo:"), purego.NSString(domain), 42, objc.ID(0))
			}
		}
		methods := []objc.MethodDef{
			{Cmd: objc.RegisterName("trashItemAtURL:resultingItemURL:error:"),
				Fn: func(_ objc.ID, _ objc.SEL, src objc.ID, out, failure *objc.ID) bool {
					if rt.URLString(src) != "/tmp/original" {
						t.Error("unexpected source URL")
					}
					writeOutput(out, failure)
					return success
				}},
			{Cmd: objc.RegisterName("replaceItemAtURL:withItemAtURL:backupItemName:options:resultingItemURL:error:"),
				Fn: func(_ objc.ID, _ objc.SEL, original, replacement, backup objc.ID, options uint64, out, failure *objc.ID) bool {
					if rt.URLString(original) != "/tmp/original" || rt.URLString(replacement) != "/tmp/replacement" || purego.GoString(backup) != "backup" || options != 1 {
						t.Error("incorrect replacement arguments")
					}
					writeOutput(out, failure)
					return success
				}},
			{Cmd: objc.RegisterName("URLForPublishingUbiquitousItemAtURL:expirationDate:error:"),
				Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, out, failure *objc.ID) objc.ID {
					writeOutput(out, failure)
					if !success {
						return 0
					}
					*out = rt.TimeToNSDate(expires)
					return objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("URLWithString:"), purego.NSString("https://example.org/file"))
				}},
		}
		class, err := objc.RegisterClass("GoBindingsFileManagerOutputs", objc.GetClass("NSObject"), nil, nil, methods)
		if err != nil {
			t.Fatal(err)
		}
		id := objc.ID(class).Send(objc.RegisterName("new"))
		fm := foundation.FileManagerFromID(id)
		id.Send(objc.RegisterName("release"))
		defer fm.Release()
		for _, ok := range []bool{false, true} {
			for _, provided := range []bool{false, true} {
				success, withError = ok, provided
				got, err := fm.Trash("/tmp/original")
				if ok && (err != nil || got != dst) {
					t.Fatalf("success with NSError=%v returned %q, %v", provided, got, err)
				}
				if !ok && (err == nil || got != "" || errors.Is(err, errkit.New(domain, 42)) != provided) {
					t.Fatalf("failure with NSError=%v returned %q, %v", provided, got, err)
				}
			}
		}
		success, withError = true, false
		if got, err := fm.ReplaceItem("/tmp/original", "/tmp/replacement", "backup", 1); err != nil || got != dst {
			t.Fatalf("ReplaceItem = %q, %v", got, err)
		}
		if link, until, err := fm.PublishingURL("/tmp/original"); err != nil || link != "https://example.org/file" || !until.Equal(expires) {
			t.Fatalf("PublishingURL = %q, %v, %v", link, until, err)
		}
		success = false
		if link, until, err := fm.PublishingURL("/tmp/original"); err == nil || link != "" || !until.IsZero() {
			t.Fatalf("failed publishing returned %q, %v, %v", link, until, err)
		}
		// Existing callers may still supply the old final argument. It must
		// never be passed as the writable output slot.
		success = true
		if err := fm.TrashItemAtURLResultingItemURL("/tmp/original", "ignored"); err != nil {
			t.Fatal(err)
		}
		if err := fm.ReplaceItemAtURLWithItemAtURLBackupItemNameOptionsResultingItemURL(
			"/tmp/original", "/tmp/replacement", "backup", 1, "ignored",
		); err != nil {
			t.Fatal(err)
		}
		if link, err := fm.URLForPublishingUbiquitousItemAtURLExpirationDate("/tmp/original", nil); err != nil || link != "https://example.org/file" {
			t.Fatalf("legacy publishing = %q, %v", link, err)
		}
		if calls != 10 {
			t.Fatalf("got %d native writes, want 10", calls)
		}
	})
}

func TestFileManagerMissingTrashSource(t *testing.T) {
	runIsolated(t, "FileManager missing source", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing")
		if result, err := foundation.DefaultManager().Trash(path); err == nil || result != "" {
			t.Fatalf("missing source returned %q, %v", result, err)
		}
	})
}
