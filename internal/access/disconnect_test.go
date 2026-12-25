package access

import (
	"errors"
	"io"
	"strings"
	"testing"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

func TestSSHDisconnectDistinguishesEOFAndInvalidData(t *testing.T) {
	for input, want := range map[string]error{"": io.EOF, "not a frame\n": p.ErrFrame} {
		s := Session{reader: p.NewReader(strings.NewReader(input))}
		if _, err := s.Next(); !errors.Is(err, want) || err.Error() == io.EOF.Error() {
			t.Errorf("got %v, want contextual %v", err, want)
		}
	}
}
