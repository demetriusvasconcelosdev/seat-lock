package domain

import "errors"

var Conflict = errors.New("poltrona indisponível")
var Expired = errors.New("tempo esgotado")
var Missing = errors.New("reserva desconhecida")

type Seat struct {
	Code    string
	Price   int
	Token   string
	Expires int64
	Ticket  string
}

func (s Seat) State(now int64) string {
	if s.Ticket != "" {
		return "vendido"
	}
	if s.Expires > now {
		return "reservado"
	}
	return "livre"
}
func (s *Seat) Reserve(token string, now int64) error {
	if s.State(now) != "livre" {
		return Conflict
	}
	s.Token = token
	s.Expires = now + 180
	return nil
}
func (s *Seat) Confirm(ticket string, now int64) error {
	if s.Ticket != "" {
		return nil
	}
	if s.Expires <= now {
		return Expired
	}
	s.Ticket = ticket
	return nil
}
func (s *Seat) Release(now int64) error {
	if s.Ticket != "" {
		return Conflict
	}
	if s.Expires <= now {
		return Expired
	}
	s.Token = ""
	s.Expires = 0
	return nil
}
