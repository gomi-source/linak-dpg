package referenceoutput

import (
	"strings"
	"testing"
)

// The frames here are from a DPG1M run into an obstruction by
// example/moves -scenarios blocked.
func TestParse(t *testing.T) {
	cases := []struct {
		name  string
		frame []byte
		want  Reading
	}{
		{"up, full speed", []byte{0x12, 0x05, 0x50, 0x18}, Reading{Extension: 1298, Speed: 6224}},
		{"down, full speed", []byte{0x12, 0x05, 0xB0, 0xE7}, Reading{Extension: 1298, Speed: -6224}},
		{"at rest", []byte{0xDB, 0x05, 0x00, 0x00}, Reading{Extension: 1499}},
		{"stalled against the obstruction", []byte{0x9F, 0x04, 0x02, 0x00}, Reading{Extension: 1183, Flags: FlagCollisionRecovery}},
		{"backing away", []byte{0x59, 0x05, 0x52, 0x18}, Reading{Extension: 1369, Speed: 6224, Flags: FlagCollisionRecovery}},
		// The answer to a wake-up from a standing desk that had lost its
		// position.
		{"needs reset", []byte{0xB0, 0x13, 0x01, 0x00}, Reading{Extension: 5040, Flags: FlagNeedsReset}},
		// A reset run: counted from where it began, so below zero on the
		// way down, then a new zero at the end stop and the flag gone.
		{"reset run, setting off", []byte{0xFD, 0xFF, 0xA1, 0xFC}, Reading{Extension: -3, Speed: -864, Flags: FlagNeedsReset}},
		{"reset run, at the end stop", []byte{0x29, 0xEC, 0x01, 0x00}, Reading{Extension: -5079, Flags: FlagNeedsReset}},
		{"reset done", []byte{0x00, 0x00, 0x00, 0x00}, Reading{}},
		// Not seen, but it is what the bits would mean: a flagged report
		// going down must stay negative.
		{"flagged going down", []byte{0x59, 0x05, 0xB2, 0xE7}, Reading{Extension: 1369, Speed: -6224, Flags: FlagCollisionRecovery}},
	}
	for _, c := range cases {
		got, ok := Parse(c.frame)
		if !ok || got != c.want {
			t.Errorf("%s: Parse(% X) = %+v, %v; want %+v", c.name, c.frame, got, ok, c.want)
		}
		if got.Recovering() != (c.want.Flags&FlagCollisionRecovery != 0) {
			t.Errorf("%s: Recovering() = %v", c.name, got.Recovering())
		}
	}
}

func TestParseRejectsShortFrames(t *testing.T) {
	// Three bytes used to be accepted and then read four.
	for _, f := range [][]byte{nil, {0x01}, {0x01, 0x02, 0x03}} {
		if _, ok := Parse(f); ok {
			t.Errorf("Parse(% X) accepted a frame too short to be a report", f)
		}
	}
}

func TestNeedsReset(t *testing.T) {
	r, _ := Parse([]byte{0xB0, 0x13, 0x01, 0x00})
	if !r.NeedsReset() || r.Recovering() {
		t.Errorf("%+v: NeedsReset %v, Recovering %v; want true, false", r, r.NeedsReset(), r.Recovering())
	}
}

func TestDescribeFlags(t *testing.T) {
	if got := DescribeFlags(0); got != "" {
		t.Errorf("no flags described as %q", got)
	}
	for _, tc := range []struct {
		flags uint8
		want  string
	}{
		{FlagNeedsReset, "needs reset"},
		{FlagCollisionRecovery, "collision recovery"},
		{0x8, "flags 0x8, not seen before"},
	} {
		if got := DescribeFlags(tc.flags); !strings.Contains(got, tc.want) {
			t.Errorf("DescribeFlags(0x%X) = %q, want it to mention %q", tc.flags, got, tc.want)
		}
	}
}
