package main

import "testing"

func TestCheckAddr(t *testing.T) {
	cases := []struct {
		addr   string
		public bool
		ok     bool
	}{
		{"localhost:8080", false, true},
		{"127.0.0.1:8080", false, true},
		{"[::1]:8080", false, true},
		{":8080", false, false},
		{"0.0.0.0:8080", false, false},
		{"192.168.1.10:8080", false, false},
		{"example.com:8080", false, false},
		{"0.0.0.0:8080", true, true},
		{":8080", true, true},
		{"example.com:8080", true, true},
		{"localhost", false, false},
	}
	for _, tc := range cases {
		err := checkAddr(tc.addr, tc.public)
		if tc.ok && err != nil {
			t.Errorf("checkAddr(%q, %v) = %v, want nil", tc.addr, tc.public, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("checkAddr(%q, %v) = nil, want error", tc.addr, tc.public)
		}
	}
}
