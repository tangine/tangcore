//ff:func feature=cli type=command control=sequence
//ff:what stubEncodeCodec.Locale — the wrapped codec's locale
package tangocli

// Locale reports the wrapped codec's locale.
func (s *stubEncodeCodec) Locale() string { return s.inner.Locale() }
