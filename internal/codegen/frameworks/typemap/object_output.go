package typemap

import (
	"strings"

	"github.com/deploymenttheory/go-bindings-macosplatform/internal/codegen/frameworks/meta"
)

// File manager selectors with a verified object output before NSError.
const (
	TrashItemSelector     = "trashItemAtURL:resultingItemURL:error:"
	ReplaceItemSelector   = "replaceItemAtURL:withItemAtURL:backupItemName:options:resultingItemURL:error:"
	PublishingURLSelector = "URLForPublishingUbiquitousItemAtURL:expirationDate:error:"
)

// ObjectOutputIndex identifies an audited, write-only object slot shared by
// the raw and public emitters. Pointer depth alone cannot distinguish an
// output from a buffer or an in/out argument. The trailing NSError has already
// been removed from Params by the scanner.
func ObjectOutputIndex(ctx Context, method meta.Method) int {
	if ctx.Framework != "Foundation" || ctx.ClassName != "NSFileManager" ||
		method.IsClassMethod || !method.IsNSError {
		return -1
	}
	var index int
	var slot, result string
	switch method.Selector {
	case TrashItemSelector:
		index, slot, result = 1, "NSURL**", "BOOL"
	case ReplaceItemSelector:
		index, slot, result = 4, "NSURL**", "BOOL"
	case PublishingURLSelector:
		index, slot, result = 1, "NSDate**", "NSURL*"
	default:
		return -1
	}
	if len(method.Params) != index+1 || compactType(method.Return.ObjCType) != result {
		return -1
	}
	p := method.Params[index]
	if (p.Direction != "" && p.Direction != "out") || compactType(p.ObjCType) != slot {
		return -1
	}
	return index
}

func compactType(t string) string {
	return strings.Join(strings.Fields(normalise(t)), "")
}
