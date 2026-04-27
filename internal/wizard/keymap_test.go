package wizard

import (
	"testing"
)

func TestIsShiftEnterCSI(t *testing.T) {
	t.Parallel()
	cases := []struct {
		b    []byte
		want bool
	}{
		{[]byte("\x1b[13;2u"), true},
		{[]byte("\x1b[13:2u"), true},
		{[]byte("\x1b[27;13;2~"), true},
		{[]byte("\x1b[13;2~"), false},
		{[]byte("\x1b[13u"), false},
		{[]byte("\r"), false},
	}
	for _, tc := range cases {
		if got := isShiftEnterCSI(tc.b); got != tc.want {
			t.Errorf("isShiftEnterCSI(%q) = %v, want %v", tc.b, got, tc.want)
		}
	}
}
