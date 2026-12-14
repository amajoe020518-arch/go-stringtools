package stringtools

import "testing"

func TestReverse(t *testing.T) {
    if got := Reverse("hello"); got != "olleh" {
       t.Errorf("got %q, want %q", got, "olleh")
      }
  }
