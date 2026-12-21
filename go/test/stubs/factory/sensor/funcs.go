// Package sensor stands in for the host package factory/sensor that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package sensor

var Funcs = map[string]any{
	"isPressureInRange":    nil,
	"isTemperatureInRange": nil,
	"isVibrationAbnormal":  nil,
}
