package project

import (
	"io"
	"os"
	"path/filepath"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

// Sync artifact filenames kept under each project's XDG data directory.
var syncArtifacts = []string{"remote.json", "working.json", "upstream.json"}

// OpenSyncWorkspace returns the per-project sync directory under XDG data.
// Legacy remote/working/upstream files under repo .agent-board/ are migrated
// into that directory when the project dir does not already have a remote.
func OpenSyncWorkspace(p *Project) (*syncboard.Dir, error) {
	if err := migrateRepoSyncToDataDir(p); err != nil {
		return nil, err
	}
	return syncboard.Open(p.dir)
}

func migrateRepoSyncToDataDir(p *Project) error {
	if err := os.MkdirAll(p.dir, 0o700); err != nil {
		return err
	}
	repoDir := filepath.Join(p.Root, syncboard.WorkspaceDir)
	destHasRemote := fileExists(filepath.Join(p.dir, "remote.json"))
	repoHasRemote := fileExists(filepath.Join(repoDir, "remote.json"))

	if destHasRemote {
		for _, name := range syncArtifacts {
			if name == "remote.json" {
				continue
			}
			if err := copyFileIfMissing(filepath.Join(repoDir, name), filepath.Join(p.dir, name)); err != nil {
				return err
			}
		}
		return nil
	}
	if !repoHasRemote {
		return nil
	}
	for _, name := range syncArtifacts {
		src := filepath.Join(repoDir, name)
		dst := filepath.Join(p.dir, name)
		if err := copyFileIfExists(src, dst); err != nil {
			return err
		}
		if fileExists(src) {
			if err := os.Remove(src); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyFileIfExists(src, dst string) error {
	if !fileExists(src) {
		return nil
	}
	return copyFile(src, dst)
}

func copyFileIfMissing(src, dst string) error {
	if fileExists(dst) || !fileExists(src) {
		return nil
	}
	return copyFile(src, dst)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
