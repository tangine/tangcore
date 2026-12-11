//ff:func feature=cli type=command control=iteration dimension=1
//ff:what allLocalePairs — every row of TestLocalePairs, TGP then TGV then TGL
package tangocli

// allLocalePairs returns every localePair row: the parse codes, the validate
// codes and the lint codes, each in code order.
func allLocalePairs() []localePair {
	var rows []localePair
	for _, part := range [][]localePair{localePairsTGPa(), localePairsTGPb(), localePairsTGPc(), localePairsTGPd(), localePairsTGVa(), localePairsTGVb(), localePairsTGL()} {
		rows = append(rows, part...)
	}
	return rows
}
