package pint_test

import (
	"testing"

	"github.com/invopop/gobl.peppol/addon/pint"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAETransactionType(t *testing.T) {
	t.Run("each flag has its position", func(t *testing.T) {
		tests := map[cbc.Code]pint.AETransactionType{
			"10000000": {FreeTradeZone: true},
			"01000000": {DeemedSupply: true},
			"00100000": {MarginScheme: true},
			"00010000": {Summary: true},
			"00001000": {ContinuousSupply: true},
			"00000100": {DisclosedAgent: true},
			"00000010": {ECommerce: true},
			"00000001": {Export: true},
			"00000000": {},
		}
		for code, want := range tests {
			assert.Equal(t, want, pint.ParseAETransactionType(code), code)
			assert.Equal(t, code, want.Code(), code)
		}
	})

	t.Run("several flags", func(t *testing.T) {
		tt := pint.ParseAETransactionType("10000101")
		assert.Equal(t, pint.AETransactionType{FreeTradeZone: true, DisclosedAgent: true, Export: true}, tt)
		assert.Equal(t, cbc.Code("10000101"), tt.Code())
	})

	t.Run("a missing or short code gives no flags beyond its length", func(t *testing.T) {
		assert.Equal(t, pint.AETransactionType{}, pint.ParseAETransactionType(""))
		assert.Equal(t, pint.AETransactionType{FreeTradeZone: true}, pint.ParseAETransactionType("1"))
	})
}

func TestNormalizeAETransactionType(t *testing.T) {
	code := func(inv *bill.Invoice) cbc.Code {
		t.Helper()
		require.NoError(t, inv.Calculate())
		return inv.Tax.GetExt(pint.ExtKeyAETransactionType)
	}

	t.Run("defaults to 00000000 when unset", func(t *testing.T) {
		inv := aeDocument(bill.InvoiceTypeStandard)
		assert.Equal(t, cbc.Code("00000000"), code(inv))
	})

	t.Run("preserves user-provided code", func(t *testing.T) {
		inv := aeDocument(bill.InvoiceTypeStandard)
		inv.Tax = &bill.Tax{Ext: tax.ExtensionsOf(cbc.CodeMap{pint.ExtKeyAETransactionType: "00010011"})}
		assert.Equal(t, cbc.Code("00010011"), code(inv))
	})

	t.Run("only under the AE regime", func(t *testing.T) {
		inv := scenarioInvoice(l10n.AU.Tax(), bill.InvoiceTypeStandard)
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Tax.GetExt(pint.ExtKeyAETransactionType))
	})
}
