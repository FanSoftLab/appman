package daemon

import "testing"

func TestQuoteUnitPath(t *testing.T) {
	if got := quoteUnitPath(`/home/u/my apps/50%/a$b`); got != `"/home/u/my apps/50%%/a$$b"` {
		t.Errorf("got %s", got)
	}
}
