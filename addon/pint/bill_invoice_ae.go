package pint

import (
	"fmt"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/ae"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// beneficiaryIdentityTypesAE are the identity types a free trade zone beneficiary ID can have.
var beneficiaryIdentityTypesAE = []cbc.Code{ae.IdentityTypeTIN, ae.IdentityTypeTRN}

// normalizeInvoiceAE prepares UAE invoices for PINT AE.
func normalizeInvoiceAE(inv *bill.Invoice) {
	if inv == nil {
		return
	}
	if inv.Tax == nil {
		inv.Tax = new(bill.Tax)
	}
	inv.Tax.Ext = inv.Tax.Ext.SetIfEmpty(ExtKeyAETransactionType, "00000000")
	// The rate to AED has at most 6 decimals (IBR-002-AE).
	if inv.Currency != currency.AED {
		if rate := currency.MatchExchangeRate(inv.ExchangeRates, inv.Currency, currency.AED); rate != nil {
			rate.Amount = rate.Amount.RescaleDown(6)
		}
	}
	deemedSupplyEndpointAE(inv)
	supplierTINAE(inv.Supplier)
	setIdentityScopes(inv.Supplier, org.IdentityScopeLegal, org.IdentityScopeTax)
	setIdentityScopes(inv.Customer, org.IdentityScopeLegal)
}

func billInvoiceRulesAE() rules.Def {
	exemptionCodes := joinCodes(extensionCodesAE(ExtKeyAEExemption))
	creditDocTypes := []cbc.Code{docTypeCreditNote, docTypeCreditNoteGoodsServices, docTypeSelfBilledCreditNote}

	return rules.When(
		is.InContext(tax.RegimeIn(regimesAE...)),
		// AE supplier
		rules.Field("supplier",
			rules.Field("addresses",
				rules.Each(
					rules.Field("street",
						rules.Assert("10", "invoice supplier address street is required (IBR-143-AE)", is.Present),
					),
					rules.Field("locality",
						rules.Assert("11", "invoice supplier address city is required (IBR-143-AE)", is.Present),
					),
					rules.Field("region",
						rules.Assert("12", "invoice supplier address region is required (IBR-143-AE)", is.Present),
					),
				),
			),
			// IBR-150-AE only applies with a 0235 endpoint, which every UAE Peppol participant has (UAE PASR).
			rules.Field("identities",
				rules.Assert("13", "invoice supplier legal identity is required (IBR-150-AE)",
					is.Func("has legal scope identity", identitiesScopeIn(org.IdentityScopeLegal)),
				),
			),
			rules.Field("identities", rules.Each(
				rules.When(
					is.Func("tax scope", identityScopeIn(org.IdentityScopeTax)),
					rules.Assert("14", "invoice supplier tax scope identity must be a TIN (IBR-148-AE)",
						org.IdentityTypeIn(ae.IdentityTypeTIN),
					),
				),
			)),
		),

		// AE customer
		rules.Field("customer",
			rules.Field("addresses",
				rules.Each(
					rules.Field("street",
						rules.Assert("15", "invoice customer address street is required (IBR-144-AE)", is.Present),
					),
					rules.Field("locality",
						rules.Assert("16", "invoice customer address city is required (IBR-144-AE)", is.Present),
					),
					rules.Field("region",
						rules.Assert("17", "invoice customer address region is required (IBR-144-AE)", is.Present),
					),
				),
			),
		),

		// AE currency
		rules.Assert("18", "invoice exchange_rates must have a rate from the invoice currency to AED (IBR-159-AE)",
			currency.CanConvertTo(currency.AED),
		),

		// AE VAT point date
		rules.Assert("19", "invoice VAT point date must be before the invoice issue date (IBR-141-AE)",
			is.Func("VAT point date before issue date", pointDateBeforeIssueDate),
		),

		// AE payment
		rules.When(
			is.Not(is.Or(
				bill.InvoiceTypeIn(bill.InvoiceTypeCreditNote),
				is.Func("deemed supply", invoiceTransactionType(func(t AETransactionType) bool { return t.DeemedSupply })),
			)),
			rules.Field("payment",
				rules.Assert("20", "invoice payment details required, except on credit notes and deemed supplies (IBR-191-AE)",
					is.Present,
				),
				rules.Field("instructions",
					rules.Assert("21", "invoice payment instructions required, except on credit notes and deemed supplies (IBR-191-AE)",
						is.Present,
					),
				),
			),
		),
		// The IBR-127-AE test also exempts 261, which its text doesn't name; we follow the test.
		rules.When(
			is.Not(is.Or(
				is.Func(fmt.Sprintf("document type is %s", joinCodes(creditDocTypes)),
					invoiceExtIn(untdid.ExtKeyDocumentType, creditDocTypes...)),
				is.Func("deemed supply", invoiceTransactionType(func(t AETransactionType) bool { return t.DeemedSupply })),
			)),
			rules.When(
				is.Func("amount due is positive", invoiceIsDue),
				rules.Field("payment",
					rules.Field("terms",
						rules.Assert("22", "invoice payment terms are required when the amount due is positive, except on credit notes and deemed supplies (IBR-127-AE)",
							is.Present,
						),
						rules.Field("due_dates",
							rules.Assert("23", "invoice payment due date is required when the amount due is positive, except on credit notes and deemed supplies (IBR-127-AE)",
								is.Present,
							),
						),
					),
				),
			),
		),

		// AE document types
		rules.When(
			is.Not(is.Func("document type is invoice outside scope or credit note related to goods and services",
				invoiceExtIn(untdid.ExtKeyDocumentType, docTypeInvoiceOutsideScope, docTypeCreditNoteGoodsServices))),
			rules.Field("supplier",
				rules.Assert("24", "invoice supplier tax ID code is required, except on outside scope documents (IBR-134-AE)",
					org.PartyHasTaxIDCode(),
				),
			),
		),

		// AE outside scope documents
		rules.When(
			is.Func("document type is invoice outside scope or credit note related to goods and services",
				invoiceExtIn(untdid.ExtKeyDocumentType, docTypeInvoiceOutsideScope, docTypeCreditNoteGoodsServices)),
			rules.Field("customer",
				rules.Field("identities",
					rules.Assert("25", "invoice customer legal identity is required on outside scope documents or credit notes related to goods and services (IBR-136-AE)",
						is.Func("has legal scope identity", identitiesScopeIn(org.IdentityScopeLegal)),
					),
				),
			),
		),

		// AE credit notes
		// Credit notes must not specify a value date (IBR-124-AE).
		rules.When(
			bill.InvoiceTypeIn(bill.InvoiceTypeCreditNote),
			rules.Field("value_date",
				rules.Assert("26", "invoice VAT point date must not be set on credit notes (IBR-124-AE)",
					is.Not(is.Present),
				),
			),
		),
		// Our own limit, not a PINT rule: BTAE-03 is cac:DiscrepancyResponse, which UBL only has on credit notes.
		rules.When(
			is.Not(bill.InvoiceTypeIn(bill.InvoiceTypeCreditNote)),
			rules.Field("tax",
				rules.Field("ext",
					rules.Assert("27", fmt.Sprintf("invoice credit note reason (%s) must only be set on credit notes (BTAE-03)", ExtKeyAECreditNoteReason),
						tax.ExtensionsExclude(ExtKeyAECreditNoteReason),
					),
				),
			),
		),
		// IBR-158-AE names only 381, but the IBR-055-AE test also fails 81 without a reason.
		rules.When(
			is.Func("document type is credit note or credit note related to goods and services",
				invoiceExtIn(untdid.ExtKeyDocumentType, docTypeCreditNote, docTypeCreditNoteGoodsServices)),
			rules.Field("tax",
				rules.Field("ext",
					rules.Assert("28", fmt.Sprintf("invoice credit note reason is required in %s (IBR-158-AE)", ExtKeyAECreditNoteReason),
						tax.ExtensionsRequire(ExtKeyAECreditNoteReason),
					),
				),
			),
			rules.When(
				is.Func("volume discount", invoiceExtIn(ExtKeyAECreditNoteReason, AECreditNoteReasonVolumeDiscount)),
				rules.Field("preceding",
					rules.Assert("29", "invoice preceding reference must not be set on volume discount credit notes (IBR-055-AE)",
						is.Not(is.Present),
					),
				),
			),
			rules.When(
				is.Not(is.Func("volume discount", invoiceExtIn(ExtKeyAECreditNoteReason, AECreditNoteReasonVolumeDiscount))),
				rules.Field("preceding",
					rules.Assert("30", "invoice preceding reference is required on credit notes, except for volume discounts (IBR-055-AE)",
						is.Present,
					),
				),
			),
		),

		// AE transaction type
		rules.When(
			is.Func("margin scheme", invoiceTransactionType(func(t AETransactionType) bool { return t.MarginScheme })),
			rules.Field("lines", rules.Each(
				rules.Field("taxes", rules.Each(
					rules.Field("ext",
						rules.Assert("31", "invoice margin scheme lines must be exempt without a UAE exemption reason (IBR-116-AE)",
							is.AllOf(
								tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
								tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, en16931.TaxCategoryExempt),
								tax.ExtensionsExclude(ExtKeyAEExemption),
							),
						),
					),
				)),
			)),
			// Discounts and charges need a VAT category (BR-32, BR-37), and it can't be N (IBR-114-AE, IBR-115-AE).
			rules.Field("discounts",
				rules.Assert("32", "invoice margin scheme cannot have discounts (IBR-116-AE)", is.Empty),
			),
			rules.Field("charges",
				rules.Assert("33", "invoice margin scheme cannot have charges (IBR-116-AE)", is.Empty),
			),
		),
		// IBR-134-AE already requires the TRN elsewhere, so IBR-177-AE is only checked on 480 and 81.
		rules.When(
			is.Func("document type is invoice outside scope or credit note related to goods and services",
				invoiceExtIn(untdid.ExtKeyDocumentType, docTypeInvoiceOutsideScope, docTypeCreditNoteGoodsServices)),
			rules.Field("supplier",
				rules.When(
					is.Not(org.PartyHasTaxIDCode()),
					rules.Field("identities",
						rules.Assert("34", "invoice supplier TRN or TIN is required on outside scope documents or credit notes related to goods and services (IBR-177-AE)",
							is.Func("has tax scope identity", identitiesScopeIn(org.IdentityScopeTax)),
						),
					),
				),
			),
		),

		// AE reverse charge
		rules.When(
			is.Func("has reverse charge lines", invoiceHasReverseChargeLine),
			rules.Field("customer",
				rules.When(
					is.Not(org.PartyHasTaxIDCode()),
					rules.Field("identities",
						rules.Assert("35", "invoice customer tax registration is required with reverse charge (IBR-103-AE)",
							is.Func("has tax scope identity", identitiesScopeIn(org.IdentityScopeTax)),
						),
					),
				),
			),
		),

		// AE tax extensions and document type list
		rules.Field("tax",
			rules.Field("point",
				rules.Assert("36", "invoice tax point must not be set, as PINT AE uses its element for the billing frequency (IBR-005-AE)",
					is.Not(is.Present),
				),
			),
			rules.Field("ext",
				rules.Assert("37", fmt.Sprintf("invoice document type must be %s (ibr-cl-01)", joinCodes(docTypesAE)),
					tax.ExtensionsHasCodes(untdid.ExtKeyDocumentType, docTypesAE...),
				),
				rules.Assert("38", fmt.Sprintf("invoice transaction type (%s) must be an 8-digit binary string (IBR-154-AE)", ExtKeyAETransactionType),
					tax.ExtensionHasValidCode(ExtKeyAETransactionType),
				),
				rules.Assert("39", fmt.Sprintf("invoice credit note reason (%s) must be from the Reasons for credit note code list (IBR-001-AE)", ExtKeyAECreditNoteReason),
					tax.ExtensionHasValidCode(ExtKeyAECreditNoteReason),
				),
			),
		),

		// AE exempt VAT reason (not applicable to margin scheme invoices, whose exempt lines export as category N)
		rules.When(
			is.Not(is.Func("margin scheme", invoiceTransactionType(func(t AETransactionType) bool { return t.MarginScheme }))),
			rules.Field("lines", rules.Each(
				rules.Field("taxes", rules.Each(
					rules.Field("ext",
						rules.When(
							is.AllOf(
								tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
								tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, en16931.TaxCategoryExempt),
							),
							rules.Assert("40", fmt.Sprintf("exempt VAT line needs a %s reason: %s (IBR-167-AE, IBR-168-AE, IBR-169-AE)", ExtKeyAEExemption, exemptionCodes),
								tax.ExtensionsRequire(ExtKeyAEExemption),
							),
						),
					),
				)),
			)),
			rules.Field("discounts", rules.Each(
				rules.Field("taxes", rules.Each(
					rules.Field("ext",
						rules.When(
							is.AllOf(
								tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
								tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, en16931.TaxCategoryExempt),
							),
							rules.Assert("41", fmt.Sprintf("exempt VAT discount needs a %s reason: %s (IBR-167-AE, IBR-168-AE, IBR-169-AE)", ExtKeyAEExemption, exemptionCodes),
								tax.ExtensionsRequire(ExtKeyAEExemption),
							),
						),
					),
				)),
			)),
			rules.Field("charges", rules.Each(
				rules.Field("taxes", rules.Each(
					rules.Field("ext",
						rules.When(
							is.AllOf(
								tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
								tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, en16931.TaxCategoryExempt),
							),
							rules.Assert("42", fmt.Sprintf("exempt VAT charge needs a %s reason: %s (IBR-167-AE, IBR-168-AE, IBR-169-AE)", ExtKeyAEExemption, exemptionCodes),
								tax.ExtensionsRequire(ExtKeyAEExemption),
							),
						),
					),
				)),
			)),
		),

		// TRN identities are only for the beneficiary and principal; a party's own TRN is its tax ID.
		rules.Field("supplier",
			rules.Field("identities", rules.Each(
				rules.Assert("43", fmt.Sprintf("supplier identity can't be of type %s: the supplier's TRN goes in supplier.tax_id", ae.IdentityTypeTRN),
					is.Not(org.IdentityTypeIn(ae.IdentityTypeTRN)),
				),
			)),
		),
		rules.Field("customer",
			rules.Field("identities", rules.Each(
				rules.Assert("44", fmt.Sprintf("customer identity can't be of type %s: the customer's TRN goes in customer.tax_id", ae.IdentityTypeTRN),
					is.Not(org.IdentityTypeIn(ae.IdentityTypeTRN)),
				),
			)),
		),
		rules.Field("ordering",
			rules.Field("buyer",
				rules.Field("identities", rules.Each(
					rules.Assert("45", fmt.Sprintf("beneficiary ID in ordering.buyer.identities must be of type %s (BTAE-01)", joinCodes(beneficiaryIdentityTypesAE)),
						org.IdentityTypeIn(beneficiaryIdentityTypesAE...),
					),
				)),
			),
			rules.Field("seller",
				rules.Field("identities", rules.Each(
					rules.Assert("46", fmt.Sprintf("principal ID in ordering.seller.identities must be of type %s (BTAE-14)", ae.IdentityTypeTRN),
						org.IdentityTypeIn(ae.IdentityTypeTRN),
					),
				)),
			),
		),
		rules.Field("delivery",
			rules.Field("receiver",
				rules.Field("identities", rules.Each(
					rules.Assert("47", fmt.Sprintf("delivery receiver identity can't be of type %s: the receiver's TRN goes in delivery.receiver.tax_id", ae.IdentityTypeTRN),
						is.Not(org.IdentityTypeIn(ae.IdentityTypeTRN)),
					),
				)),
			),
		),
		rules.Field("payment",
			rules.Field("payee",
				rules.Field("identities", rules.Each(
					rules.Assert("48", fmt.Sprintf("payment.payee identity can't be of type %s", ae.IdentityTypeTRN),
						is.Not(org.IdentityTypeIn(ae.IdentityTypeTRN)),
					),
				)),
			),
		),
	)
}

func invoiceExtIn(key cbc.Key, codes ...cbc.Code) func(any) bool {
	return func(val any) bool {
		inv, ok := val.(*bill.Invoice)
		return ok && inv != nil && inv.Tax.GetExt(key).In(codes...)
	}
}

func invoiceHasReverseChargeLine(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil {
		return false
	}
	for _, l := range inv.Lines {
		if lineHasReverseChargeVAT(l) {
			return true
		}
	}
	return false
}

func pointDateBeforeIssueDate(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil {
		return false
	}
	if inv.ValueDate == nil {
		return true
	}
	return inv.IssueDate.DaysSince(inv.ValueDate.Date) > 0
}

func invoiceIsDue(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil || inv.Totals == nil {
		return false
	}
	if inv.Totals.Due != nil {
		return inv.Totals.Due.IsPositive()
	}
	return inv.Totals.Payable.IsPositive()
}
