package domain

import "testing"

func TestUser_fields(t *testing.T) {
	u := User{
		ID:    "usr_456",
		Email: "alice@example.com",
		Roles: []string{"admin", "viewer"},
	}
	if u.ID != "usr_456" {
		t.Errorf("ID = %q, want %q", u.ID, "usr_456")
	}
	if u.Email != "alice@example.com" {
		t.Errorf("Email = %q, want %q", u.Email, "alice@example.com")
	}
	if len(u.Roles) != 2 {
		t.Fatalf("len(Roles) = %d, want 2", len(u.Roles))
	}
	if u.Roles[0] != "admin" {
		t.Errorf("Roles[0] = %q, want %q", u.Roles[0], "admin")
	}
}
