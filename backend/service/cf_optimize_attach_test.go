package service

import (
	"strings"
	"testing"
)

func TestNormalizeAttachHostname(t *testing.T) {
	cases := []struct {
		name     string
		hostname string
		zone     string
		want     string
		wantErr  bool
	}{
		{"prefix", "www", "other.com", "www.other.com", false},
		{"multi level prefix", "a.b", "other.com", "a.b.other.com", false},
		{"fqdn", "www.other.com", "other.com", "www.other.com", false},
		{"apex by empty", "", "other.com", "other.com", false},
		{"apex by at", "@", "other.com", "other.com", false},
		{"apex by zone", "other.com", "other.com", "other.com", false},
		{"case and trailing dot", "WWW.Other.COM.", "other.com", "www.other.com", false},
		{"invalid label", "bad_label", "other.com", "", true},
		{"invalid wildcard", "*", "other.com", "", true},
	}
	for _, c := range cases {
		got, err := normalizeAttachHostname(c.hostname, c.zone)
		if (err != nil) != c.wantErr {
			t.Fatalf("%s: error = %v, wantErr %v", c.name, err, c.wantErr)
		}
		if !c.wantErr && got != c.want {
			t.Fatalf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRelativeNodeName(t *testing.T) {
	cases := []struct{ fqdn, zone, want string }{
		{"www.other.com", "other.com", "www"},
		{"other.com", "other.com", "@"},
		{"a.b.other.com", "other.com", "a.b"},
		{"WWW.Other.COM.", "other.com", "www"},
		{"_cf-custom-hostname.www.other.com", "other.com", "_cf-custom-hostname.www"},
	}
	for _, c := range cases {
		if got := relativeNodeName(c.fqdn, c.zone); got != c.want {
			t.Fatalf("relativeNodeName(%q, %q) = %q, want %q", c.fqdn, c.zone, got, c.want)
		}
	}
}

func TestSanitizeRecordLabel(t *testing.T) {
	cases := []struct{ in, want string }{
		{"www.other.com", "www-other-com"},
		{"WWW.Other.COM", "www-other-com"},
		{"a..b", "a-b"},
		{"-leading-trailing-", "leading-trailing"},
		{"", "host"},
		{"中文.example.com", "example-com"},
	}
	for _, c := range cases {
		if got := sanitizeRecordLabel(c.in); got != c.want {
			t.Fatalf("sanitizeRecordLabel(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	long := sanitizeRecordLabel(strings.Repeat("a", 80) + ".example.com")
	if len(long) > 40 {
		t.Fatalf("sanitizeRecordLabel should cap labels at 40 chars, got %d", len(long))
	}
}
