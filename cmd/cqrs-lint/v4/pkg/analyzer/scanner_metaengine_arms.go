package analyzer

import "go/types"

// metaengineFoldArm is one fold arm's event-type argument, classified at scan
// time. The type-checked object of a constant reference is captured there
// too, while the file's type info is at hand, for ResolveMetaengineFoldArms.
type metaengineFoldArm struct {
	literal   string       // string literal value
	sample    string       // struct sample: the composite literal's type name
	constName string       // constant reference: the bare identifier or Sel name
	obj       types.Object // the reference's type-checked object; nil without type info
}
