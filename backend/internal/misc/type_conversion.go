package misc

import (
	"fmt"
	"jobtracker/internal/api"

	"github.com/shopspring/decimal"
)

func OptMoneyToDecimal(opt api.OptMoney) (*decimal.Decimal, error) {
	value, ok := opt.Get()
	if !ok {
		zero := decimal.Zero
		return &zero, nil
		// return nil, nil
	}

	convertedValue, err := decimal.NewFromString(string(value))
	if err != nil {
		return nil, fmt.Errorf("invalid decimal format: %w", err)
	}

	return &convertedValue, nil
}

func DecimalToMoney(d decimal.Decimal) api.Money {
	return api.Money(d.StringFixed(2))
}
