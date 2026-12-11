//ff:func feature=tango type=parser control=sequence
//ff:what TestEncodeFenced — fenced `## tango:` examples stay prose: Encode tiles and replays the source byte-for-byte
package en

import "testing"

// TestEncodeFenced encodes documents whose fenced code blocks contain `## tango:`
// headers and list items. The scanner must skip them exactly like the parser, so
// there is one SectionBlock per real section, tiling holds, and mode-1 render is
// byte-identical.
func TestEncodeFenced(t *testing.T) {
	const real = "## tango:Subject\n- this document is `t` of `p`\n\n## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	t.Run("ExampleAfterSections", func(t *testing.T) {
		checkEncodeFenced(t, real+"\n## Example\n\n```markdown\n## tango:Subject\n- this document is `x` of `p`\n## tango:Rules\n- `r` when\n```\n", 2)
	})
	t.Run("ExampleBeforeSections", func(t *testing.T) {
		checkEncodeFenced(t, "# Title\n\n~~~\n## tango:Cases\n- in case of `z`\n~~~\n\n"+real, 2)
	})
}
