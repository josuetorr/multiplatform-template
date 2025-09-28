package repo

import (
	"database/sql"
	"time"

	"github.com/josuetorr/space/api/types"
)

const (
	selectAllQuery  = "select * from cards"
	selectByIdQuery = "select * from cards where id = ?"
	insertQuery     = `
	insert into cards(createdAt, updatedAt, deletedAt) values(?,?,?)`
	updateQuery = `
	update cards
	set 
		createdAt = ?,
		updatedAt = ?,
		deletedAt = ?
	where id = ?;
	`
	deleteHardQuery = "delete from cards where id = ?"
	deleteSoftQuery = `
	update cards
		set deletedAt = ?
	where id = ?;
	`
)

type Storer = sql.DB

type CardRepo struct {
	store *Storer
}

func NewCardRepo(store *Storer) *CardRepo {
	return &CardRepo{
		store: store,
	}
}

func (ar *CardRepo) GetAll() (types.Cards_P, error) {
	rows, err := ar.store.Query(selectAllQuery)
	if err != nil {
		return nil, err
	}
	res := types.Cards_P{}
	for rows.Next() {
		c := &types.Card{}
		err = rows.Scan(c)
		if err != nil {
			return nil, err
		}
		res = append(res, c)
	}

	return res, nil
}

func (ar *CardRepo) GetById(id types.Id) (*types.Card, error) {
	row, err := ar.store.Query(selectByIdQuery, id)
	if err != nil {
		return nil, err
	}
	var c *types.Card = nil
	for row.Next() {
		c = &types.Card{}
		// TODO: add all fields
		err = row.Scan(c)
		if err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (ar *CardRepo) Create(data types.CreateCardDto) (types.Id, error) {
	now := time.Now().Unix()
	res, err := ar.store.Exec(
		insertQuery,
		now,
		now,
		0,
	)
	if err != nil {
		return -1, err
	}
	return res.LastInsertId()
}

func (ar *CardRepo) Update(id types.Id, data types.UpdateCardDto) (types.Id, error) {
	now := time.Now().Unix()
	res, err := ar.store.Exec(
		updateQuery,
		data.CreatedAt,
		now,
		0,
		id,
	)
	if err != nil {
		return -1, err
	}
	return res.LastInsertId()
}

func (ar *CardRepo) DeleteHard(id types.Id) error {
	_, err := ar.store.Exec(deleteHardQuery, id)
	return err
}

func (ar *CardRepo) DeleteSoft(id types.Id) error {
	now := time.Now().Unix()
	_, err := ar.store.Exec(deleteSoftQuery, now, id)
	return err
}
