//ff:type feature=tangdown type=model
//ff:what Internal — a tangdown:Internal entry (event/tick driven work)
package ast

// Internal is a single tangdown:Internal entry: an event- or tick-driven
// trigger whose body (Execs, do statements in order) runs without an
// external request.
type Internal struct {
	Kind     InternalKind `json:"kind"`
	Event    string       `json:"event,omitempty"`    // `on` clause source (e.g. "sensor.buttonPress", "start")
	Interval string       `json:"interval,omitempty"` // "30s", "1hour", "7:00"
	Until    string       `json:"until,omitempty"`    // termination condition case name
	Runs     []string     `json:"runs,omitempty"`     // legacy: no longer accepted by the parsers
	Checks   []string     `json:"checks,omitempty"`   // legacy: no longer accepted by the parsers
	Execs    []Exec       `json:"execs,omitempty"`    // do statements, in source order
	Line     int          `json:"line"`
	Col      int          `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine  int          `json:"endLine,omitempty"` // line where the statement ends
	EndCol   int          `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
}
