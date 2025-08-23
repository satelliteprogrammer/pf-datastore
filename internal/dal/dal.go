package dal

import "git.rosemyrtle.work/personal-finance/server/internal/entity"

type DAL interface {
	Transaction(transactionId int64) (*entity.Transaction, error)
	Transactions(limit, offset int, description *string, category *string) (entity.Transactions, uint, error)
	InsertTransaction(entity.Transaction) (entity.Transaction, error)
	UpdateTransaction(entity.TransactionId, *entity.CategoryName) (bool, error)
	TransactionExists(uint64) (bool, error)
	Bank(bankId string) (*entity.Bank, error)
	Banks() (entity.Banks, error)
	Categories() (entity.Categories, error)
}

//go:generate go run go.uber.org/mock/mockgen@latest -destination=../mock/mock_dal.gen.go -package=mock . DAL
