package main

import "testing"

func TestWithCoopPassword(t *testing.T) {
	for _, tc := range []struct{ name, settings, password, want string }{
		{"blank", "[PASSWORD]\r\ncooppassword = \t\r\n[SAVE]\r\nsave_file_extension = co2\r\n", "", "[PASSWORD]\r\ncooppassword = 1234\r\n[SAVE]\r\nsave_file_extension = co2\r\n"},
		{"saved", "[PASSWORD]\ncooppassword = friends\n", "", "[PASSWORD]\ncooppassword = friends\n"},
		{"custom", "[PASSWORD]\ncooppassword = friends\n", "party", "[PASSWORD]\ncooppassword = party\n"},
		{"missing key", "[PASSWORD]\n[SAVE]\n", "", "[PASSWORD]\ncooppassword = 1234\n[SAVE]\n"},
		{"missing section", "[SAVE]\nsave_file_extension = co2", "", "[SAVE]\nsave_file_extension = co2\n[PASSWORD]\ncooppassword = 1234\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := withCoopPassword(tc.settings, tc.password); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
