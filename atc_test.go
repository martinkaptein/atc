package main

import (
	"math"
	"strconv"
	"testing"
)

func TestParseArgs(t *testing.T) {
	if diff, err := parseArgs(nil); diff != nil || err != nil {
		t.Fatal("no arguments should open the menu")
	}
	for _, tc := range []struct {
		args     []string
		duration Ticks
		count    int
	}{
		{[]string{"10"}, 16 * Minutes, 26},
		{[]string{"30", "37"}, 30 * Minutes, 37},
	} {
		diff, err := parseArgs(tc.args)
		if err != nil || diff.duration != tc.duration || diff.num_planes != tc.count {
			t.Errorf("%v: got %+v, %v", tc.args, diff, err)
		}
	}
	for _, args := range [][]string{
		{"abc"}, {"20", "x"}, {"30", "0"}, {"30", "-1"}, {"30", "20", "1"},
		{strconv.Itoa(math.MaxInt)}, {"20", strconv.Itoa(math.MaxInt)},
	} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("accepted invalid arguments %v", args)
		}
	}
}
