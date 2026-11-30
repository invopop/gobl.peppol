package pint_test

import (
	"testing"

	"github.com/invopop/gobl.peppol/addon/pint"
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validEndpoints(code string) []*org.Endpoint {
	return []*org.Endpoint{{URI: cbc.URI("iso6523-actorid-upis::0151:" + code)}}
}

func baseInvoice() *bill.Invoice {
	return &bill.Invoice{
		Supplier: &org.Party{
			Name:      "Seller Pty Ltd",
			TaxID:     &tax.Identity{Country: "AU", Code: "51824753556"},
			Endpoints: validEndpoints("51824753556"),
		},
		Customer: &org.Party{
			Name:      "Buyer Pty Ltd",
			TaxID:     &tax.Identity{Country: "AU", Code: "53004085616"},
			Endpoints: validEndpoints("53004085616"),
		},
	}
}

// faults validates the invoice with the PINT addon, in the given contexts too,
// and returns the faults raised, or "" if there are none.
func faults(t *testing.T, inv *bill.Invoice, ctx ...rules.WithContext) string {
	t.Helper()
	err := rules.Validate(inv, append([]rules.WithContext{tax.AddonContext(pint.V1)}, ctx...)...)
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestBillInvoiceRules(t *testing.T) {
	validate := func(inv *bill.Invoice) error {
		return rules.Validate(inv, tax.AddonContext(pint.V1))
	}

	t.Run("supplier electronic address is required (ibr-081)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Endpoints = nil
		err := validate(inv)
		assert.ErrorContains(t, err, "supplier electronic address is required")
	})

	t.Run("customer electronic address is required (ibr-080)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer.Endpoints = nil
		err := validate(inv)
		assert.ErrorContains(t, err, "customer electronic address is required")
	})

	t.Run("supplier must be identifiable (ibr-co-26)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.TaxID = nil
		inv.Supplier.Identities = nil
		err := validate(inv)
		assert.ErrorContains(t, err, "supplier must have a tax ID or identity")
	})

	t.Run("supplier identity alone is enough (ibr-co-26)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.TaxID = nil
		inv.Supplier.Identities = []*org.Identity{{Scope: org.IdentityScopeLegal, Code: "51824753556"}}
		err := validate(inv)
		if err != nil {
			assert.NotContains(t, err.Error(), "tax ID or identity")
		}
	})
}

func TestBillPartyRules(t *testing.T) {
	const (
		faultCustomer    = "GOBL-PEPPOL-PINT-BILL-INVOICE-03"
		faultCustomerIDs = "GOBL-PEPPOL-PINT-BILL-INVOICE-05"
		faultPayeeName   = "GOBL-PEPPOL-PINT-BILL-INVOICE-06"
	)

	t.Run("customer has at most one identifier besides its legal one (ibr-sr-16)", func(t *testing.T) {
		legal := &org.Identity{Scope: org.IdentityScopeLegal, Code: "53004085616"}
		gln := &org.Identity{Code: "5790000435975"}
		duns := &org.Identity{Code: "123456789"}

		inv := baseInvoice()
		inv.Customer.Identities = []*org.Identity{legal, gln}
		assert.NotContains(t, faults(t, inv), faultCustomerIDs)

		inv.Customer.Identities = []*org.Identity{legal, gln, duns}
		assert.Contains(t, faults(t, inv), faultCustomerIDs)
	})

	t.Run("a missing customer raises no customer faults but its own (IBR-007)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer = nil
		out := faults(t, inv)
		assert.Contains(t, out, faultCustomer)
		assert.NotContains(t, out, faultCustomerIDs)
	})

	t.Run("payee needs a name (ibr-017)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Payment = &bill.PaymentDetails{Payee: &org.Party{Alias: "Factor"}}
		assert.Contains(t, faults(t, inv), faultPayeeName)

		inv.Payment.Payee.Name = "Factor Pty Ltd"
		assert.NotContains(t, faults(t, inv), faultPayeeName)
	})
}

