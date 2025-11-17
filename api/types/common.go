package types

type (
	Id         = int64
	BaseEntity struct {
		Id        Id
		CreatedAt uint
		UpdatedAt uint
		DeletedAt uint
	}
	ISBN   = string
	Author = string
)
