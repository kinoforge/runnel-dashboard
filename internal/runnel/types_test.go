package runnel

import "testing"

func TestMemoryBarPrefersContainerUsage(t *testing.T) {
	cases := []struct {
		m           Memory
		shown, capB int64
	}{
		{Memory{Total: 349, Limit: 358, Container: 512, Used: 177}, 177, 512},
		{Memory{Total: 50, Limit: 100}, 50, 100},
		{Memory{Total: 50, Container: 200}, 50, 200},
		{Memory{Total: 50, Used: 30}, 50, 0},
	}
	for _, c := range cases {
		if got, limit := c.m.Shown(), c.m.Cap(); got != c.shown || limit != c.capB {
			t.Errorf("%+v: shown %d of %d, want %d of %d", c.m, got, limit, c.shown, c.capB)
		}
	}
}
