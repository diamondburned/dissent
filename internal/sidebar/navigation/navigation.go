// Package navigation contains helpers for moving through sidebar lists.
package navigation

import "slices"

// Direction is the direction to move in a list.
type Direction int

const (
	Previous Direction = -1
	Next     Direction = 1
)

// Adjacent returns the closest item to current in the given direction for which
// selectable returns true. It does not wrap around. If current is not in items,
// then the search starts from the first item when moving to the next one, or
// from the last item when moving to the previous one.
func Adjacent[T comparable](items []T, current T, dir Direction, selectable func(T) bool) (T, bool) {
	i := slices.Index(items, current)
	if i == -1 && dir == Previous {
		i = len(items)
	}

	for i += int(dir); i >= 0 && i < len(items); i += int(dir) {
		if selectable(items[i]) {
			return items[i], true
		}
	}

	var zero T
	return zero, false
}
