//ff:func feature=cli type=command control=sequence
//ff:what defaultLoaders — the loader registry the CLI uses for `reads … from` definitions
package tangocli

// defaultLoaders returns the CLI's DefinitionLoaderRegistry. The CLI has no way
// to take a consumer registry, so it ships the one loader type the TANGEUL
// docs use, `JSON list`; any other type still fails with "loader … is not
// registered".
func defaultLoaders() cliLoaderRegistry {
	return cliLoaderRegistry{"JSON list": jsonListLoader{}}
}
