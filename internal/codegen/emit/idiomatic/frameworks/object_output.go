//go:build darwin

package idiofw

import (
	"strings"

	"github.com/deploymenttheory/go-bindings-macosplatform/internal/codegen/emit/idiomatic/frameworks/view"
	"github.com/deploymenttheory/go-bindings-macosplatform/internal/codegen/frameworks/typemap"
)

// objectOutput describes a reviewed output slot and the argument it used to
// occupy in the Go signature. The old method forwards without exposing that
// argument to Objective-C.
type objectOutput struct {
	name, doc, legacyParam string
	result, typ, wrap      string
	failure                string
}

func fileManagerOutput(selector string) *objectOutput {
	switch selector {
	case typemap.TrashItemSelector:
		return &objectOutput{
			name: "Trash", doc: "moves a file or directory to the Trash and returns its resulting path.",
			legacyParam: "outResultingURL string", result: "trashedPath",
			typ: "string", wrap: "rt.URLString(%s)", failure: "!_r",
		}
	case typemap.ReplaceItemSelector:
		return &objectOutput{
			name: "ReplaceItem", doc: "replaces the original item and returns its resulting path, which may differ from the original.",
			legacyParam: "resultingURL string", result: "resultingPath",
			typ: "string", wrap: "rt.URLString(%s)", failure: "!_r",
		}
	case typemap.PublishingURLSelector:
		return &objectOutput{
			name: "PublishingURL", doc: "returns the sharing URL for an iCloud file and its expiration time. A missing expiration time is the zero time.",
			legacyParam: "outDate *Date", result: "expires",
			typ: "time.Time", wrap: "rt.NSDateToTime(%s)", failure: "_r == 0",
		}
	}
	panic("missing public conversion for " + selector)
}

func (o *objectOutput) apply(m *view.Method, receiver string, method methodModel) {
	// The legacy method returned the native result and error only.
	method.plainParams = method.plainParams[:len(method.plainParams)-1]
	m.Legacy = &view.LegacyOutput{
		Name: m.GoName, LastParam: o.legacyParam, Receiver: receiver,
		Args: strings.Join(methodParamNames(method), ", "), RetSig: plainRetSig(method, receiver), HasResult: m.Dispatch.RetKind != view.RetVoid,
	}
	m.GoName = o.name
	m.DocComment = docLeadKind(o.name, o.doc, "", docMethod)
	m.Dispatch.Failure = o.failure
	m.Dispatch.FailureMessage = "foundation: FileManager." + o.name + " failed without an NSError"
}
