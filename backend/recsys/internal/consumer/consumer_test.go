package consumer

import "testing"

func TestDecode(t *testing.T) {
	for _, s := range []string{`{}`, `{"eventId":"bad"}`, `not json`} {
		if _, e := Decode([]byte(s)); e == nil {
			t.Fatal("accepted invalid event")
		}
	}
	if _, e := Decode([]byte(`{"eventId":"11111111-1111-4111-8111-111111111111","submissionId":"22222222-2222-4222-8222-222222222222","recordedAt":"2026-11-27T12:00:00Z"}`)); e != nil {
		t.Fatal(e)
	}
}
