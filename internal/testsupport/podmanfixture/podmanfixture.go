// Package podmanfixture is a stateful, test-only Podman RPC boundary. It is
// imported only by tests; no production binary may import it.
package podmanfixture

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ImageID is the synthetic pinned image used by the fixture.
const ImageID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// Digest is the pinned image reference used by Phase B config validation.
const Digest = "sha256:" + ImageID

// Serve applies one RPC invocation and returns the process exit code.
func Serve(root string, args []string, out io.Writer) int {
	file := filepath.Join(root, "container.json")
	var objects []map[string]any
	if raw, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(raw, &objects) != nil {
			return 81
		}
	}
	writeState := func() int {
		raw, err := json.Marshal(objects)
		if err != nil || os.WriteFile(file, raw, 0600) != nil {
			return 82
		}
		return 0
	}
	calls, err := os.OpenFile(filepath.Join(root, "rpc-calls"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return 87
	}
	if _, err := fmt.Fprintln(calls, args[0]); err != nil {
		_ = calls.Close()
		return 88
	}
	if err := calls.Close(); err != nil {
		return 89
	}
	if os.Getenv("VIBE_DELAY_RPC") == args[0] {
		if os.WriteFile(filepath.Join(root, "inflight"), []byte(args[0]), 0600) != nil {
			return 90
		}
		deadline := time.Now().Add(20 * time.Second)
		for {
			if _, err := os.Stat(filepath.Join(root, "release-rpc")); err == nil {
				break
			}
			if time.Now().After(deadline) {
				return 91
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	switch args[0] {
	case "info":
		fmt.Fprintln(out, "true")
	case "ps":
		for _, object := range objects {
			fmt.Fprintln(out, object["Id"])
		}
	case "create":
		labels := map[string]string{}
		for _, arg := range args {
			if strings.HasPrefix(arg, "--label=") {
				p := strings.SplitN(strings.TrimPrefix(arg, "--label="), "=", 2)
				labels[p[0]] = p[1]
			}
		}
		idBytes := sha256.Sum256([]byte(labels["io.vibe.stage"]))
		id := hex.EncodeToString(idBytes[:])
		image := Digest
		if env := os.Getenv("VIBE_FIXTURE_IMAGE"); env != "" {
			image = env
		}
		objects = append(objects, map[string]any{
			"Id":    id,
			"Image": image,
			"Pod":   "",
			"State": map[string]any{"Status": "created", "Running": false, "Paused": false, "Restarting": false, "Pid": 0},
			"Config": map[string]any{
				"Labels":     labels,
				"Entrypoint": []string{"/usr/bin/opencode"},
				"Cmd":        []string{"--pure", "run"},
			},
			"Mounts": []any{map[string]any{"Type": "bind", "Source": labels["io.vibe.stage"], "Destination": "/workspace", "RW": true}},
			"HostConfig": map[string]any{
				"NetworkMode": "none",
				"CapAdd":      []string{},
				"CapDrop": []string{
					"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER",
					"CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE",
					"CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP",
					"CAP_SETUID", "CAP_SYS_CHROOT",
				},
				"SecurityOpt":     []string{"no-new-privileges"},
				"RestartPolicy":   map[string]string{"Name": "no"},
				"PidMode":         "private",
				"IpcMode":         "shareable",
				"UtsMode":         "private",
				"PublishAllPorts": false,
				"PortBindings":    map[string]any{},
				"ReadonlyRootfs":  true,
				"Privileged":      false,
			},
			"NetworkSettings": map[string]any{"Networks": map[string]any{"none": map[string]any{}}},
		})
		if code := writeState(); code != 0 {
			return code
		}
		if os.Getenv("VIBE_DELAY_RPC") == "create" {
			if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte("create"), 0600) != nil {
				return 92
			}
		}
		fmt.Fprintln(out, id)
	case "container":
		for _, object := range objects {
			if object["Id"] == args[len(args)-1] {
				raw, err := json.Marshal([]map[string]any{object})
				if err != nil {
					return 83
				}
				fmt.Fprint(out, string(raw))
				return 0
			}
		}
		return 83
	case "start":
		index := -1
		for n, object := range objects {
			if object["Id"] == args[len(args)-1] {
				index = n
				break
			}
		}
		if index < 0 {
			return 84
		}
		labels := objects[index]["Config"].(map[string]any)["Labels"].(map[string]any)
		marker := "interrupted candidate\n"
		if env := os.Getenv("VIBE_FIXTURE_MARKER"); env != "" {
			marker = env
		}
		if os.WriteFile(filepath.Join(labels["io.vibe.stage"].(string), "app.txt"), []byte(marker), 0600) != nil {
			return 85
		}
		objects[index]["State"].(map[string]any)["Status"] = "exited"
		if code := writeState(); code != 0 {
			return code
		}
		if os.Getenv("VIBE_DELAY_RPC") == "start" {
			if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte("start"), 0600) != nil {
				return 92
			}
		}
		fmt.Fprintln(out, `{"type":"step_finish","sessionID":"fixture","part":{"reason":"stop"}}`)
	case "run":
		name, cidfile, image, volume := "", "", "", ""
		for i, arg := range args {
			switch {
			case arg == "--cidfile" && i+1 < len(args):
				cidfile = args[i+1]
			case strings.HasPrefix(arg, "--name="):
				name = strings.TrimPrefix(arg, "--name=")
			case arg == "-v" && i+1 < len(args):
				volume = args[i+1]
			}
			if strings.HasPrefix(arg, "sha256:") && image == "" {
				image = arg
			}
		}
		if env := os.Getenv("VIBE_FIXTURE_IMAGE"); env != "" {
			image = env
		}
		idBytes := sha256.Sum256([]byte(name))
		id := hex.EncodeToString(idBytes[:])
		mounts := []any{}
		if volume != "" {
			parts := strings.Split(volume, ":")
			if len(parts) >= 2 {
				rw := true
				if len(parts) > 2 && strings.Contains(parts[2], "ro") {
					rw = false
				}
				mounts = append(mounts, map[string]any{"Type": "bind", "Source": parts[0], "Destination": parts[1], "RW": rw})
			}
		}
		objects = append(objects, map[string]any{
			"Id": id, "Image": image, "Pod": "",
			"State":  map[string]any{"Status": "exited", "Running": false, "Paused": false, "Restarting": false, "Pid": 0},
			"Config": map[string]any{"Labels": map[string]string{}, "Entrypoint": []string{}, "Cmd": []string{}},
			"Mounts": mounts,
			"HostConfig": map[string]any{
				"NetworkMode": "none", "CapAdd": []string{}, "CapDrop": []string{},
				"SecurityOpt": []string{"no-new-privileges"}, "RestartPolicy": map[string]string{"Name": "no"},
				"PidMode": "private", "IpcMode": "shareable", "UtsMode": "private",
				"ReadonlyRootfs": true, "Privileged": false,
			},
			"NetworkSettings": map[string]any{"Networks": map[string]any{"none": map[string]any{}}},
		})
		if code := writeState(); code != 0 {
			return code
		}
		if cidfile != "" {
			if err := os.WriteFile(cidfile, []byte(id), 0600); err != nil {
				return 93
			}
		}
	case "inspect":
		fmt.Fprintln(out, "0")
	default:
		return 86
	}
	if os.Getenv("VIBE_DELAY_RPC") == args[0] {
		if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte(args[0]), 0600) != nil {
			return 92
		}
	}
	return 0
}
