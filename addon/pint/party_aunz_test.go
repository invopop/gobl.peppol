package pint_test

import (
	"testing"

	"github.com/invopop/gobl.peppol/addon/pint"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/au"
	"github.com/invopop/gobl/regimes/nz"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	supplierABN  = "51824753556"
	customerABN  = "53004085616"
	supplierNZBN = "9429044000004"
	customerNZBN = "9429044000011"
)

func normalizeParties(inv *bill.Invoice) {
	norm.Normalize(inv, tax.AddonContext(pint.V1))
}

func legalIdentity(t *testing.T, party *org.Party) *org.Identity {
	t.Helper()
	for _, id := range party.Identities {
		if id.Scope.Has(org.IdentityScopeLegal) {
			return id
		}
	}
	require.Fail(t, "party has no legal identity")
	return nil
}

func nzParty(name, nzbn string) *org.Party {
	return &org.Party{
		Name:       name,
		TaxID:      &tax.Identity{Country: "NZ", Code: "49091850"},
		Identities: []*org.Identity{{Type: nz.IdentityTypeNZBN, Code: cbc.Code(nzbn)}},
		Endpoints:  validEndpoints(nzbn),
	}
}

func TestPartyBusinessNumberNormalization(t *testing.T) {
	t.Run("ABN derived from the AU tax ID", func(t *testing.T) {
		inv := baseInvoice()
		normalizeParties(inv)

		for _, p := range []*org.Party{inv.Supplier, inv.Customer} {
			id := legalIdentity(t, p)
			assert.Equal(t, au.IdentityTypeABN, id.Type)
			assert.Equal(t, p.TaxID.Code, id.Code)
			assert.Equal(t, "0151", id.Ext.Get(iso.ExtKeySchemeID).String())
		}
	})

	t.Run("ABN identity gets scheme and legal scope", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Identities = []*org.Identity{{Type: au.IdentityTypeABN, Code: supplierABN}}
		normalizeParties(inv)

		require.Len(t, inv.Supplier.Identities, 1)
		id := inv.Supplier.Identities[0]
		assert.Equal(t, org.IdentityScopeLegal, id.Scope)
		assert.Equal(t, "0151", id.Ext.Get(iso.ExtKeySchemeID).String())
	})

	t.Run("identity with scheme 0151 counts as the ABN", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Identities = []*org.Identity{{
			Scope: org.IdentityScopeLegal,
			Code:  supplierABN,
			Ext:   tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: "0151"}),
		}}
		normalizeParties(inv)

		assert.Len(t, inv.Supplier.Identities, 1)
	})

	t.Run("NZBN identity gets scheme and legal scope", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		normalizeParties(inv)

		require.Len(t, inv.Supplier.Identities, 1)
		id := inv.Supplier.Identities[0]
		assert.Equal(t, org.IdentityScopeLegal, id.Scope)
		assert.Equal(t, "0088", id.Ext.Get(iso.ExtKeySchemeID).String())
	})

	t.Run("existing legal identity is kept", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Identities = []*org.Identity{{Scope: org.IdentityScopeLegal, Code: "ACN-123"}}
		normalizeParties(inv)

		require.Len(t, inv.Supplier.Identities, 2)
		assert.Equal(t, cbc.Code("ACN-123"), legalIdentity(t, inv.Supplier).Code)
		abn := inv.Supplier.Identities[1]
		assert.Equal(t, au.IdentityTypeABN, abn.Type)
		assert.Equal(t, cbc.KeyEmpty, abn.Scope)
		assert.Equal(t, "0151", abn.Ext.Get(iso.ExtKeySchemeID).String())
	})

	t.Run("explicit scheme is kept", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.Identities = []*org.Identity{{
			Type: au.IdentityTypeABN,
			Code: supplierABN,
			Ext:  tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: "9999"}),
		}}
		normalizeParties(inv)

		assert.Equal(t, "9999", inv.Supplier.Identities[0].Ext.Get(iso.ExtKeySchemeID).String())
	})

	t.Run("business number matching the party country gets the legal scope", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier = nzParty("Seller Limited", supplierNZBN)
		inv.Supplier.Identities = append([]*org.Identity{{Type: au.IdentityTypeABN, Code: supplierABN}}, inv.Supplier.Identities...)
		normalizeParties(inv)

		assert.Equal(t, nz.IdentityTypeNZBN, legalIdentity(t, inv.Supplier).Type)
	})

	t.Run("non AU/NZ party is untouched", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer.TaxID = &tax.Identity{Country: "SG", Code: "M91234567X"}
		normalizeParties(inv)

		assert.Empty(t, inv.Customer.Identities)
	})
}
