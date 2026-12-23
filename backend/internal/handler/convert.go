package handler

import (
	"fmt"
	"jobtracker/internal/api"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

func toPgDate(time time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  time,
		Valid: true,
	}
}

func toOptPgDate(opt api.OptDate) pgtype.Date {
	value, ok := opt.Get()
	if !ok {
		return pgtype.Date{
			Valid: false,
		}
	}
	return pgtype.Date{Time: time.Time(value), Valid: true}
}

func toOptDecimal(opt api.OptMoney) (*decimal.Decimal, error) {
	value, ok := opt.Get()
	if !ok {
		zero := decimal.Zero
		return &zero, nil
	}

	convertedValue, err := decimal.NewFromString(string(value))
	if err != nil {
		return nil, fmt.Errorf("invalid decimal format: %w", err)
	}

	return &convertedValue, nil
}
