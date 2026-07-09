package hello

import (
	"testing"
)

func TestSayHello(t *testing.T) {
	subtests := []struct {
		items  []string
		result string
	}{
		{
			result: "Hello, world!",
		},
		{
			items:  []string{"Alaa"},
			result: "Hello, Alaa!",
		},
		{
			items:  []string{"Alaa", "Yousfi"},
			result: "Hello, Alaa, Yousfi!",
		},
	}

	for _, st := range subtests {
		if s := Say(st.items); s != st.result {
			t.Errorf("wanted %s (%v), got %s", st.result, st.items, s)
		}
	}
}
