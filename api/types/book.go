package types

type (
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
