package adapters

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"plateia/domain"
)

type Inventory struct{ db *sql.DB }

func Open(dsn string, premium, standard int) (Inventory, error) {
	db, e := sql.Open("mysql", dsn)
	if e != nil {
		return Inventory{}, e
	}
	_, e = db.Exec(`CREATE TABLE IF NOT EXISTS seats(code CHAR(2) PRIMARY KEY, price INT NOT NULL,token CHAR(32) COLLATE utf8mb4_bin UNIQUE,expires BIGINT DEFAULT 0,ticket CHAR(12) UNIQUE) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if e != nil {
		return Inventory{}, e
	}
	for _, row := range "ABCDE" {
		price := standard
		if row <= 'B' {
			price = premium
		}
		for i := 1; i <= 8; i++ {
			_, e = db.Exec("INSERT IGNORE INTO seats(code,price) VALUES(?,?)", fmt.Sprintf("%c%d", row, i), price)
			if e != nil {
				return Inventory{}, e
			}
		}
	}
	return Inventory{db}, nil
}
func (s Inventory) Available() ([]domain.Seat, error) {
	rows, e := s.db.Query("SELECT code,price,expires,COALESCE(ticket,'') FROM seats ORDER BY code")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []domain.Seat{}
	for rows.Next() {
		var x domain.Seat
		if e = rows.Scan(&x.Code, &x.Price, &x.Expires, &x.Ticket); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (s Inventory) Change(code, token string, change func(*domain.Seat) error) (domain.Seat, error) {
	var x domain.Seat
	tx, e := s.db.Begin()
	if e != nil {
		return x, e
	}
	defer tx.Rollback()
	filter, key := "code=?", code
	if code == "" {
		filter, key = "token=?", token
	}
	e = tx.QueryRow("SELECT code,price,COALESCE(token,''),expires,COALESCE(ticket,'') FROM seats WHERE "+filter+" FOR UPDATE", key).Scan(&x.Code, &x.Price, &x.Token, &x.Expires, &x.Ticket)
	if e == sql.ErrNoRows {
		return x, domain.Missing
	}
	if e != nil {
		return x, e
	}
	if e = change(&x); e != nil {
		return x, e
	}
	_, e = tx.Exec("UPDATE seats SET token=NULLIF(?,''),expires=?,ticket=NULLIF(?,'') WHERE code=?", x.Token, x.Expires, x.Ticket, x.Code)
	if e != nil {
		return x, e
	}
	return x, tx.Commit()
}
