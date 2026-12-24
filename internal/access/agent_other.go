//go:build !linux

package access

func (v Profile) agentSocket() string { return "" }
