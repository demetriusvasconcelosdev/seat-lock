package domain

import "testing"

func TestExpiry(t *testing.T) {
	var s Seat
	if s.Reserve("one", 1) != nil || s.Reserve("two", 180) != Conflict || s.Confirm("ticket", 181) != Expired {
		t.Fatal(s)
	}
	if s.Reserve("two", 181) != nil || s.Token != "two" || s.Release(182) != nil {
		t.Fatal(s)
	}
}
func TestSale(t *testing.T) {
	var s Seat
	s.Reserve("token", 1)
	s.Confirm("first", 2)
	s.Confirm("second", 200)
	if s.Ticket != "first" || s.Release(201) != Conflict || s.Reserve("token2", 999) != Conflict {
		t.Fatal(s)
	}
}
