package main

import "strings"

type process struct {
	pid, parent uint32
	name        string
}

// findRoot returns the top process of the application to exclude. Windows
// excludes a single process tree per capture, so when several candidates are
// running the one with most processes wins: that is the live application rather
// than a leftover or an updater.
func findRoot(procs []process, names []string) (process, bool) {
	matches := map[uint32]process{}
	for _, p := range procs {
		for _, name := range names {
			if strings.EqualFold(p.name, name) {
				matches[p.pid] = p
			}
		}
	}

	size := map[uint32]int{}
	for _, p := range matches {
		root := p
		// Bounded: recycled PIDs could otherwise form a loop.
		for range len(matches) {
			parent, ok := matches[root.parent]
			if !ok || parent.pid == root.pid || !strings.EqualFold(parent.name, root.name) {
				break
			}
			root = parent
		}
		size[root.pid]++
	}

	var best process
	found := false
	for pid, n := range size {
		if !found || n > size[best.pid] || (n == size[best.pid] && pid < best.pid) {
			best, found = matches[pid], true
		}
	}
	return best, found
}
