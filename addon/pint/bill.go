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
		// PINT has no BR-E-10, BR-O-10 or BR-AE-10; PINT AE replaces it with
		// GOBL-PEPPOL-PINT-BILL-INVOICE-40/41/42 (IBR-167-AE, IBR-168-AE, IBR-169-AE) per line, discount and charge.
		rules.Ignore("GOBL-EU-EN16931-BILL-INVOICE-08"),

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
		// Customer identification
		rules.Field("customer",
			rules.AssertIfPresent("05", "invoice customer must have at most one identity besides its first legal one and its tax ones (ibr-sr-16)",
				is.Func("at most one buyer identifier", partyHasOneIdentification),
			),
		),
		// Payee
		rules.Field("payment",
			rules.Field("payee",
				rules.Field("name",
					rules.Assert("06", "invoice payee name is required (ibr-017)", is.Present),
				),
			),
		),
		// Notes
		rules.Field("notes",
			rules.Assert("07", "invoice can have at most one note (ibr-sr-51)", is.Length(0, 1)),
		),
		rules.Field("lines", rules.Each(
			rules.Field("notes",
				rules.Assert("08", "invoice line can have at most one note (ibr-sr-34)", is.Length(0, 1)),
			),
		)),
		// Due dates
		// Our own limit, not a PINT rule: only the payment due date (IBT-009) is written.
		rules.Field("payment",
			rules.Field("terms",
				rules.Field("due_dates",
					rules.Assert("09", "invoice can have at most one due date (IBT-009)",
						is.Length(0, 1),
					),
				),
			),
		),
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

func partyHasOneIdentification(val any) bool {
	p, ok := val.(*org.Party)
	return ok && p != nil && len(partyIdentifications(p)) <= 1
}

func partyIdentifications(p *org.Party) []*org.Identity {
	legal := partyFirstLegalIdentity(p)
	var ids []*org.Identity
	for _, id := range p.Identities {
		if id != nil && id != legal && id.Scope != org.IdentityScopeTax {
			ids = append(ids, id)
		}
	}
	return ids
}

func partyFirstLegalIdentity(p *org.Party) *org.Identity {
	for _, id := range p.Identities {
		if id != nil && id.Scope == org.IdentityScopeLegal {
			return id
		}
	}
	return nil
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
