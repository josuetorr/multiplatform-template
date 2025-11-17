package repo

import "errors"

var InvalidSelectQuery = errors.New("Invalid Select Query")

// Maybe we should have different "types" of query builder so
// the type system respect the order of queries. This way, we don't
// need to return errors
// E.g.
// qBuilder := QueryBuilder{}
// selectQuery = qBuilder.Select().From().Where()
// insertQuery := qBuilder.Build()
// type QueryBuilder struct {
// 	q string
// }
//
// func (qb *QueryBuilder) Select(entries ...string) (*QueryBuilder, error) {
// 	if len(qb.q) != 0 {
// 		return nil, InvalidSelectQuery
// 	}
// 	for _, entry := range entries {
// 	}
// 	return qb, nil
// }
