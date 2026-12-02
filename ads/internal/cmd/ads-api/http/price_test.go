package http

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolvePriceCents(t *testing.T) {
	number := func(s string) *json.Number { return new(json.Number(s)) }

	valid := map[string]struct {
		price      *json.Number
		priceCents *int64
		want       int64
	}{
		"nothing given":                  {want: 0},
		"price_cents only":               {priceCents: new(int64(1999)), want: 1999},
		"integer price":                  {price: number("150"), want: 15000},
		"price with one decimal":         {price: number("19.5"), want: 1950},
		"price with two decimals":        {price: number("19.99"), want: 1999},
		"price below one euro":           {price: number("0.07"), want: 7},
		"free ad":                        {price: number("0"), want: 0},
		"free ad in cents":               {priceCents: new(int64(0)), want: 0},
		"price and price_cents matching": {price: number("19.99"), priceCents: new(int64(1999)), want: 1999},
	}
	for name, tc := range valid {
		t.Run(name, func(t *testing.T) {
			got, err := resolvePriceCents(tc.price, tc.priceCents)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	invalid := map[string]struct {
		price      *json.Number
		priceCents *int64
		wantErr    error
	}{
		"more than 2 decimals":         {price: number("10.999"), wantErr: errInvalidPrice},
		"exponent notation":            {price: number("1e2"), wantErr: errInvalidPrice},
		"overflowing cents":            {price: number("92233720368547758.08"), wantErr: errInvalidPrice},
		"price and price_cents differ": {price: number("19.99"), priceCents: new(int64(1998)), wantErr: errPriceMismatch},
		"negative price":               {price: number("-1.5"), wantErr: errNegativePrice},
		"negative price_cents":         {priceCents: new(int64(-150)), wantErr: errNegativePrice},
		"negative price and price_cents": {
			price: number("-1.5"), priceCents: new(int64(-150)), wantErr: errNegativePrice,
		},
	}
	for name, tc := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := resolvePriceCents(tc.price, tc.priceCents)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestCentsToEuros(t *testing.T) {
	assert.Equal(t, 19.99, centsToEuros(1999))
	assert.Equal(t, 150.0, centsToEuros(15000))
	assert.Equal(t, 0.07, centsToEuros(7))
}
