package direct

import (
	"reflect"
	"sort"
	"testing"
)

// TestGroupByDomainMixedRecipients covers the mixed-To acceptance case: recipients across multiple domains in one send group by
// recipient domain, case-insensitively, preserving each address's original
// form.
func TestGroupByDomainMixedRecipients(t *testing.T) {
	rcpts := []string{"a@example.com", "b@Example.com", "c@other.test", "d@other.test"}

	groups, invalid := groupByDomain(rcpts)

	if len(invalid) != 0 {
		t.Fatalf("invalid = %v, want none", invalid)
	}

	want := map[string][]string{
		"example.com": {"a@example.com", "b@Example.com"},
		"other.test":  {"c@other.test", "d@other.test"},
	}
	if len(groups) != len(want) {
		t.Fatalf("got %d domain groups, want %d: %+v", len(groups), len(want), groups)
	}
	for domain, rcpts := range want {
		got := groups[domain]
		sort.Strings(got)
		sort.Strings(rcpts)
		if !reflect.DeepEqual(got, rcpts) {
			t.Errorf("group[%q] = %v, want %v", domain, got, rcpts)
		}
	}
}

// TestGroupByDomainUnparseableRecipient covers an address with no "@": it
// must not land in a "" domain group, since there's no domain to MX-resolve
// — Send bounces these immediately instead of deferring them onto a retry
// ladder that could never make them deliverable.
func TestGroupByDomainUnparseableRecipient(t *testing.T) {
	rcpts := []string{"ok@example.com", "not-an-address", "also@example.com"}

	groups, invalid := groupByDomain(rcpts)

	if _, ok := groups[""]; ok {
		t.Errorf("groups contains a \"\" domain entry: %+v", groups)
	}
	if want := []string{"not-an-address"}; !reflect.DeepEqual(invalid, want) {
		t.Errorf("invalid = %v, want %v", invalid, want)
	}
	if got := groups["example.com"]; len(got) != 2 {
		t.Errorf("groups[example.com] = %v, want 2 entries", got)
	}
}
