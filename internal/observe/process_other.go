//go:build !linux

package observe

import p "github.com/AlexItDev91/pulsar/internal/protocol"

func (*Processes) Sample(*p.Frame) {}
