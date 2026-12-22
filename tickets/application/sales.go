package application

import "plateia/domain"

type Inventory interface {
	Change(code, token string, change func(*domain.Seat) error) (domain.Seat, error)
	Available() ([]domain.Seat, error)
}
type Sales struct {
	Inventory Inventory
	Clock     func() int64
	Code      func(int) string
}

func (s Sales) Hold(code string) (domain.Seat, error) {
	return s.Inventory.Change(code, "", func(seat *domain.Seat) error { return seat.Reserve(s.Code(16), s.Clock()) })
}
func (s Sales) Buy(token string) (domain.Seat, error) {
	return s.Inventory.Change("", token, func(seat *domain.Seat) error { return seat.Confirm(s.Code(6), s.Clock()) })
}
func (s Sales) Release(token string) error {
	_, e := s.Inventory.Change("", token, func(seat *domain.Seat) error { return seat.Release(s.Clock()) })
	return e
}
