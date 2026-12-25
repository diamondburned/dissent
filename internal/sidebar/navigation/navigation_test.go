package navigation

import "testing"

func TestAdjacent(t *testing.T) {
	// Negative items are not selectable.
	selectable := func(i int) bool { return i > 0 }

	tests := []struct {
		name    string
		items   []int
		current int
		dir     Direction
		want    int
		wantOK  bool
	}{
		{"next", []int{1, 2, 3}, 2, Next, 3, true},
		{"previous", []int{1, 2, 3}, 2, Previous, 1, true},
		{"next skips unselectable", []int{1, -1, -2, 2}, 1, Next, 2, true},
		{"previous skips unselectable", []int{1, -1, -2, 2}, 2, Previous, 1, true},
		{"next from unselectable", []int{1, -1, 2}, -1, Next, 2, true},
		{"previous from unselectable", []int{1, -1, 2}, -1, Previous, 1, true},
		{"next at end", []int{1, 2, -1}, 2, Next, 0, false},
		{"previous at start", []int{-1, 1, 2}, 1, Previous, 0, false},
		{"next without current", []int{-1, 1, 2}, 9, Next, 1, true},
		{"previous without current", []int{1, 2, -1}, 9, Previous, 2, true},
		{"next in empty list", nil, 9, Next, 0, false},
		{"previous in empty list", nil, 9, Previous, 0, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := Adjacent(test.items, test.current, test.dir, selectable)
			if got != test.want || ok != test.wantOK {
				t.Errorf("got (%d, %t), want (%d, %t)", got, ok, test.want, test.wantOK)
			}
		})
	}
}
