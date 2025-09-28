package repo

import "fmt"

type EntityCreator[E any] struct {
	TableName string
}

func (ec EntityCreator[E]) SelectAllQuery() string {
	return fmt.Sprintf("select * from %s", ec.TableName)
}

func (ec EntityCreator[E]) SelectByIdQuery() string {
	return fmt.Sprintf("select * from %s", ec.TableName)
}
