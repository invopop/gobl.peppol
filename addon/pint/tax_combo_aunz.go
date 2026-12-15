package pint

import (
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

var taxCategoryCodesAUNZ = []cbc.Code{
	en16931.TaxCategoryExempt,
	en16931.TaxCategoryStandard,
	en16931.TaxCategoryZero,
	en16931.TaxCategoryExport,
	en16931.TaxCategoryOutsideScope,
}

func taxComboAUNZRules() *rules.Set {
	return rules.For(new(tax.Combo),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAUNZ...)),
			rules.Field("ext",
				rules.Assert("02", "tax category code must be an A-NZ UNCL5305 code: E, S, Z, G or O (ALIGNED-IBRP-CL-01-AUNZ)",
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, taxCategoryCodesAUNZ...),
				),
			),
		),
	)
}
