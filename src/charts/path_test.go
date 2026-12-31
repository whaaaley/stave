package charts

import "testing"

func TestPortableTakesPathsThatEverySystemTakes(t *testing.T) {
	for file, want := range map[string]bool{
		"time.svg": true, "assets/results-time.svg": true, ".github/time.svg": true, "a b/c.d.svg": true, "console.svg": true,
		"": false, ".svg": false, "/time.svg": false, "../time.svg": false, "a/../time.svg": false, "a//time.svg": false, `a\time.svg`: false,
		"con.svg": false, "aux/time.svg": false, "Com1.x.svg": false, "a./time.svg": false, "a /time.svg": false, "a?.svg": false, "time.png": false,
	} {
		if portable(file) != want {
			t.Errorf("%q: %v", file, !want)
		}
	}
}
