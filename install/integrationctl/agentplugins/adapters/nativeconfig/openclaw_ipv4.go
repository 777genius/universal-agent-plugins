package nativeconfig

import (
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

// Match URL's non-strict domain-to-ASCII mapping before its ends-in-a-number
// and IPv4 algorithms, including hexadecimal, octal and abbreviated forms.
// https://url.spec.whatwg.org/#concept-ipv4-parser
var openClawIDNA = idna.New(idna.MapForLookup(), idna.StrictDomainName(false),
	idna.CheckHyphens(false), idna.VerifyDNSLength(false))

func openClawIPv4Host(host string) bool {
	ascii, err := openClawIDNA.ToASCII(host)
	if err != nil || !validOpenClawASCIIHost(ascii) {
		return false
	}
	parts := strings.Split(ascii, ".")
	if len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if !openClawEndsInNumber(parts[len(parts)-1]) {
		return true
	}
	if len(parts) > 4 {
		return false
	}
	for i, part := range parts {
		number, err := openClawIPv4Number(part)
		if err != nil || i < len(parts)-1 && number > 255 {
			return false
		}
		if i == len(parts)-1 {
			return number < uint64(1)<<(8*(5-len(parts)))
		}
	}
	return false
}

func openClawEndsInNumber(label string) bool {
	if label != "" && strings.Trim(label, "0123456789") == "" {
		return true
	}
	// Check the complete spelling before parsing its magnitude: ParseUint may
	// report overflow before seeing a later non-hex character in a DNS label.
	return len(label) >= 2 && strings.EqualFold(label[:2], "0x") &&
		strings.Trim(label[2:], "0123456789abcdefABCDEF") == ""
}

func openClawIPv4Number(input string) (uint64, error) {
	if input == "" {
		return 0, strconv.ErrSyntax
	}
	base := 10
	if len(input) >= 2 && strings.EqualFold(input[:2], "0x") {
		base, input = 16, input[2:]
	} else if len(input) >= 2 && input[0] == '0' {
		base, input = 8, input[1:]
	}
	if input == "" {
		return 0, nil
	}
	return strconv.ParseUint(input, base, 32)
}

// validOpenClawASCIIHost applies URL's forbidden-domain-code-point check after
// UTS46 mapping: ignored-only names become empty and compatibility punctuation
// can become forbidden ASCII even when the original Unicode spelling parsed.
func validOpenClawASCIIHost(host string) bool {
	if host == "" {
		return false
	}
	for _, r := range host {
		if r <= 0x20 || r == 0x7f || strings.ContainsRune("#%/:<>?@[\\]^|", r) {
			return false
		}
	}
	return true
}
