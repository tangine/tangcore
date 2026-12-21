//ff:func feature=tangdown type=parser control=sequence
//ff:what TestTokensTextKo — tokens rejoin with single blanks and a percent regains its %
package ko

import (
	"testing"
)

func TestTokensTextKo(t *testing.T) {
	toks, _ := tokenizeKo("`C`   확신 75%  이상이면")
	if got, want := tokensTextKo(toks), "`C` 확신 75% 이상이면"; got != want {
		t.Errorf("tokensTextKo = %q, want %q", got, want)
	}
	if got := tokensTextKo(nil); got != "" {
		t.Errorf("tokensTextKo(nil) = %q, want empty", got)
	}
}
