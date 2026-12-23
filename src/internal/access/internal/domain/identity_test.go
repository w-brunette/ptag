package domain

import "testing"

func TestIdentity(t *testing.T) {
	if email, ok := Email(" ANA@Example.org "); !ok || email != "ana@example.org" {
		t.Fatal(email)
	}
	if _, ok := Email("Ana <ana@example.org>"); ok {
		t.Fatal("display name in email")
	}
	if name, ok := Name(" Ana   Luís "); !ok || name != "Ana Luís" {
		t.Fatal(name)
	}
	for _, raw := range []string{"", "123", "Ana\x00", "\xff"} {
		if _, ok := Name(raw); ok {
			t.Errorf("invalid name %q", raw)
		}
	}
}
