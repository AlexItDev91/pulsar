package main

import (
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/AlexItDev91/pulsar/internal/access"
	"golang.org/x/sys/unix"
)

const viewerSlots = 4

func viewerIdentity() (string, error) {
	path, ok := os.LookupEnv("SSH_USER_AUTH")
	if !ok {
		// Older managed Match blocks do not expose the authenticated key.
		return "legacy", nil
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	f := os.NewFile(uintptr(fd), "ssh-auth-info")
	defer f.Close()
	var st unix.Stat_t
	if err = unix.Fstat(fd, &st); err != nil {
		return "", err
	}
	const maxAuthSize = 8192
	if st.Mode&unix.S_IFMT != unix.S_IFREG || int(st.Uid) != os.Getuid() || st.Mode&0022 != 0 || st.Size > maxAuthSize {
		return "", access.ErrPublicKey
	}
	data, err := io.ReadAll(io.LimitReader(f, maxAuthSize+1))
	if err != nil {
		return "", err
	}
	key, ok := strings.CutPrefix(string(data), "publickey ")
	if !ok || len(data) > maxAuthSize {
		return "", access.ErrPublicKey
	}
	_, fingerprint, err := access.PublicKey(key)
	return fingerprint, err
}

// A bound, non-listening abstract socket reserves a slot across processes.
// Linux releases the name on close, even if the exporter is killed.
func reserveViewerSlot() (io.Closer, error) {
	identity, err := viewerIdentity()
	if err != nil {
		return nil, err
	}
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	slot := os.NewFile(uintptr(fd), "viewer-slot")
	for i := range viewerSlots {
		name := "@pulsar-view-" + identity + "-" + strconv.Itoa(i)
		err = unix.Bind(fd, &unix.SockaddrUnix{Name: name})
		if err == nil {
			return slot, nil
		}
		if !errors.Is(err, unix.EADDRINUSE) {
			break
		}
	}
	slot.Close()
	return nil, err
}
