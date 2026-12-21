// Package sensor stands in for the host package robot/sensor that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package sensor

var Funcs = map[string]any{
	"cupIsPlaced":    nil,
	"isComplete":     nil,
	"isOrdered":      nil,
	"noCupAvailable": nil,
	"temperatureLow": nil,
	"waterIsPoured":  nil,
}
