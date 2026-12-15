package pint

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

func billInvoiceAUNZRules() *rules.Set {
	return rules.For(new(bill.Invoice),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAUNZ...)),
			rules.Field("ordering",
				rules.Assert("05", "invoice must have a buyer reference or a purchase order reference (ALIGNED-IBRP-003)",
					is.Present,
					is.Expr(`string(Code) != "" || len(Purchases) > 0`),
				),
			),
			rules.Field("supplier",
				rules.When(partyInAU,
					rules.Field("identities",
						rules.Assert("06", "invoice supplier in AU must have a legal identity (ALIGNED-IBR-001-AUNZ)",
							hasLegalIdentity,
						),
						rules.Assert("07", "invoice supplier in AU legal identity must be an ABN with iso-scheme-id 0151 (ALIGNED-IBR-001-AUNZ)",
							legalIdentityHasScheme(schemeIDABN),
						),
					),
				),
				rules.When(partyInNZ,
					rules.Field("identities",
						rules.Assert("08", "invoice supplier in NZ must have a legal identity (ALIGNED-IBR-002-AUNZ)",
							hasLegalIdentity,
						),
						rules.Assert("09", "invoice supplier in NZ legal identity must be an NZBN with iso-scheme-id 0088 (ALIGNED-IBR-002-AUNZ)",
							legalIdentityHasScheme(schemeIDNZBN),
						),
					),
				),
			),
			rules.Field("customer",
				rules.When(partyInAU,
					rules.Field("identities",
						rules.Assert("10", "invoice customer in AU must have a legal identity (ALIGNED-IBR-004-AUNZ)",
							hasLegalIdentity,
						),
						rules.Assert("11", "invoice customer in AU legal identity must be an ABN with iso-scheme-id 0151 (ALIGNED-IBR-004-AUNZ)",
							legalIdentityHasScheme(schemeIDABN),
						),
					),
				),
				rules.When(partyInNZ,
					rules.Field("identities",
						rules.Assert("12", "invoice customer in NZ must have a legal identity (ALIGNED-IBR-005-AUNZ)",
							hasLegalIdentity,
						),
						rules.Assert("13", "invoice customer in NZ legal identity must be an NZBN with iso-scheme-id 0088 (ALIGNED-IBR-005-AUNZ)",
							legalIdentityHasScheme(schemeIDNZBN),
						),
					),
				),
			),
		),
	)
}

func billChargeAUNZRules() *rules.Set {
	return rules.For(new(bill.Charge),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAUNZ...)),
			rules.When(is.Expr("!Informative"),
				rules.Field("taxes",
					rules.Assert("01", "document level charge must have a tax category (ALIGNED-IBRP-037-AUNZ)", is.Present),
				),
			),
		),
	)
}
