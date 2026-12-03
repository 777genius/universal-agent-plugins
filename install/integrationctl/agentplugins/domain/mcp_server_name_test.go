package domain

import (
	"strings"
	"testing"
)

func TestValidateMCPServerName(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"context7", "my.server_1-b", "сервер", "a b"} {
		if err := ValidateMCPServerName(name); err != nil {
			t.Errorf("%q rejected: %v", name, err)
		}
	}
	for name, label := range map[string]string{
		"": "empty", " x": "leading space", "x\t": "trailing tab", "a\x00b": "NUL",
		"a‮b": "bidi override", "a​b": "zero width space", "a\xffb": "invalid UTF-8",
		strings.Repeat("a", MaxMCPServerNameBytes+1): "too long",
	} {
		if err := ValidateMCPServerName(name); err == nil {
			t.Errorf("%s accepted", label)
		}
	}
}
