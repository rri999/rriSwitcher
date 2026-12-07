// Build the corresponding source archive embedded by rriSwitcher.
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func bundle() error {
	const target = "internal/relaisui/sources.zip"
	temp, err := os.CreateTemp(".", "relais-sources-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	archive := zip.NewWriter(temp)
	roots := []string{"Build.cmd", "Build.ps1", "Publier.cmd", "Publier.ps1", "Test-interface.ps1", "Feuille-de-route.md", "Lisez-moi.txt", "README.md", "docs", "LICENSE", "go.mod", "go.sum", "build", "cmd", "internal", "tests", ".github", ".gitignore"}
	for _, root := range roots {
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.ToSlash(path) == target {
				return nil
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("unexpected source entry: %s", path)
			}
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			dst, err := archive.Create(filepath.ToSlash(path))
			if err != nil {
				return err
			}
			_, err = io.Copy(dst, file)
			return err
		})
		if err != nil {
			return err
		}
	}
	if err = archive.Close(); err != nil {
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}
func main() {
	if err := bundle(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
