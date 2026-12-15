package pint_test

import (
	"testing"

	"github.com/invopop/gobl.peppol/addon/pint"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/au"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func validateAUNZInvoice(inv *bill.Invoice, regime l10n.TaxCountryCode) error {
	inv.Regime = tax.WithRegime(regime)
	return rules.Validate(inv, tax.AddonContext(pint.V1))
}

func assertNoFaults(t *testing.T, err error, faults ...string) {
	t.Helper()
	if err == nil {
		return
	}
	for _, f := range faults {
		assert.NotContains(t, err.Error(), f)
	}
}

func TestBillInvoiceAUNZBuyerReferenceRules(t *testing.T) {
	const fault = "buyer reference or a purchase order reference (ALIGNED-IBRP-003)"

	for _, regime := range []l10n.TaxCountryCode{l10n.AU.Tax(), l10n.NZ.Tax()} {
		t.Run(regime.String()+" without ordering is rejected", func(t *testing.T) {
			err := validateAUNZInvoice(baseInvoice(), regime)
			assert.ErrorContains(t, err, fault)
		})

		t.Run(regime.String()+" with empty ordering is rejected", func(t *testing.T) {
			inv := baseInvoice()
			inv.Ordering = &bill.Ordering{Cost: "1287:65464"}
			err := validateAUNZInvoice(inv, regime)
			assert.ErrorContains(t, err, fault)
		})

		t.Run(regime.String()+" with buyer reference is accepted", func(t *testing.T) {
			inv := baseInvoice()
			inv.Ordering = &bill.Ordering{Code: "PO-2024-0017"}
			err := validateAUNZInvoice(inv, regime)
			assertNoFaults(t, err, fault)
		})

		t.Run(regime.String()+" with purchase order is accepted", func(t *testing.T) {
			inv := baseInvoice()
			inv.Ordering = &bill.Ordering{Purchases: []*org.DocumentRef{{Code: "PO-2024-0017"}}}
			err := validateAUNZInvoice(inv, regime)
			assertNoFaults(t, err, fault)
		})
	}

	t.Run("documents outside AU and NZ are exempt", func(t *testing.T) {
		err := validateAUNZInvoice(baseInvoice(), l10n.SG.Tax())
		assertNoFaults(t, err, fault)
	})
}

func TestBillInvoiceAUNZBusinessNumberRules(t *testing.T) {
	const (
		ibr001 = "(ALIGNED-IBR-001-AUNZ)"
		ibr002 = "(ALIGNED-IBR-002-AUNZ)"
		ibr004 = "(ALIGNED-IBR-004-AUNZ)"
		ibr005 = "(ALIGNED-IBR-005-AUNZ)"

		supplierAULegal  = "invoice supplier in AU must have a legal identity"
		supplierAUScheme = "invoice supplier in AU legal identity must be an ABN"
		supplierNZLegal  = "invoice supplier in NZ must have a legal identity"
		supplierNZScheme = "invoice supplier in NZ legal identity must be an NZBN"
		customerAULegal  = "invoice customer in AU must have a legal identity"
		customerNZLegal  = "invoice customer in NZ must have a legal identity"
	)

	t.Run("AU supplier and customer with ABN pass", func(t *testing.T) {
		inv := baseInvoice()
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assertNoFaults(t, err, ibr001, ibr002, ibr004, ibr005)
	})

	t.Run("AU parties without legal identity fail only the legal identity assertion", func(t *testing.T) {
		inv := baseInvoice()
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assert.ErrorContains(t, err, supplierAULegal)
		assert.ErrorContains(t, err, customerAULegal)
		assertNoFaults(t, err, supplierAUScheme)
	})

	t.Run("AU supplier with a legal identity on another scheme fails the scheme assertion", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Identities = []*org.Identity{{Scope: org.IdentityScopeLegal, Code: "ACN-123"}}
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assert.ErrorContains(t, err, supplierAUScheme)
		assertNoFaults(t, err, supplierAULegal, ibr004)
	})

	t.Run("NZ supplier and customer with NZBN pass", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		inv.Customer = nzParty("Buyer Limited", customerNZBN)
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.NZ.Tax())
		assertNoFaults(t, err, ibr001, ibr002, ibr004, ibr005)
	})

	t.Run("NZ supplier and customer without NZBN fail", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		inv.Supplier.Identities = nil
		inv.Customer = nzParty("Buyer Limited", customerNZBN)
		inv.Customer.Identities = nil
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.NZ.Tax())
		assert.ErrorContains(t, err, supplierNZLegal)
		assert.ErrorContains(t, err, customerNZLegal)
	})

	t.Run("NZ supplier with a legal ABN fails the scheme assertion", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		inv.Supplier.Identities = []*org.Identity{{
			Type:  au.IdentityTypeABN,
			Scope: org.IdentityScopeLegal,
			Code:  supplierABN,
			Ext:   tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: "0151"}),
		}}
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.NZ.Tax())
		assert.ErrorContains(t, err, supplierNZScheme)
		assertNoFaults(t, err, supplierNZLegal)
	})

	t.Run("cross-border AU supplier to NZ customer", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer = nzParty("Buyer Limited", customerNZBN)
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assertNoFaults(t, err, ibr001, ibr002, ibr004, ibr005)

		inv.Customer.Identities = nil
		err = validateAUNZInvoice(inv, l10n.AU.Tax())
		assert.ErrorContains(t, err, ibr005)
		assertNoFaults(t, err, ibr001, ibr004)
	})

	t.Run("party country falls back to the first address", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer.TaxID = nil
		inv.Customer.Addresses = []*org.Address{{Locality: "Auckland", Country: "NZ"}}
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assert.ErrorContains(t, err, ibr005)
	})

	t.Run("customer without country is not checked", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer.TaxID = nil
		normalizeParties(inv)
		err := validateAUNZInvoice(inv, l10n.AU.Tax())
		assertNoFaults(t, err, ibr004, ibr005)
	})

	t.Run("non AU/NZ regime is not checked", func(t *testing.T) {
		inv := baseInvoice()
		err := validateAUNZInvoice(inv, l10n.SG.Tax())
		assertNoFaults(t, err, ibr001, ibr002, ibr004, ibr005)
	})
}

