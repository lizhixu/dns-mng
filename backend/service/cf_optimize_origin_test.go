package service

import "testing"

func TestNormalizeOriginType(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "A", false},
		{"a", "A", false},
		{" A ", "A", false},
		{"aaaa", "AAAA", false},
		{"CNAME", "CNAME", false},
		{"TXT", "", true},
		{"MX", "", true},
	}
	for _, c := range cases {
		got, err := normalizeOriginType(c.in)
		if (err != nil) != c.wantErr {
			t.Fatalf("normalizeOriginType(%q) error = %v, wantErr %v", c.in, err, c.wantErr)
		}
		if got != c.want {
			t.Fatalf("normalizeOriginType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeOriginValue(t *testing.T) {
	const (
		zone     = "example.com"
		origin   = "origin-www.example.com"
		hostname = "www.example.com"
	)

	cases := []struct {
		name       string
		originType string
		value      string
		want       string
		wantErr    bool
	}{
		{"ipv4", "A", " 1.2.3.4 ", "1.2.3.4", false},
		{"ipv4 rejects ipv6", "A", "2001:db8::1", "", true},
		{"ipv4 rejects hostname", "A", "origin.example.net", "", true},
		{"ipv6", "AAAA", "2001:db8::1", "2001:db8::1", false},
		{"ipv6 rejects ipv4", "AAAA", "1.2.3.4", "", true},
		{"cname hostname", "CNAME", "Origin.Example.NET.", "origin.example.net", false},
		{"cname rejects ip", "CNAME", "1.2.3.4", "", true},
		{"cname rejects single label", "CNAME", "localhost", "", true},
		{"cname rejects self", "CNAME", origin, "", true},
		{"cname rejects business hostname", "CNAME", hostname, "", true},
		{"cname rejects apex", "CNAME", zone, "", true},
	}
	for _, c := range cases {
		got, err := normalizeOriginValue(c.originType, c.value, zone, origin, hostname)
		if (err != nil) != c.wantErr {
			t.Fatalf("%s: normalizeOriginValue(%q, %q) error = %v, wantErr %v", c.name, c.originType, c.value, err, c.wantErr)
		}
		if !c.wantErr && got != c.want {
			t.Fatalf("%s: normalizeOriginValue(%q, %q) = %q, want %q", c.name, c.originType, c.value, got, c.want)
		}
	}
}
