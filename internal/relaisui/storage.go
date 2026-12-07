package relaisui

import (
	"TcNo-Acc-Switcher/internal/platform"
	"errors"
	"io/fs"
	"os"
	"strings"
)

type StorageInfo struct {
	Total   int64 `json:"total"`
	Cache   int64 `json:"cache"`
	Freed   int64 `json:"freed"`
	Partial bool  `json:"partial"`
}

func storageAt(path string, clear bool) (StorageInfo, error) {
	var result StorageInfo
	root, err := os.OpenRoot(path)
	if err != nil {
		return result, err
	}
	defer root.Close()
	const profile = "Interface/EBWebView/Default/"
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				result.Partial = true
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			result.Partial = true
			return nil
		}
		size := info.Size()
		cache := strings.HasPrefix(path, profile+"Cache/Cache_Data/") || strings.HasPrefix(path, profile+"Code Cache/") || strings.HasPrefix(path, profile+"GPUCache/")
		if cache && clear {
			if err := root.Remove(path); err == nil {
				result.Freed += size
				return nil
			} else if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
		}
		result.Total += size
		if cache {
			result.Cache += size
		}
		return nil
	})
	return result, err
}
func (s *Service) Storage(clear bool) (StorageInfo, error) {
	var info StorageInfo
	root, err := platform.ResolveExeDir()
	if err != nil {
		return info, err
	}
	if !clear {
		return storageAt(root, false)
	}
	err = s.exclusive(func() error { var err error; info, err = storageAt(root, true); return err })
	return info, err
}
