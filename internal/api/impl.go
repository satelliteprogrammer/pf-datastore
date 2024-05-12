package api

import (
	"log"
	"net/http"

	"git.rosemyrtle.work/personal-finance/server/internal/dal"
	"github.com/labstack/echo/v4"
)

//go:generate oapi-codegen --config=api.cfg.yaml ../../docs/openapi.yaml

type ServerImpl struct {
	Dal dal.DAL
}

func (*ServerImpl) GetBanks(ctx echo.Context) error {
	return echo.NewHTTPError(http.StatusNotImplemented)
}

func (*ServerImpl) GetBankById(ctx echo.Context, bankId int64) error {
	return echo.NewHTTPError(http.StatusNotImplemented)
}

func (pf *ServerImpl) GetTransactions(ctx echo.Context, params GetTransactionsParams) error {
	if pf.Dal == nil {
		log.Panic("database not available")
	}

	// rows, err := pf.Dal.Query("SELECT tc.name, t.date, t.description, t.id, t.amount FROM pfbudget.transactions t LEFT JOIN pfbudget.transactions_categorized tc ON t.id = tc.id")

	transactions, err := pf.Dal.Transactions()
	if err != nil {
		return ctx.NoContent(http.StatusInternalServerError)
	}

	if len(transactions) == 0 {
		return ctx.NoContent(http.StatusNoContent)
	}

	return ctx.JSON(http.StatusOK, convertTransactions(transactions))
}

func (*ServerImpl) GetTransactionById(ctx echo.Context, transactionId int64) error {
	return echo.NewHTTPError(http.StatusNotImplemented)
}
