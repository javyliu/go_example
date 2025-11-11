package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "javy"
	want := regexp.MustCompile(`\b` + name + `\b`)
	msg, err := Hello(name)
	if err != nil {
		t.Fatal(err)
	}
	if !want.MatchString(msg) {
		t.Errorf(`Hello("javy") = %q, %v, want match for %#q`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	name := ""
	want := "empty name"
	msg, err := Hello(name)
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", %q`, msg, err, want)
	}
}
