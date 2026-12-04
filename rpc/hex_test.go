package rpc

import "testing"

func TestParseQuantityErrors(t *testing.T) {
	cases := []string{
		"",
		"1b4",
		"0x",
		"0xzz",
		"0x-1",
		"0X1b4",
	}

	for _, s := range cases {
		t.Run(s, func(t *testing.T) {
			_, err := ParseQuantity(s)
			if err == nil {
				t.Errorf("ParseQuantity(%q) returned no error", s)
			}
		})
	}
}

func TestParseQuantity(t *testing.T) {
	cases := []struct {
		hex  string
		want string
	}{
		{"0x0", "0"},
		{"0x1", "1"},
		{"0x1b4", "436"},
		{"0x1B4", "436"},
		{"0x3b9aca00", "1000000000"},
		{"0xde0b6b3a7640000", "1000000000000000000"},
		{"0xffffffffffffffff", "18446744073709551615"},
		{"0x10000000000000000", "18446744073709551616"},
	}

	for _, num := range cases {
		t.Run(num.hex, func(t *testing.T) {
			got, err := ParseQuantity(num.hex)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != num.want {
				t.Errorf("got %s, want %s", got, num.want)
			}
		})
	}
}
