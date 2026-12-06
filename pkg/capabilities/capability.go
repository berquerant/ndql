package capabilities

import (
	"errors"
	"strings"
)

var (
	ErrInvalidCapability = errors.New("InvalidCapability")
	ErrCapabilityDenied  = errors.New("CapabilityDenied")
	ErrPathDenied        = errors.New("PathDenied")
	ErrLimitExceeded     = errors.New("LimitExceeded")
)

// Capability is a bitmask of coarse-grained execution and access permissions.
type Capability uint16

const CapNone Capability = 0

const (
	CapFS        Capability = 1 << iota // unrestricted filesystem walking/stat/grep, @file in queries, abspath
	CapEnv                              // env, envor, tmpl env/envor, expr e map
	CapExec                             // sh, lua
	CapDelay                            // sleep
	CapHidden                           // allow dot-prefixed hidden files and directories
	CapSymlinks                         // allow following in-root symlinks
	CapSensitive                        // lift minimal built-in JSON sensitive-file denylist
	CapIgnored                          // include files and directories ignored by .gitignore
	CapAll       = CapFS | CapEnv | CapExec | CapDelay | CapHidden | CapSymlinks | CapSensitive | CapIgnored

	// CapMCPAllowed is the maximum set of coarse capabilities that may be opted into
	// on an MCP server via --allow.
	CapMCPAllowed = CapHidden | CapSymlinks | CapSensitive | CapIgnored
	// CapMCPForbidden is the set of coarse capabilities permanently disallowed on an MCP server.
	CapMCPForbidden = CapFS | CapEnv | CapExec | CapDelay
)

type capToken struct {
	name string
	cap  Capability
}

var capTokens = []capToken{
	{"fs", CapFS},
	{"env", CapEnv},
	{"exec", CapExec},
	{"delay", CapDelay},
	{"hidden", CapHidden},
	{"symlinks", CapSymlinks},
	{"sensitive", CapSensitive},
	{"ignored", CapIgnored},
}

func (c Capability) String() string {
	switch c {
	case CapNone:
		return "none"
	case CapAll:
		return "all"
	}
	var parts []string
	for _, t := range capTokens {
		if c&t.cap != 0 {
			parts = append(parts, t.name)
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ",")
}

// ParseCapabilityToken parses a single coarse-grained capability token name.
func ParseCapabilityToken(tok string) (Capability, bool) {
	switch strings.ToLower(strings.TrimSpace(tok)) {
	case "all":
		return CapAll, true
	case "none":
		return CapNone, true
	}
	lower := strings.ToLower(strings.TrimSpace(tok))
	for _, t := range capTokens {
		if lower == t.name {
			return t.cap, true
		}
	}
	return CapNone, false
}
