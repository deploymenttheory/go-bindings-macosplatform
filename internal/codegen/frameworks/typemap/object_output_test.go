package typemap

import (
	"github.com/deploymenttheory/go-bindings-macosplatform/internal/codegen/frameworks/meta"
	"testing"
)

func TestObjectOutputIndex(t *testing.T) {
	manager := Context{Framework: "Foundation", ClassName: "NSFileManager"}
	for _, tc := range []struct {
		selector, slot, result string
		index                  int
	}{
		{"trashItemAtURL:resultingItemURL:error:", "NSURL * _Nullable * _Nullable", "BOOL", 1},
		{"replaceItemAtURL:withItemAtURL:backupItemName:options:resultingItemURL:error:", "NSURL *__autoreleasing *", "BOOL", 4},
		{"URLForPublishingUbiquitousItemAtURL:expirationDate:error:", "NSDate **", "NSURL * _Nullable", 1},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			m := meta.Method{Selector: tc.selector, IsNSError: true, Params: make([]meta.Param, tc.index+1)}
			m.Return.ObjCType = tc.result
			slot := &m.Params[tc.index]
			slot.ObjCType = tc.slot
			if got := ObjectOutputIndex(manager, m); got != tc.index {
				t.Fatalf("slot = %d, want %d", got, tc.index)
			}
			other := manager
			other.ClassName = "NSOther"
			if ObjectOutputIndex(other, m) >= 0 {
				t.Fatal("matched a different class")
			}
			slot.Direction = "inout"
			if ObjectOutputIndex(manager, m) >= 0 {
				t.Fatal("matched an in/out pointer")
			}
			slot.Direction = "out"
			slot.ObjCType = "NSURL *"
			if ObjectOutputIndex(manager, m) >= 0 {
				t.Fatal("matched a single pointer")
			}
			slot.ObjCType = tc.slot
			m.IsNSError = false
			if ObjectOutputIndex(manager, m) >= 0 {
				t.Fatal("matched a different error convention")
			}
			m.IsNSError = true
			m.Selector = "unreviewed:buffer:error:"
			if ObjectOutputIndex(manager, m) >= 0 {
				t.Fatal("inferred output direction from pointer depth")
			}
		})
	}
}
