package services

import (
	"github.com/josuetorr/space/api/repo"
	"github.com/josuetorr/space/api/types"
	slice "github.com/josuetorr/space/api/utils"
)

type BooksService struct {
	r *repo.BookRepo
}

func NewBooksService(r *repo.BookRepo) *BooksService {
	return &BooksService{r}
}

func (bs *BooksService) GetAll() ([]*types.BookDto, error) {
	books, err := bs.r.GetAll()
	if err != nil {
		return nil, err
	}
	dtos := slice.Map(books, func(b *types.BookEntity) *types.BookDto {
		return &types.BookDto{
			BookEntity: *b,
			Authors:    []types.Author{},
		}
	})
	return dtos, nil
}

func (bs *BooksService) GetById(id types.Id) (*types.BookDto, error) {
	b, err := bs.r.GetById(id)
	if err != nil {
		return nil, err
	}
	return &types.BookDto{
		BookEntity: *b,
		Authors:    []types.Author{},
	}, nil
}

func (bs *BooksService) Create(dto types.CreateBookDto) (types.Id, error) {
	return bs.r.Create(dto)
}

func (bs *BooksService) Update(id types.Id, dto types.UpdateBookDto) (types.Id, error) {
	return bs.r.Update(id, dto)
}
