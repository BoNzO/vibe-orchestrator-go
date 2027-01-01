// vibe-pilot is the offline operator CLI for the private mono-host pilot.
// It never starts a VM, reads provider credentials or authorizes provider calls.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/pilot"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: vibe-pilot <keygen|bundle|verify|install|setup|finalize|preflight|backup|verify-backup|restore|resume-admissions|rollback|active-version>")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = cmdKeygen(os.Args[2:])
	case "bundle":
		err = cmdBundle(os.Args[2:])
	case "verify":
		err = cmdVerify(os.Args[2:])
	case "install":
		err = cmdInstall(os.Args[2:])
	case "setup":
		err = cmdSetup(os.Args[2:])
	case "finalize":
		err = cmdFinalize(os.Args[2:])
	case "preflight":
		err = cmdPreflight(os.Args[2:])
	case "backup":
		err = cmdBackup(os.Args[2:])
	case "verify-backup":
		err = cmdVerifyBackup(os.Args[2:])
	case "restore":
		err = cmdRestore(os.Args[2:])
	case "resume-admissions":
		err = cmdResume(os.Args[2:])
	case "rollback":
		err = cmdRollback(os.Args[2:])
	case "active-version":
		err = cmdActiveVersion(os.Args[2:])
	case "schema-version":
		fmt.Println(storage.SchemaVersion())
	case "provision-images":
		err = cmdProvisionImages(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "vibe-pilot:", err)
		os.Exit(1)
	}
}

func printJSON(v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}

func cmdKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	out := fs.String("out", "", "directory for pilot-key and pilot-key.pub")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("--out is required")
	}
	if err := os.MkdirAll(*out, 0o700); err != nil {
		return err
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	privPath := filepath.Join(*out, "pilot-key")
	f, err := os.OpenFile(privPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := fmt.Fprintln(f, hex.EncodeToString(key))
	if closeErr := f.Close(); writeErr != nil || closeErr != nil {
		return errors.Join(writeErr, closeErr)
	}
	pub := hex.EncodeToString(key.Public().(ed25519.PublicKey))
	if err := os.WriteFile(privPath+".pub", []byte(pub+"\n"), 0o644); err != nil {
		return err
	}
	return printJSON(map[string]string{"private_key": privPath, "public_key_file": privPath + ".pub"})
}

func loadKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(key) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid ed25519 key file")
	}
	return key, nil
}

func cmdBundle(args []string) error {
	fs := flag.NewFlagSet("bundle", flag.ContinueOnError)
	dir := fs.String("dir", "", "prepared bundle directory")
	version := fs.String("version", "", "release version")
	commit := fs.String("commit", "", "git commit")
	keyPath := fs.String("key", "", "ed25519 private key file")
	schemaVersion := fs.Int("schema-version", 0, "database schema version supported by the bundle")
	toolSpecs := multiFlag{}
	imageSpecs := multiFlag{}
	imageIDs := multiFlag{}
	fs.Var(&toolSpecs, "tool", "tool=version (repeatable)")
	fs.Var(&imageSpecs, "image", "role=registry/image[:tag]@sha256:digest (repeatable)")
	fs.Var(&imageIDs, "image-id", "role=sha256:runtime-image-id (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" || *version == "" || *commit == "" || *keyPath == "" || *schemaVersion <= 0 {
		return fmt.Errorf("--dir, --version, --commit, --schema-version and --key are required")
	}
	key, err := loadKey(*keyPath)
	if err != nil {
		return err
	}
	m := pilot.Manifest{
		Version: *version, Commit: *commit, SchemaVersion: *schemaVersion,
		Platforms:    map[string]string{"host": "darwin/arm64", "guest": "linux/arm64"},
		ToolVersions: splitPairs(toolSpecs), Images: splitPairs(imageSpecs), ImageIDs: splitPairs(imageIDs),
	}
	built, err := pilot.BuildBundle(*dir, m, key)
	if err != nil {
		return err
	}
	return printJSON(built)
}

func splitPairs(values []string) map[string]string {
	out := map[string]string{}
	for _, v := range values {
		if k, val, ok := strings.Cut(v, "="); ok && k != "" {
			out[k] = val
		}
	}
	return out
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	bundle := fs.String("bundle", "", "bundle directory")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	if *bundle == "" {
		return fmt.Errorf("--bundle is required")
	}
	m, err := pilot.VerifyBundle(*bundle, trusted)
	if err != nil {
		return err
	}
	return printJSON(m)
}

func cmdInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	bundle := fs.String("bundle", "", "bundle directory")
	prefix := fs.String("prefix", "", "installation prefix (binaries only; state stays separate)")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	if *bundle == "" || *prefix == "" {
		return fmt.Errorf("--bundle and --prefix are required")
	}
	dest, m, err := pilot.Install(*bundle, *prefix, trusted)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"installed": dest, "manifest": m})
}

