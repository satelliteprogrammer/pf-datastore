package dal

import "git.rosemyrtle.work/personal-finance/server/internal/entity"

type DAL interface {
	Transaction() entity.Transaction
	Transactions() entity.Transactions
	Bank() entity.Bank
	Banks() entity.Banks
}

//go:generate mockgen -destination=../mock/mock_dal.gen.go -package=mock . DAL
