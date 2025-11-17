package types

type (
	BookService interface {
		GetAll() (BookDto, error)
		GetById(Id) (BookDto, error)
		Create(CreateBookDto) error
		Update(UpdateBookDto) error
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