type setupRequest struct {
	DestRoot     string        `json:"dest_root"`
	RunID        string        `json:"run_id"`
	Config       phaseb.Config `json:"config"`
	SourceRepo   string        `json:"source_repo"`
	Baseline     string        `json:"baseline"`
	PRDFile      string        `json:"prd_file"`
	CriteriaFile string        `json:"criteria_file"`
	PolicyFile   string        `json:"policy_file"`
	ProtectedDir string        `json:"protected_dir"`
	BundleDir    string        `json:"bundle_dir"`
	Podman       string        `json:"podman"`
}

func cmdSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	reqPath := fs.String("request", "", "JSON setup request")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(*reqPath)
	if err != nil {
		return err
	}
	var req setupRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return err
	}
	podman := req.Podman
	if podman == "" {
		podman = "podman"
	}
	cfg := req.Config
	if cfg.Podman == "" {
		cfg.Podman = podman
	}
	res, err := pilot.PrepareRun(context.Background(), pilot.SetupOptions{
		DestRoot: req.DestRoot, RunID: req.RunID, Config: cfg,
		SourceRepo: req.SourceRepo, Baseline: req.Baseline, PRDFile: req.PRDFile,
		CriteriaFile: req.CriteriaFile, PolicyFile: req.PolicyFile,
		ProtectedDir: req.ProtectedDir, BundleDir: req.BundleDir,
		TrustedKey: trusted,
	})
	if err != nil {
		return err
	}
	return printJSON(res)
}

type preflightRequest struct {
	ConfigPath   string `json:"config_path"`
	Bundle       string `json:"bundle_dir"`
	MinFreeBytes uint64 `json:"min_free_bytes"`
}

func cmdFinalize(args []string) error {
	fs := flag.NewFlagSet("finalize", flag.ContinueOnError)
	state := fs.String("state-root", "", "prepared host state directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	res, err := pilot.FinalizeRun(context.Background(), *state, pilot.PodmanEnvironmentProbe{})
	if err != nil {
		return err
	}
	return printJSON(res)
}

func cmdPreflight(args []string) error {
	fs := flag.NewFlagSet("preflight", flag.ContinueOnError)
	reqPath := fs.String("request", "", "JSON preflight request")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(*reqPath)
	if err != nil {
		return err
	}
	var req preflightRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return err
	}
	cfg, err := phaseb.Load(req.ConfigPath)
	if err != nil {
		return err
	}
	manifest, err := pilot.VerifyBundle(req.Bundle, trusted)
	if err != nil {
		return err
	}
	if cfg.DeveloperImage != manifest.ImageIDs["developer"] || cfg.VerifierImage != manifest.ImageIDs["verifier"] || req.MinFreeBytes == 0 {
		return fmt.Errorf("preflight requires a positive disk floor and the signed bundle's image IDs")
	}
	if cfg.RemoteController != "/fence/bin/vibe-phaseb" || cfg.RelayBinary != filepath.Join(cfg.Root, "bin", "vibe-m2-relay") {
		return errors.New("pilot: lifecycle controller or relay is outside the expected bundle layout")
	}
	var binaries []pilot.BinaryCheck
	for _, entry := range manifest.Files {
		switch entry.Kind {
		case "host-binary":
			binaries = append(binaries, pilot.BinaryCheck{Name: entry.Path, Path: filepath.Join(req.Bundle, entry.Path), SHA256: entry.SHA256})
		case "guest-controller", "guest-relay":
			if entry.Kind == "guest-relay" && cfg.RelayHash != entry.SHA256 {
				return errors.New("pilot: lifecycle relay hash does not match the signed bundle")
			}
			binaries = append(binaries, pilot.BinaryCheck{Name: entry.Kind, Path: filepath.Join(cfg.Root, entry.Path), SHA256: entry.SHA256})
		}
	}

	markerRaw, err := os.ReadFile(filepath.Join(cfg.Root, ".vibe-setup.json"))
	if err != nil {
		return fmt.Errorf("read setup marker: %w", err)
	}
	var marker struct {
		Marker string `json:"marker"`
	}
	if err := json.Unmarshal(markerRaw, &marker); err != nil {
		return err
	}
	res, err := pilot.RunPreflight(context.Background(), pilot.PreflightRequest{
		Config: cfg, Binaries: binaries, Images: map[string]string{cfg.DeveloperImage: cfg.DeveloperImage, cfg.VerifierImage: cfg.VerifierImage}, MinFreeByte: req.MinFreeBytes,
		InspectImage: pilot.ExecImageInspector(cfg),
		ProbeMount: func(ctx context.Context, cfg phaseb.Config) error {
			id, err := (pilot.PodmanEnvironmentProbe{Podman: cfg.Podman}).Probe(ctx, cfg, marker.Marker)
			if err == nil && (id.MachineID != cfg.MachineID || id.InstanceID != cfg.InstanceID) {
				return errors.New("VM identity changed since authority initialization")
			}
			return err
		},
		DiskFree: pilot.ExecDiskFree,
	})
	if err != nil {
		return err
	}
	return printJSON(res)
}

