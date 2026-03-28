package main

import "testing"

func TestParseSetValue(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want any
	}{
		{name: "bool true", in: "true", want: true},
		{name: "bool false", in: "false", want: false},
		{name: "null", in: "null", want: nil},
		{name: "int", in: "42", want: int64(42)},
		{name: "uint", in: "18446744073709551615", want: uint64(18446744073709551615)},
		{name: "float", in: "1.25", want: 1.25},
		{name: "string", in: "v1.20.1", want: "v1.20.1"},
		{name: "string with leading zero", in: "01", want: int64(1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseSetValue(tt.in); got != tt.want {
				t.Fatalf("parseSetValue(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}
