package podmanruntime

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// AttestNetworkRecovery proves the target and all retained historical networks
// have their journaled IDs in an empty, rootless dedicated storage domain.
func (r *Runtime) AttestNetworkRecovery(ctx context.Context, name string, known map[string]string) (string, error) {
	return r.attestNetworkRecovery(ctx, name, known, true)
}

// AttestAbsentNetworkRecovery rejects a partial or present network. A corrupt
// config must first be preserved outside Podman's active networks directory.
func (r *Runtime) AttestAbsentNetworkRecovery(ctx context.Context, name string, known map[string]string, preserved string) error {
	if r.machine == "" || preserved != filepath.Join(r.storage.Root, "recovery-artifacts", name+".json") {
		return errors.New("podman recovery: invalid preserved config path")
	}
	backup, err := exec.CommandContext(ctx, r.binary, "machine", "ssh", r.machine, "--", "wc", "-c", preserved).CombinedOutput()
	if err != nil {
		return errors.New("podman recovery: preserved config unavailable")
	}
	fields := strings.Fields(string(backup))
	if len(fields) != 2 || fields[0] != "0" || fields[1] != preserved {
		return errors.New("podman recovery: preserved config not empty or untrusted")
	}
	_, err = r.attestNetworkRecovery(ctx, name, known, false)
	return err
}

func (r *Runtime) attestNetworkRecovery(ctx context.Context, name string, known map[string]string, present bool) (string, error) {
	if err := r.requireStorage(ctx); err != nil {
		return "", err
	}
	containers, err := r.command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--sync")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(containers)) != "" {
		return "", errors.New("podman recovery: containers present during network recovery")
	}
	names, err := r.command(ctx, "network", "ls", "--format", "{{.Name}}")
	if err != nil {
		return "", err
	}
	seen := false
	for _, current := range strings.Fields(string(names)) {
		if current == name && !seen {
			seen = true
			continue
		}
		if current == "podman" {
			continue
		}
		id, ok := known[current]
		if !ok || id == "" {
			return "", errors.New("podman recovery: unexpected network during recovery")
		}
		live, err := r.networkIdentity(ctx, current)
		if err != nil || live != id {
			return "", errors.New("podman recovery: historical network identity mismatch")
		}
	}
	if seen != present {
		return "", errors.New("podman recovery: recovered network presence mismatch")
	}
	if !present {
		return "", nil
	}
	return r.networkIdentity(ctx, name)
}

func networkMutationIdentity(ctx context.Context, operation, name string, inspect func(context.Context, string) (string, error)) (string, error) {
	if operation != "network-create" {
		return name, nil
	}
	if inspect == nil {
		return "", errors.New("podman recovery: network identity verifier unavailable")
	}
	id, err := inspect(ctx, name)
	if err != nil {
		return "", err
	}
	if !fullID.MatchString(id) {
		return "", errors.New("podman recovery: network identity not immutable")
	}
	return id, nil
}

func mutationIdentity(ctx context.Context, operation, name string, output []byte, inspect func(context.Context, string) (string, error)) (string, error) {
	if operation == "relay-create" {
		id := strings.TrimSpace(string(output))
		if !fullID.MatchString(id) {
			return "", errors.New("podman recovery: relay identity not immutable")
		}
		return id, nil
	}
	return networkMutationIdentity(ctx, operation, name, inspect)
}

func (r *Runtime) networkIdentity(ctx context.Context, name string) (string, error) {
	raw, err := r.command(ctx, "network", "inspect", name)
	if err != nil {
		return "", err
	}
	var rows []struct {
		Name, ID, Driver string
		Internal         bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 1 || rows[0].Name != name || rows[0].Driver != "bridge" || !rows[0].Internal || !fullID.MatchString(rows[0].ID) {
		return "", errors.New("podman recovery: private network not attested")
	}
	return rows[0].ID, nil
}