func cmdBackup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	state := fs.String("state-root", "", "host state directory")
	dest := fs.String("dest", "", "new backup directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	res, err := pilot.CreateBackup(context.Background(), *state, *dest)
	if err != nil {
		return err
	}
	return printJSON(res)
}

func cmdVerifyBackup(args []string) error {
	fs := flag.NewFlagSet("verify-backup", flag.ContinueOnError)
	dir := fs.String("dir", "", "backup directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := pilot.VerifyBackup(*dir)
	if err != nil {
		return err
	}
	return printJSON(m)
}

func cmdRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	backup := fs.String("backup", "", "backup directory")
	dest := fs.String("dest", "", "new separate restore directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m, err := pilot.RestoreBackup(*backup, *dest)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"restored": *dest, "manifest": m, "admissions": "suspended"})
}

func cmdResume(args []string) error {
	fs := flag.NewFlagSet("resume-admissions", flag.ContinueOnError)
	state := fs.String("state-root", "", "host state directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := pilot.ResumeAdmissions(*state); err != nil {
		return err
	}
	return printJSON(map[string]string{"status": "resumed", "state_root": *state})
}

func cmdRollback(args []string) error {
	fs := flag.NewFlagSet("rollback", flag.ContinueOnError)
	prefix := fs.String("prefix", "", "installation prefix")
	version := fs.String("version", "", "target installed version directory name")
	state := fs.String("state-root", "", "host state directory")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	target, err := pilot.Rollback(*prefix, *version, *state, trusted)
	if err != nil {
		return err
	}
	return printJSON(map[string]string{"active": target})
}

func cmdActiveVersion(args []string) error {
	fs := flag.NewFlagSet("active-version", flag.ContinueOnError)
	prefix := fs.String("prefix", "", "installation prefix")
	if err := fs.Parse(args); err != nil {
		return err
	}
	v, err := pilot.ActiveVersion(*prefix)
	if err != nil {
		return err
	}
	fmt.Println(v)
	return nil
}

func cmdProvisionImages(args []string) error {
	fs := flag.NewFlagSet("provision-images", flag.ContinueOnError)
	reqPath := fs.String("request", "", "preflight request for the prepared VM and bundle")
	trustPath := fs.String("trusted-key", "", "pinned Ed25519 public key file (outside the bundle)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	trusted, err := pilot.ReadPublicKey(*trustPath)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(*reqPath)
	if err != nil {
		return err
	}
	var req preflightRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return err
	}
	manifest, err := pilot.VerifyBundle(req.Bundle, trusted)
	if err != nil {
		return err
	}
	cfg, err := phaseb.Load(req.ConfigPath)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if err := pilot.ProvisionImages(ctx, manifest.Images, func(ctx context.Context, ref string) error {
		_, err := pilot.PodmanImageCommand(ctx, cfg, "pull", ref)
		return err
	}); err != nil {
		return err
	}
	inspect := pilot.ExecImageInspector(cfg)
	for role, ref := range manifest.Images {
		digestRef, err := pilot.DigestImageReference(ref)
		if err != nil {
			return err
		}
		id, err := inspect(ctx, digestRef)
		if err != nil || id != manifest.ImageIDs[role] {
			return fmt.Errorf("pilot: %s pull did not produce the image ID in the signed manifest", role)
		}
	}
	return nil
}
