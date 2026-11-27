package metadata

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	q, e := Decode(strings.NewReader(`{"questions":[{"id":"q1","topic":"fractions","maxScore":2}]}`))
	if e != nil || len(q) != 1 || q[0].Max != 2 || q[0].Area != "unspecified" {
		t.Fatal("invalid projection", e)
	}
	if _, e = Decode(strings.NewReader(`{"questions":[{"id":"q1","topic":"fractions"}]}`)); e == nil {
		t.Fatal("accepted missing maximum")
	}
}
