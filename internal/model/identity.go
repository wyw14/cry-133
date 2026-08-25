package model

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Identity string

func NewIdentity(prefix string) Identity {
	name := strings.TrimSpace(prefix)
	if name == "" {
		name = "entity"
	}
	return Identity(name + "-" + uuid.NewString())
}

func ParseIdentity(value string) (Identity, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, "-")
	if len(parts) < 6 {
		return "", fmt.Errorf("identity %q has no namespace", value)
	}
	if _, err := uuid.Parse(strings.Join(parts[len(parts)-5:], "-")); err != nil {
		return "", fmt.Errorf("identity %q is invalid: %w", value, err)
	}
	return Identity(value), nil
}

func (id Identity) String() string {
	return string(id)
}

func (id Identity) Empty() bool {
	return strings.TrimSpace(string(id)) == ""
}

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}

type FixedClock struct {
	Value time.Time
}

func (clock FixedClock) Now() time.Time {
	return clock.Value.UTC()
}
