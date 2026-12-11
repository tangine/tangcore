//ff:func feature=tango type=validator control=sequence
//ff:what intervalProblem — why an every interval is invalid (intervalGraph), or "" when it is valid
package validate

// intervalProblem returns why s is not a valid `every` interval, or "": the
// judgment is intervalGraph's (a positive duration gen accepts —
// time.ParseDuration extended with hour(s)/minute(s)/second(s): `30s`,
// `1hour`, `1h30m` — or a time of day `7:00`); the message names whether s is
// not a duration at all or not positive.
func intervalProblem(s string) string {
	if !violates(intervalGraph(), s) {
		return ""
	}
	if _, ok := normalizeInterval(s); !ok {
		return "is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)"
	}
	return "must be positive"
}
