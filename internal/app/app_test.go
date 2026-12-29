package app

import "testing"

func TestOpens(t *testing.T) {
	d := start(t, nil)
	d.want("title")
	d.see("Begin the voyage", "Star map")
}
