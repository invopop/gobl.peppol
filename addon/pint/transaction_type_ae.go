package pint

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
)

// AETransactionType is a parsed PINT AE invoice transaction type (BTAE-02).
type AETransactionType struct {
	FreeTradeZone    bool
	DeemedSupply     bool
	MarginScheme     bool
	Summary          bool
	ContinuousSupply bool
	DisclosedAgent   bool
	ECommerce        bool
	Export           bool
}

var transactionTypeFlags = []func(*AETransactionType) *bool{
	func(t *AETransactionType) *bool { return &t.FreeTradeZone },
	func(t *AETransactionType) *bool { return &t.DeemedSupply },
	func(t *AETransactionType) *bool { return &t.MarginScheme },
	func(t *AETransactionType) *bool { return &t.Summary },
	func(t *AETransactionType) *bool { return &t.ContinuousSupply },
	func(t *AETransactionType) *bool { return &t.DisclosedAgent },
	func(t *AETransactionType) *bool { return &t.ECommerce },
	func(t *AETransactionType) *bool { return &t.Export },
}

func normalizeTransactionTypeAE(inv *bill.Invoice) {
	if inv == nil {
		return
	}
	if inv.Tax == nil {
		inv.Tax = new(bill.Tax)
	}
	inv.Tax.Ext = inv.Tax.Ext.SetIfEmpty(ExtKeyAETransactionType, "00000000")
}

// ParseAETransactionType reads the 8 binary flags of a PINT AE transaction type code.
func ParseAETransactionType(code cbc.Code) AETransactionType {
	var t AETransactionType
	s := code.String()
	for i, get := range transactionTypeFlags {
		if len(s) > i && s[i] == '1' {
			*get(&t) = true
		}
	}
	return t
}

// Code returns the 8-character transaction type code.
func (t AETransactionType) Code() cbc.Code {
	b := []byte("00000000")
	for i, get := range transactionTypeFlags {
		if *get(&t) {
			b[i] = '1'
		}
	}
	return cbc.Code(b)
}

func invoiceTransactionType(check func(AETransactionType) bool) func(any) bool {
	return func(val any) bool {
		inv, ok := val.(*bill.Invoice)
		return ok && inv != nil && check(ParseAETransactionType(inv.Tax.GetExt(ExtKeyAETransactionType)))
	}
}
