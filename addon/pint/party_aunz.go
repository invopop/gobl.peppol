package pint

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/au"
	"github.com/invopop/gobl/regimes/nz"
	"github.com/invopop/gobl/rules/is"
)

const (
	schemeIDABN  cbc.Code = "0151"
	schemeIDNZBN cbc.Code = "0088"
)

func normalizeInvoiceParties(inv *bill.Invoice) {
	for _, party := range []*org.Party{inv.Supplier, inv.Customer} {
		switch partyCountry(party) {
		case l10n.AU:
			normalizeAUParty(party)
		case l10n.NZ:
			normalizeNZParty(party)
		}
	}
}

func normalizeAUParty(party *org.Party) {
	ensureABNFromTaxID(party)
	setIdentityScheme(party, au.IdentityTypeABN, schemeIDABN)
	assignLegalScope(party, au.IdentityTypeABN)
}

func normalizeNZParty(party *org.Party) {
	setIdentityScheme(party, nz.IdentityTypeNZBN, schemeIDNZBN)
	assignLegalScope(party, nz.IdentityTypeNZBN)
}

func ensureABNFromTaxID(party *org.Party) {
	if party.TaxID == nil || party.TaxID.Country != l10n.AU.Tax() || party.TaxID.Code == cbc.CodeEmpty {
		return
	}

	for _, id := range party.Identities {
		if id.Type == au.IdentityTypeABN || id.Ext.Get(iso.ExtKeySchemeID) == schemeIDABN {
			return
		}
	}

	party.Identities = append(party.Identities, &org.Identity{
		Type: au.IdentityTypeABN,
		Code: party.TaxID.Code,
	})
}

func setIdentityScheme(party *org.Party, idType cbc.Code, scheme cbc.Code) {
	for _, id := range party.Identities {
		if id.Type == idType && id.Ext.Get(iso.ExtKeySchemeID) == cbc.CodeEmpty {
			id.Ext = id.Ext.Set(iso.ExtKeySchemeID, scheme)
		}
	}
}

func assignLegalScope(party *org.Party, idType cbc.Code) {
	if legalIdentity(party.Identities) != nil {
		return
	}

	for _, id := range party.Identities {
		if id.Type == idType && id.Scope == cbc.KeyEmpty {
			id.Scope = org.IdentityScopeLegal
			return
		}
	}
}

func legalIdentity(identities []*org.Identity) *org.Identity {
	for _, id := range identities {
		if id != nil && id.Scope.Has(org.IdentityScopeLegal) {
			return id
		}
	}

	return nil
}

func partyCountry(party *org.Party) l10n.Code {
	if party == nil {
		return l10n.CodeEmpty
	}

	if party.TaxID != nil && party.TaxID.Code != cbc.CodeEmpty {
		return l10n.Code(party.TaxID.Country)
	}

	if len(party.Addresses) > 0 && party.Addresses[0] != nil {
		return l10n.Code(party.Addresses[0].Country)
	}

	return l10n.CodeEmpty
}

var partyInAU = is.Func("party in AU", func(val any) bool {
	party, ok := val.(*org.Party)
	return ok && partyCountry(party) == l10n.AU
})

var partyInNZ = is.Func("party in NZ", func(val any) bool {
	party, ok := val.(*org.Party)
	return ok && partyCountry(party) == l10n.NZ
})

var hasLegalIdentity = is.Func("has legal identity", func(val any) bool {
	identities, ok := val.([]*org.Identity)
	return ok && legalIdentity(identities) != nil
})

func legalIdentityHasScheme(scheme cbc.Code) is.FuncTest {
	return is.Func("legal identity has scheme "+scheme.String(), func(val any) bool {
		identities, ok := val.([]*org.Identity)
		if !ok {
			return false
		}

		id := legalIdentity(identities)
		return id == nil || id.Ext.Get(iso.ExtKeySchemeID) == scheme
	})
}
