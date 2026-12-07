package main

import (
	"TcNo-Acc-Switcher/internal/profileimage"
	"TcNo-Acc-Switcher/internal/security"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Expose only images from the engine's Epic avatar cache.
func serveAvatar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if security.AppLocked() {
		http.Error(w, "Locked", http.StatusForbidden)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/avatars/")
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		http.NotFound(w, r)
		return
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpeg", ".jpg", ".gif", ".webp":
	default:
		http.NotFound(w, r)
		return
	}
	key := r.URL.Query().Get("platform")
	if key == "" {
		key = "Epic Games"
	}
	if key != "Epic Games" && key != "Epic Games (Legacy)" && key != "Steam" && key != "Riot Games" {
		http.NotFound(w, r)
		return
	}
	dir, err := profileimage.ProfileDir(key)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	file, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, info.ModTime(), file)
}
