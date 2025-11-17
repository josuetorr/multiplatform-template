package types

type (
	BooksService interface {
		GetAll() ([]*BookDto, error)
		GetById(Id) (*BookDto, error)
		Create(CreateBookDto) (Id, error)
		Update(Id, UpdateBookDto) (Id, error)
	}
	BaseBook struct {
		Title string
		ISBN  ISBN
		URL   string
	}
	BookEntity struct {
		BaseEntity
		BaseBook
	}
	BookDto struct {
		BookEntity
		Authors []Author
	}
	CreateBookDto = BaseBook
	UpdateBookDto = BookEntity
)
