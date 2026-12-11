//ff:func feature=cli type=command control=iteration dimension=1
//ff:what withFx — a directory tree of documents with the Funcs check module (fxFiles) laid beside them
package tangocli

// withFx returns docs, a directory tree of documents, with the files of
// fxFiles added: the module whose packages the documents call.
func withFx(docs map[string]string) map[string]string {
	out := make(map[string]string, len(docs)+len(fxFiles))
	for k, v := range fxFiles {
		out[k] = v
	}
	for k, v := range docs {
		out[k] = v
	}
	return out
}
