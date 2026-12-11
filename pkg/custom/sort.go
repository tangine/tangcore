//ff:func feature=custom type=util control=sequence
//ff:what Sort — 진단을 위치·코드 순으로 안정 정렬한다(결정적 출력)
package custom

import "slices"

// Sort orders diags in place by Compare, keeping the original order of
// equal ones.
func Sort(diags []Diagnostic) {
	slices.SortStableFunc(diags, Compare)
}
