package repo

import (
	"database/sql"
	"time"

	"github.com/josuetorr/space/api/types"
)

const (
	selectAllQuery = `
	select 
		id,
		title,
		isbn,
		url,
		createdAt,
		updatedAt,
		deletedAt
	from books`
	selectByIdQuery = "select * from books where id = ?"
	insertQuery     = `insert into books(title, isbn, url, createdAt, updatedAt, deletedAt) values(?,?,?,?,?,?)`
	updateQuery     = `
	update books
	set 
		createdAt = ?,,
		updatedAt = ?,
		deletedAt = ?
	where id = ?;
	`
	deleteHardQuery = "delete from books where id = ?"
	deleteSoftQuery = `
	update books
		set deletedAt = ?
	where id = ?;
	`
)

type Storer = sql.DB

type BookRepo struct {
	store *Storer
}

func NewBookRepo(store *Storer) *BookRepo {
	return &BookRepo{
		store: store,
	}
}

func (ar *BookRepo) GetAll() ([]*types.BookEntity, error) {
	rows, err := ar.store.Query(selectAllQuery)
	if err != nil {
		return nil, err
	}
	res := []*types.BookEntity{}
	for rows.Next() {
		c := &types.BookEntity{}
		err = rows.Scan(&c.Id, &c.Title, &c.ISBN, &c.URL, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
		if err != nil {
			return nil, err
		}
		res = append(res, c)
	}

	return res, nil
}

func (ar *BookRepo) GetById(id types.Id) (*types.BookEntity, error) {
	row, err := ar.store.Query(selectByIdQuery, id)
	if err != nil {
		return nil, err
	}
	var c *types.BookEntity = nil
	for row.Next() {
		c = &types.BookEntity{}
		// TODO: add all fields
		err = row.Scan(c)
		if err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (ar *BookRepo) Create(data types.CreateBookDto) (types.Id, error) {
	now := time.Now().Unix()
	res, err := ar.store.Exec(
		insertQuery,
		data.Title,
		data.ISBN,
		data.URL,
		now,
		now,
		0,
	)
	if err != nil {
		return -1, err
	}
	return res.LastInsertId()
}

func (ar *BookRepo) Update(id types.Id, data types.UpdateBookDto) (types.Id, error) {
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

func (ar *BookRepo) DeleteHard(id types.Id) error {
	_, err := ar.store.Exec(deleteHardQuery, id)
	return err
}

func (ar *BookRepo) DeleteSoft(id types.Id) error {
	now := time.Now().Unix()
	_, err := ar.store.Exec(deleteSoftQuery, now, id)
	return err
}
