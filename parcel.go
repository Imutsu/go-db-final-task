package main

import (
	"database/sql"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// Добавляем новую запись в таблицу parcel
	// number не передаём, потому что это автоинкрементное поле
	res, err := s.db.Exec(`
		INSERT INTO parcel (client, status, address, created_at)
		VALUES (?, ?, ?, ?)
	`, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}

	// Получаем id только что добавленной записи.
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// Читаем одну посылку по её номеру
	row := s.db.QueryRow(`
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE number = ?
	`, number)

	p := Parcel{}

	// Сканируем данные из строки в поля структуры
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return p, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// Получаем все посылки клиента
	rows, err := s.db.Query(`
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE client = ?
	`, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Parcel

	// Проходим по всем найденным строкам
	for rows.Next() {
		var p Parcel

		err = rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, err
		}

		res = append(res, p)
	}

	// Проверяем, не было ли ошибки во время обхода rows
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// Обновляем статус у посылки по её номеру
	_, err := s.db.Exec(`
		UPDATE parcel
		SET status = ?
		WHERE number = ?
	`, status, number)

	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// Менять адрес можно только у посылки со статусом registered
	// Поэтому добавляем это условие прямо в SQL-запрос
	_, err := s.db.Exec(`
		UPDATE parcel
		SET address = ?
		WHERE number = ? AND status = ?
	`, address, number, ParcelStatusRegistered)

	return err
}

func (s ParcelStore) Delete(number int) error {
	// Удалять можно только посылку со статусом registered
	_, err := s.db.Exec(`
		DELETE FROM parcel
		WHERE number = ? AND status = ?
	`, number, ParcelStatusRegistered)

	return err
}
