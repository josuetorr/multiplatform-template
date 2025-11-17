package types

type (
	BooksService interface {
		GetAll() ([]*BookDto, error)
		GetById(Id) (*BookDto, error)
		Create(CreateBookDto) (Id, error)
		Update(Id, UpdateBookDto) (Id, error)
	}
	BaseBook struct {
		Title string `json:"title"`
		ISBN  ISBN   `json:"isbn"`
		URL   string `json:"url"`
	}
	BookEntity struct {
		BaseEntity
		BaseBook
	}
	BookDto struct {
		BookEntity
		Authors []Author `json:"authors"`
	}
	CreateBookDto = BaseBook
	UpdateBookDto = BookEntity
)