func TestBillInvoiceAUNZRuleCodes(t *testing.T) {
	t.Run("AU parties", func(t *testing.T) {
		err := validateAUNZInvoice(baseInvoice(), l10n.AU.Tax())
		assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-INVOICE-05]")
		assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-INVOICE-06]")
		assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-INVOICE-10]")
	})

	t.Run("NZ parties", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		inv.Supplier.Identities = nil
		inv.Customer = nzParty("Buyer Limited", customerNZBN)
		inv.Customer.Identities = nil
		err := validateAUNZInvoice(inv, l10n.NZ.Tax())
		assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-INVOICE-08]")
		assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-INVOICE-12]")
	})
}

func TestBillChargeAUNZRules(t *testing.T) {
	validate := func(charge *bill.Charge, regime l10n.TaxCountryCode) error {
		return rules.Validate(charge, tax.AddonContext(pint.V1), tax.RegimeContext(regime))
	}

	newCharge := func() *bill.Charge {
		return &bill.Charge{Reason: "Freight", Amount: num.MakeAmount(1000, 2)}
	}

	const fault = "document level charge must have a tax category (ALIGNED-IBRP-037-AUNZ)"

	for _, regime := range []l10n.TaxCountryCode{l10n.AU.Tax(), l10n.NZ.Tax()} {
		t.Run(regime.String()+" charge without taxes is rejected", func(t *testing.T) {
			err := validate(newCharge(), regime)
			assert.ErrorContains(t, err, fault)
			assert.ErrorContains(t, err, "[GOBL-PEPPOL-PINT-BILL-CHARGE-01]")
		})

		t.Run(regime.String()+" charge with taxes is accepted", func(t *testing.T) {
			charge := newCharge()
			charge.Taxes = tax.Set{{Category: "GST", Key: "standard"}}
			err := validate(charge, regime)
			assertNoFaults(t, err, fault)
		})

		t.Run(regime.String()+" informative charge without taxes is accepted", func(t *testing.T) {
			charge := newCharge()
			charge.Informative = true
			err := validate(charge, regime)
			assertNoFaults(t, err, fault)
		})
	}

	t.Run("documents outside AU and NZ are exempt", func(t *testing.T) {
		err := validate(newCharge(), l10n.SG.Tax())
		assertNoFaults(t, err, fault)
	})
}
