package pint

import (
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	meansCodeCreditTransfer     cbc.Code = "30"
	meansCodeSEPACreditTransfer cbc.Code = "58"
)

func payInstructionsAUNZRules() *rules.Set {
	return rules.For(new(pay.Instructions),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAUNZ...)),
			rules.When(is.Func("payment means is credit transfer", instructionsMeanCreditTransfer),
				rules.Field("credit_transfer",
					rules.Assert("01", "invoice credit transfer instructions must include a payment account identifier (ALIGNED-IBRP-018)", is.Present),
				),
			),
		),
	)
}

func creditTransferAUNZRules() *rules.Set {
	return rules.For(new(pay.CreditTransfer),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAUNZ...)),
			rules.Assert("01", "credit transfer information must include a payment account identifier (ALIGNED-IBRP-016)",
				is.Func("has IBAN or account number", creditTransferHasAccountID),
			),
		),
	)
}

func instructionsMeanCreditTransfer(val any) bool {
	instr, ok := val.(*pay.Instructions)
	if !ok || instr == nil {
		return false
	}

	code := instr.Ext.Get(untdid.ExtKeyPaymentMeans)
	return code == meansCodeCreditTransfer || code == meansCodeSEPACreditTransfer
}

func creditTransferHasAccountID(val any) bool {
	ct, ok := val.(*pay.CreditTransfer)
	if !ok || ct == nil {
		return true
	}

	return ct.IBAN != "" || ct.Number != ""
}
