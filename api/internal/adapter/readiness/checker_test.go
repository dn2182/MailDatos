package readiness

import "testing"

func TestSelfDialAddr(t *testing.T) {
	cases := map[string]string{
		":25":            "127.0.0.1:25",
		"0.0.0.0:25":     "127.0.0.1:25",
		"[::]:25":        "127.0.0.1:25",
		"127.0.0.1:2525": "127.0.0.1:2525",
		"mail.test:25":   "mail.test:25",
	}
	for in, want := range cases {
		if got := selfDialAddr(in); got != want {
			t.Errorf("selfDialAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReverseIPv4(t *testing.T) {
	got, err := reverseIPv4("203.0.113.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "5.113.0.203"; got != want {
		t.Errorf("reverseIPv4 = %q, want %q", got, want)
	}

	if _, err := reverseIPv4("not-an-ip"); err == nil {
		t.Error("expected error for invalid IP, got nil")
	}
	if _, err := reverseIPv4("2001:db8::1"); err == nil {
		t.Error("expected error for IPv6 address, got nil")
	}
}

func TestContainsIP(t *testing.T) {
	addrs := []string{"10.0.0.1", "203.0.113.5"}
	if !containsIP(addrs, "203.0.113.5") {
		t.Error("expected containsIP to find 203.0.113.5")
	}
	if containsIP(addrs, "192.0.2.1") {
		t.Error("expected containsIP to not find 192.0.2.1")
	}
}

func TestTrimDot(t *testing.T) {
	if got := trimDot("mx.example.com. "); got != "mx.example.com" {
		t.Errorf("trimDot = %q", got)
	}
}

func TestRunReadyRequiresAllBlockingChecks(t *testing.T) {
	// Every input empty: egress may pass or fail depending on sandbox network
	// reachability, but PTR/HELO/MX-listener must fail on empty config, so
	// Ready must be false regardless.
	report := Run(t.Context(), "", "", "")
	if report.Ready {
		t.Error("expected Ready=false with no config set")
	}
	if report.Warmup == "" {
		t.Error("expected a non-empty warmup notice")
	}
	if len(report.Checks) != 5 {
		t.Errorf("expected 5 checks, got %d", len(report.Checks))
	}
}