func TestBillNoteRules(t *testing.T) {
	const (
		faultInvoiceNotes = "GOBL-PEPPOL-PINT-BILL-INVOICE-07"
		faultLineNotes    = "GOBL-PEPPOL-PINT-BILL-INVOICE-08"
	)
	note := func(text string) *org.Note { return &org.Note{Text: text} }

	t.Run("one note on the invoice and on each line is fine", func(t *testing.T) {
		inv := baseInvoice()
		inv.Notes = []*org.Note{note("First")}
		inv.Lines = []*bill.Line{{Notes: []*org.Note{note("First")}}}
		out := faults(t, inv)
		assert.NotContains(t, out, faultInvoiceNotes)
		assert.NotContains(t, out, faultLineNotes)
	})

	t.Run("more notes are rejected, not joined (ibr-sr-51, ibr-sr-34)", func(t *testing.T) {
		inv := baseInvoice()
		inv.Notes = []*org.Note{note("First"), note("Second")}
		inv.Lines = []*bill.Line{{Notes: []*org.Note{note("First"), note("Second")}}}
		out := faults(t, inv)
		assert.Contains(t, out, faultInvoiceNotes)
		assert.Contains(t, out, faultLineNotes)
	})
}

func TestBillDueDateRules(t *testing.T) {
	const (
		faultDueDates = "GOBL-PEPPOL-PINT-BILL-INVOICE-09"
	)
	withDueDates := func(dds ...*pay.DueDate) *bill.Invoice {
		inv := baseInvoice()
		inv.Totals = &bill.Totals{Payable: num.MakeAmount(100000, 2)}
		inv.Payment = &bill.PaymentDetails{Terms: &pay.Terms{DueDates: dds}}
		return inv
	}
	date := cal.NewDate(2026, 2, 1)
	percent := func(p int64) *num.Percentage { v := num.MakePercentage(p, 2); return &v }

	t.Run("one due date is fine", func(t *testing.T) {
		inv := withDueDates(&pay.DueDate{Date: date, Percent: percent(100)})
		assert.NotContains(t, faults(t, inv), faultDueDates)
	})

	t.Run("more due dates are rejected", func(t *testing.T) {
		inv := withDueDates(&pay.DueDate{Date: date, Percent: percent(50)}, &pay.DueDate{Date: date, Percent: percent(50)})
		assert.Contains(t, faults(t, inv), faultDueDates)
	})
}

func TestBillExemptionNoteRules(t *testing.T) {
	t.Run("VAT breakdowns outside the scope need no exemption note (BR-O-10 is not in PINT)", func(t *testing.T) {
		inv := scenarioInvoice(l10n.GB.Tax(), bill.InvoiceTypeStandard)
		inv.Currency = currency.GBP
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv, tax.AddonContext(en16931.V2017, pint.V1), tax.RegimeContext(l10n.GB.Tax()))
		if err != nil {
			assert.NotContains(t, err.Error(), "GOBL-EU-EN16931-BILL-INVOICE-08")
		}
	})
}

func TestBillDiscountChargeRules(t *testing.T) {
	const (
		faultCharge     = "GOBL-PEPPOL-PINT-BILL-CHARGE-01"
		faultENDiscount = "GOBL-EU-EN16931-BILL-DISCOUNT-01"
	)
	ctx := []rules.WithContext{tax.AddonContext(pint.V1, en16931.V2017), tax.RegimeContext(l10n.AU.Tax())}
	gst := func() tax.Set {
		return tax.Set{{
			Category: tax.CategoryGST,
			Key:      tax.KeyStandard,
			Percent:  num.NewPercentage(10, 2),
			Ext:      tax.ExtensionsOf(cbc.CodeMap{untdid.ExtKeyTaxCategory: "S"}),
		}}
	}
	errText := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}

	t.Run("GST discounts and charges pass, as PINT takes any tax scheme", func(t *testing.T) {
		d := &bill.Discount{Reason: "Loyalty", Amount: num.MakeAmount(100, 2), Taxes: gst()}
		c := &bill.Charge{Reason: "Freight", Amount: num.MakeAmount(100, 2), Taxes: gst()}
		out := errText(rules.Validate(d, ctx...)) + errText(rules.Validate(c, ctx...))
		for _, code := range []string{faultCharge, faultENDiscount} {
			assert.NotContains(t, out, code)
		}
	})

	t.Run("discounts and charges need taxes (BR-32, aligned-ibrp-037)", func(t *testing.T) {
		d := &bill.Discount{Reason: "Loyalty", Amount: num.MakeAmount(100, 2)}
		c := &bill.Charge{Reason: "Freight", Amount: num.MakeAmount(100, 2)}
		assert.Contains(t, errText(rules.Validate(d, ctx...)), faultENDiscount)
		assert.Contains(t, errText(rules.Validate(c, ctx...)), faultCharge)
	})
}
