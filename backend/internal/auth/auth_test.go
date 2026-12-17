package auth

import (
	"testing"
	"time"
)

func TestPasswordRoundTrip(t *testing.T) {
	if _, err := HashPassword("short"); err != ErrWeakPassword {
		t.Fatalf("want ErrWeakPassword, got %v", err)
	}
	h, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "correct horse") || CheckPassword(h, "wrong horse") {
		t.Fatal("password check mismatch")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(2, time.Minute)
	first, second := l.Allow("a"), l.Allow("a")
	if !first || !second {
		t.Fatal("first two attempts must pass")
	}
	if l.Allow("a") {
		t.Fatal("third attempt must be blocked")
	}
	if !l.Allow("b") {
		t.Fatal("other keys are independent")
	}
}

func TestRandomTokenUnique(t *testing.T) {
	a, b := RandomToken(24), RandomToken(24)
	if a == b {
		t.Fatal("tokens must differ")
	}
}
