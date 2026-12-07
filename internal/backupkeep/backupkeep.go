// Package backupkeep decides when an automatic backup is due and which old
// backups to delete.
package backupkeep

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Due reports whether a new backup is needed: none exists, or the newest is at
// least interval old. A timestamp in the future counts as due, so a wrong clock
// cannot disable backups forever.
func Due(newest, now time.Time, interval time.Duration) bool {
	if newest.IsZero() || newest.After(now) {
		return true
	}
	return now.Sub(newest) >= interval
}

type entry struct {
	path string
	when time.Time
}

func list(dir, prefix, ext string) []entry {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var found []entry
	for _, item := range items {
		name := item.Name()
		if item.IsDir() || !strings.HasPrefix(name, prefix) || !strings.EqualFold(filepath.Ext(name), ext) {
			continue
		}
		if info, err := item.Info(); err == nil && info.Mode().IsRegular() {
			found = append(found, entry{filepath.Join(dir, name), info.ModTime()})
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].when.After(found[j].when) })
	return found
}

// Newest returns the modification time of the newest matching file, or zero.
func Newest(dir, prefix, ext string) time.Time {
	if found := list(dir, prefix, ext); len(found) > 0 {
		return found[0].when
	}
	return time.Time{}
}

// Prune keeps the keep newest matching files and removes the others. It returns
// the number removed.
func Prune(dir, prefix, ext string, keep int) int {
	if keep < 1 {
		keep = 1
	}
	found := list(dir, prefix, ext)
	removed := 0
	for i := keep; i < len(found); i++ {
		if os.Remove(found[i].path) == nil {
			removed++
		}
	}
	return removed
}
