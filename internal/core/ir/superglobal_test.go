package ir

import "testing"

func TestIsSuperglobalArray(t *testing.T) {
	globals := []string{"$_GET", "$_POST", "$_COOKIE", "$_REQUEST"}
	for _, name := range globals {
		if !isSuperglobalArray(name) {
			t.Errorf("isSuperglobalArray(%q) = false, want true", name)
		}
	}
	// Exact match only: these used to match through a substring test.
	others := []string{"$_", "$_GE", "$_GET2", "$REQUEST", "$_POSTS", "$foo", ""}
	for _, name := range others {
		if isSuperglobalArray(name) {
			t.Errorf("isSuperglobalArray(%q) = true, want false", name)
		}
	}
}
