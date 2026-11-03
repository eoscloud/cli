package client

import (
	"net/url"
	"testing"
)

func TestQueryKeys(t *testing.T) {
	q, _ := url.ParseQuery("b=secret&a=1&a=2")
	if got := queryKeys(q); got != "a,b" {
		t.Errorf("got %q", got)
	}
	if got := queryKeys(nil); got != "" {
		t.Errorf("got %q", got)
	}
}
