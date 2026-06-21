package netgsm

import "fmt"

type errKind int

const (
	kindOther errKind = iota
	kindMessageTooLong
	kindInvalidCredentials
	kindInvalidHeader
	kindIYSFilter
	kindInvalidParams
	kindDuplicateLimit
	kindSystem
)

// Error is a NetGSM API error carrying the raw provider code. Match families
// with errors.Is (e.g. errors.Is(err, ErrInvalidHeader) covers codes 40 and 41)
// and inspect the concrete value with errors.As to read Code and Retryable.
type Error struct {
	Code      string
	Message   string
	Retryable bool
	kind      errKind
}

func (e *Error) Error() string {
	if e.Code == "" {
		return "netgsm: " + e.Message
	}
	return fmt.Sprintf("netgsm: %s (code %s)", e.Message, e.Code)
}

// Is matches by error family, so a returned code 41 satisfies ErrInvalidHeader.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.kind != kindOther && t.kind == e.kind
}

// Sentinel errors for matching with errors.Is.
var (
	ErrMessageTooLong     = &Error{kind: kindMessageTooLong, Message: "message text invalid or too long"}
	ErrInvalidCredentials = &Error{kind: kindInvalidCredentials, Message: "invalid credentials or no API permission"}
	ErrInvalidHeader      = &Error{kind: kindInvalidHeader, Message: "sender header is not defined"}
	ErrIYSFilter          = &Error{kind: kindIYSFilter, Message: "IYS-controlled sending not allowed"}
	ErrInvalidParams      = &Error{kind: kindInvalidParams, Message: "invalid or missing parameters"}
	ErrDuplicateLimit     = &Error{kind: kindDuplicateLimit, Message: "duplicate sending limit exceeded"}
	ErrSystem             = &Error{kind: kindSystem, Message: "provider system error", Retryable: true}
)

func errorForCode(code, desc string) *Error {
	switch code {
	case "20":
		return &Error{Code: code, kind: kindMessageTooLong, Message: msgOr(desc, ErrMessageTooLong.Message)}
	case "30":
		return &Error{Code: code, kind: kindInvalidCredentials, Message: msgOr(desc, ErrInvalidCredentials.Message)}
	case "40", "41":
		return &Error{Code: code, kind: kindInvalidHeader, Message: msgOr(desc, ErrInvalidHeader.Message)}
	case "50", "51":
		return &Error{Code: code, kind: kindIYSFilter, Message: msgOr(desc, ErrIYSFilter.Message)}
	case "70":
		return &Error{Code: code, kind: kindInvalidParams, Message: msgOr(desc, ErrInvalidParams.Message)}
	case "85":
		return &Error{Code: code, kind: kindDuplicateLimit, Message: msgOr(desc, ErrDuplicateLimit.Message)}
	case "100":
		return &Error{Code: code, kind: kindSystem, Retryable: true, Message: msgOr(desc, ErrSystem.Message)}
	default:
		return &Error{Code: code, kind: kindOther, Message: msgOr(desc, "unexpected provider code")}
	}
}

func msgOr(desc, fallback string) string {
	if desc != "" {
		return desc
	}
	return fallback
}
