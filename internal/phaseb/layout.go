package phaseb

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// validateLayoutPaths rejects an incompatible product layout before any
// admission: overlapping run/artifact paths, non-private directories and a
// pre-existing execution-repo that is not the associated clean repository.
func validateLayoutPaths(c Config) error {
	if c.Root == "" {
		return nil
	}
	runDir := c.RunDir
	if runDir == "" {
		runDir = c.runDir()
	}
	if filepath.Clean(runDir) == filepath.Clean(c.Root) {
		return fmt.Errorf("phaseb: run_dir must be dedicated, not the fixture root")
	}
	paths := []struct{ name, path string }{
		{"source", c.Source}, {"control", c.Control}, {"stages", c.Stages},
		{"records", c.Records}, {"proofs", c.Proofs}, {"protected", c.Protected},
		{"run_dir", runDir},
	}
	canonical := make(map[string]string, len(paths))
	for _, a := range paths {
		if a.path == "" || !filepath.IsAbs(a.path) || filepath.Clean(a.path) != a.path {
			return fmt.Errorf("phaseb: invalid %s path", a.name)
		}
		resolved := a.path
		if info, err := os.Stat(a.path); err == nil {
			if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
				return fmt.Errorf("phaseb: %s must be a private directory", a.name)
			}
			real, err := filepath.EvalSymlinks(a.path)
			if err != nil || real != a.path {
				return fmt.Errorf("phaseb: %s must be canonical without symlink aliases", a.name)
			}
			resolved = real
		} else if !os.IsNotExist(err) {
			return err
		}
		canonical[a.name] = resolved
	}
	for i, a := range paths {
		for _, b := range paths[i+1:] {
			if overlapPath(canonical[a.name], canonical[b.name]) {
				return fmt.Errorf("phaseb: %s overlaps %s", a.name, b.name)
			}
		}
	}
	repo := filepath.Join(runDir, "execution-repo")
	if _, err := os.Lstat(repo); err == nil {
		if err := validateExecutionRepo(repo); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func overlapPath(a, b string) bool {
	return withinPath(a, b) || withinPath(b, a)
}

func withinPath(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func validateExecutionRepo(repo string) error {
	info, err := os.Lstat(repo)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("phaseb: execution-repo must be a real directory")
	}
	resolved, err := filepath.EvalSymlinks(repo)
	if err != nil || resolved != repo {
		return fmt.Errorf("phaseb: execution-repo is not canonical")
	}
	top, err := exec.Command("git", "-C", repo, "--no-optional-locks", "-c", "core.hooksPath=/dev/null", "rev-parse", "--show-toplevel").Output()
	if err != nil || strings.TrimSpace(string(top)) != repo {
		return fmt.Errorf("phaseb: execution-repo is not the associated repository")
	}
	status, err := exec.Command("git", "-C", repo, "--no-optional-locks", "-c", "core.hooksPath=/dev/null", "status", "--porcelain=v1", "--untracked-files=all").Output()
	if err != nil || len(strings.TrimSpace(string(status))) != 0 {
		return fmt.Errorf("phaseb: execution-repo is not clean")
	}
	return nil
}

// validateStageOwnership refuses stage directories that do not belong to the
// run's own intents. Shared Stages with foreign entries are an ownership
// conflict, never silently ignored.

// validateProductLayout adds the product-only privacy requirement for the
// fixture root; hermetic fixtures may use broader temporary directories.
func validateProductLayout(c Config) error {
	if err := validateLayoutPaths(c); err != nil {
		return err
	}
	info, err := os.Stat(c.Root)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("phaseb: product fixture root must be a private directory")
	}
	return nil
}

// validateProductEnvironment is the read-only filesystem portion of the pilot preflight. It never creates directories, authority files or a
// run: it refuses a missing or dirty stages tree, a missing output root, and a
// personal-v1 layout whose private directories or authority are absent.
func validateProductEnvironment(c Config) error {
	if err := validateProductLayout(c); err != nil {
		return err
	}
	required := []struct{ name, path string }{
		{"control", c.Control}, {"records", c.Records}, {"proofs", c.Proofs},
		{"protected", c.Protected},
	}
	if c.personal() {
		required = append(required, struct{ name, path string }{"source", c.Source})
	}
	for _, d := range required {
		info, err := os.Stat(d.path)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return fmt.Errorf("phaseb: %s directory missing or not private: %s", d.name, d.path)
		}
	}
	for _, d := range []struct{ name, path string }{{"stages", c.Stages}, {"stages/.outputs", filepath.Join(c.Stages, ".outputs")}} {
		info, err := os.Lstat(d.path)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return fmt.Errorf("phaseb: %s output root missing or not private: %s", d.name, d.path)
		}
		entries, err := os.ReadDir(d.path)
		if err != nil {
			return err
		}
		if d.name == "stages" {
			if len(entries) > 1 || (len(entries) == 1 && entries[0].Name() != ".outputs") {
				return fmt.Errorf("phaseb: stages output root must contain only .outputs: %s", d.path)
			}
		} else if len(entries) != 0 {
			return fmt.Errorf("phaseb: %s output root is not empty: %s", d.name, d.path)
		}
	}
	if c.personal() {
		for _, a := range []struct{ name, path string }{{"authority", c.Authority}, {"continuity", c.Continuity}} {
			info, err := os.Lstat(a.path)
			if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
				return fmt.Errorf("phaseb: personal-v1 %s file missing or not private: %s", a.name, a.path)
			}
		}
	}
	return nil
}

// ValidateLocalEnvironment exposes the read-only local environment check to
// the pilot preflight without duplicating its directory rules.
func ValidateLocalEnvironment(c Config) error {
	return validateProductEnvironment(c)
}
