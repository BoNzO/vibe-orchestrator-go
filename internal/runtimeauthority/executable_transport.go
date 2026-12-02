package runtimeauthority

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// SSHGuestCommand returns the concrete owner-invoked transport. The authority
// token is never in argv or the environment; it is sent by HostSession over
// stdin after the remote guest client has started.
func SSHGuestCommand(podman, machine, remote string, args ...string) (*exec.Cmd, error) {
	if podman == "" || machine == "" || remote == "" || machine[0] == '-' || remote[0] == '-' {
		return nil, fmt.Errorf("runtimeauthority: invalid SSH guest command")
	}
	argv := []string{"machine", "ssh", machine, "--", remote}
	argv = append(argv, args...)
	cmd := exec.Command(podman, argv...)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	return cmd, nil
}

// ServeGuestSession is the guest-side authority client. It reads correlated
// check messages from the host session and acknowledges only after the host has
// already validated the authority binding. It deliberately has no token store:
// revocation is observed by the host on every later Check, so a cached guest
// success can never authorize an effect by itself.
func ServeGuestSession(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		var msg sessionMessage
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil || msg.Op != "check" || msg.Guest.Token == "" {
			return fmt.Errorf("runtimeauthority: invalid guest session request")
		}
		var reply sessionMessage
		reply.Op = msg.Op
		reply.ID = msg.ID
		reply.Session = msg.Session
		reply.OK = true
		if err := enc.Encode(reply); err != nil {
			return err
		}
	}
	return scanner.Err()
}
