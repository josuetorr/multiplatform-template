package types

type (
	Id         = int64
	BaseEntity struct {
		Id        Id   `json:"id"`
		CreatedAt uint `json:"created_at"`
		UpdatedAt uint `json:"updated_at"`
		DeletedAt uint `json:"deleted_at"`
	}
	ISBN   = string
	Author = string
)
