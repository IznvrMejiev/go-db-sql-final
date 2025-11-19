package main

import (
	"database/sql"
	"errors"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) CreateTableIfNotExists() error {
	schema := `
	CREATE TABLE IF NOT EXISTS parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client INTEGER NOT NULL,
		status TEXT NOT NULL,
		address TEXT NOT NULL,
		created_at TEXT NOT NULL
	);`
	_, err := s.db.Exec(schema)
	return err
}

func (s ParcelStore) Add(p Parcel) (int, error) {

	res, err := s.db.Exec(
		`INSERT INTO parcel(client, status, address, created_at) VALUES(?, ?, ?, ?)`,
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	if err != nil {
		return 0, err
	}

	id64, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id64), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	var p Parcel
	row := s.db.QueryRow(`SELECT number, client, status, address, created_at FROM parcel WHERE number = ?`, number)
	if err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(`SELECT number, client, status, address, created_at FROM parcel WHERE client = ? ORDER BY created_at ASC`, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	res, err := s.db.Exec(`UPDATE parcel SET status = ? WHERE number = ?`, status, number)
	if err != nil {
		return err
	}
	ra, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if ra == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {

	var current string
	if err := s.db.QueryRow(`SELECT status FROM parcel WHERE number = ?`, number).Scan(&current); err != nil {
		return err
	}

	if current != ParcelStatusRegistered {
		return errors.New("cannot change address: parcel status is not registered")
	}

	res, err := s.db.Exec(`UPDATE parcel SET address = ? WHERE number = ?`, address, number)
	if err != nil {
		return err
	}
	ra, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if ra == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {

	var current string
	if err := s.db.QueryRow(`SELECT status FROM parcel WHERE number = ?`, number).Scan(&current); err != nil {
		return err
	}

	if current != ParcelStatusRegistered {
		return errors.New("cannot delete parcel: parcel status is not registered")
	}

	res, err := s.db.Exec(`DELETE FROM parcel WHERE number = ?`, number)
	if err != nil {
		return err
	}
	ra, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if ra == 0 {
		return sql.ErrNoRows
	}
	return nil
}
