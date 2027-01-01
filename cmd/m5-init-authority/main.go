package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
)

func text(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: m5-init-authority CONFIG DB")
		os.Exit(2)
	}
	configPath, dbPath := os.Args[1], os.Args[2]
	raw, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		panic(err)
	}
	root := text(cfg, "root")
	vm := text(cfg, "vm_name")
	if vm == "" {
		vm = text(cfg, "machine")
	}
	podman := text(cfg, "podman")
	authority := text(cfg, "authority")
	if authority == "" {
		authority = filepath.Join(root, "authority.json")
	}
	continuity := text(cfg, "continuity")
	if continuity == "" {
		continuity = filepath.Join(root, "continuity.json")
	}
	if root == "" || dbPath == "" || vm == "" {
		panic("m5-init-authority: incomplete fixture configuration")
	}
	if _, err := os.Stat(continuity); os.IsNotExist(err) {
		if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
			panic(err)
		}
	}
	observer := runtimeauthority.NewRealPodmanObserver(podman)
	obs, err := observer.Observe(context.Background(), vm)
	if err != nil {
		panic(err)
	}
	store := runtimeauthority.NewStore(authority)
	store.ContinuityPath = continuity
	rec, token, err := store.Create(runtimeauthority.CreateRequest{
		DomainRoot: root, Journal: dbPath, VMName: vm,
		MachineID: obs.MachineID, InstanceID: obs.InstanceID,
	})
	if err != nil {
		panic(err)
	}
	cfg["machine_id"] = obs.MachineID
	cfg["instance_id"] = obs.InstanceID
	cfg["epoch"] = rec.Epoch
	cfg["domain_ref"] = rec.DomainRef
	cfg["journal_ref"] = rec.JournalRef
	cfg["guest_token"] = token
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(configPath, out, 0o600); err != nil {
		panic(err)
	}
}
