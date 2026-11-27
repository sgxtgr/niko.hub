package config

import "testing"

func TestEnv(t *testing.T) {
	t.Setenv("RECSYS_HALF_LIFE_DAYS", "15")
	c, e := FromEnv()
	if e != nil || c.HalfLifeDays != 15 {
		t.Fatal(c, e)
	}
	t.Setenv("RECSYS_HALF_LIFE_DAYS", "bad")
	if _, e = FromEnv(); e == nil {
		t.Fatal("expected error")
	}
}
