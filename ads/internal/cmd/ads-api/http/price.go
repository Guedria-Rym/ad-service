package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	errInvalidPrice  = errors.New("price must be a decimal number of euros with at most 2 decimals")
	errPriceMismatch = errors.New("price and price_cents do not describe the same amount")
	errNegativePrice = errors.New("price must not be negative")
)

// centsToEuros converts the stored amount in cents to the euro amount exposed by the API.
func centsToEuros(cents int64) float64 {
	return float64(cents) / 100
}

// resolvePriceCents returns the amount in cents described by a request carrying the price in euros, the deprecated
// price in cents, or both. When both are given they must describe the same amount. When none is given, the amount is 0.
// The amount must not be negative: 0 (a free ad) is accepted.
func resolvePriceCents(price *json.Number, priceCents *int64) (int64, error) {
	if price == nil {
		if priceCents == nil {
			return 0, nil
		}

		return nonNegative(*priceCents)
	}

	cents, err := eurosToCents(*price)
	if err != nil {
		return 0, err
	}

	if priceCents != nil && *priceCents != cents {
		return 0, fmt.Errorf("%w: price %s is %d cents, price_cents is %d", errPriceMismatch, price, cents, *priceCents)
	}

	return nonNegative(cents)
}

// nonNegative returns cents, or errNegativePrice when it is below 0.
func nonNegative(cents int64) (int64, error) {
	if cents < 0 {
		return 0, fmt.Errorf("%w: got %d cents", errNegativePrice, cents)
	}

	return cents, nil
}

// eurosToCents converts a JSON number of euros to cents without going through a float, so that 19.99 is always 1999.
// Numbers with more than 2 decimals, in exponent notation or overflowing int64 cents are rejected.
func eurosToCents(price json.Number) (int64, error) {
	raw := price.String()

	if strings.ContainsAny(raw, "eE") {
		return 0, fmt.Errorf("%w: got %q", errInvalidPrice, raw)
	}

	units, decimals, _ := strings.Cut(raw, ".")
	if len(decimals) > 2 {
		return 0, fmt.Errorf("%w: got %q", errInvalidPrice, raw)
	}

	cents, err := strconv.ParseInt(units+decimals+strings.Repeat("0", 2-len(decimals)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: got %q", errInvalidPrice, raw)
	}

	return cents, nil
}
