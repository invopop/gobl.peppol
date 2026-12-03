package pint

import (
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
)

func billInvoiceRules() *rules.Set {
	return rules.For(new(bill.Invoice),
		// PINT has no BR-E-10, BR-O-10 or BR-AE-10.
		rules.Ignore("GOBL-EU-EN16931-BILL-INVOICE-08"),
		// PINT has no BR-CO-25 (payment due date or terms when an amount is due).
		rules.Ignore(
			"GOBL-EU-EN16931-BILL-INVOICE-06",
			"GOBL-EU-EN16931-BILL-INVOICE-07",
			"GOBL-EU-EN16931-PAY-TERMS-01",
		),

		// Supplier and customer
		rules.Field("supplier",
			rules.When(
				is.Not(org.PartyHasTaxIDCode()),
				rules.Field("identities",
					rules.Assert("01", "invoice supplier must have a tax ID or identity (IBR-CO-26)", is.Present),
				),
			),
			rules.Field("endpoints",
				rules.Assert("02", "invoice supplier electronic address is required (IBR-081)", is.Present),
			),
		),
		rules.Field("customer",
			rules.Assert("03", "invoice customer is required (IBR-007)", is.Present),
			rules.Field("endpoints",
				rules.Assert("04", "invoice customer electronic address is required (IBR-080)", is.Present),
			),
		),
		// Payee
		rules.Field("payment",
			rules.Field("payee",
				rules.Field("name",
					rules.Assert("05", "invoice payment payee name is required (ibr-017)", is.Present),
				),
			),
		),
		// Notes
		rules.Field("notes",
			rules.Assert("06", "invoice can have at most one note (ibr-sr-51)", is.Length(0, 1)),
		),
		rules.Field("lines", rules.Each(
			rules.Field("notes",
				rules.Assert("07", "invoice line can have at most one note (ibr-sr-34)", is.Length(0, 1)),
			),
		)),
		billInvoiceRulesAE(),
	)
}

func billChargeRules() *rules.Set {
	return rules.For(new(bill.Charge),
		rules.Field("taxes",
			rules.Assert("01", "charge taxes are required (aligned-ibrp-037)", is.Present),
		),
	)
}

// joinCodes formats codes as "A, B or C" for rule messages.
func joinCodes(codes []cbc.Code) string {
	switch len(codes) {
	case 0:
		return ""
	case 1:
		return codes[0].String()
	default:
		s := cbc.CodeStrings(codes)
		return strings.Join(s[:len(s)-1], ", ") + " or " + s[len(s)-1]
	}
}
