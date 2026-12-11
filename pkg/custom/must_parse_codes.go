//ff:func feature=custom type=parser control=sequence
//ff:what mustParseCodes — parseCodes, 오류면 panic(패키지에 묻힌 codes.yaml용)
package custom

// mustParseCodes is parseCodes for the embedded codes.yaml: an error is a
// bug of this package (its tests read it too), so it panics.
func mustParseCodes(data []byte) []CodeInfo {
	infos, err := parseCodes(data)
	if err != nil {
		panic(err)
	}
	return infos
}
