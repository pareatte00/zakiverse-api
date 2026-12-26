package model

import "github.com/go-jet/jet/v2/postgres"

type Count struct {
	Count int64 `alias:"count"`
}

func (c Count) SelectStmt() postgres.SelectStatement {
	return postgres.SELECT(postgres.COUNT(postgres.STAR).AS("count.count"))
}

func (c Count) SelectStmtDistinct(col postgres.Expression) postgres.SelectStatement {
	return postgres.SELECT(postgres.COUNT(postgres.DISTINCT(col)).AS("count.count"))
}
