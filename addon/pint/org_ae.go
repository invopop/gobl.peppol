package pint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/ae"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	tinScheme          cbc.Code = "0235"
	identitySchemeGTIN cbc.Code = "0160"
)

// Predefined UAE Peppol endpoint codes (PINT AE BIS 1.5.3, IBT-049).
const (
	endpointDeemedSupply     = "9900000097"
	endpointNoPeppolID       = "9900000098"
	endpointNoPeppolIDExport = "9900000099"
)

var identityTypesAE = []cbc.Code{
	ae.IdentityTypeTradeLicense,
	ae.IdentityTypeEmiratesID,
	ae.IdentityTypeCabinetDecision,
}

var emirateCodesAE = []cbc.Code{
	"AUH", "DXB", "SHJ", "UAQ", "FUJ", "AJM", "RAK",
}

// normalizeEndpointsAE gives the supplier its 0235:<TIN> endpoint when it has none,
// and the customer of a deemed supply the predefined endpoint (PINT AE BIS 1.5.3, IBT-049).
// TODO: derive the customer's endpoint from its TRN too.
func normalizeEndpointsAE(inv *bill.Invoice) {
	if inv == nil {
		return
	}
	if p := inv.Supplier; p != nil && len(p.Endpoints) == 0 && len(p.Inboxes) == 0 {
		if tin := supplierTIN(p); tin != "" {
			p.Endpoints = append(p.Endpoints, &org.Endpoint{
				URI: cbc.URI(iso.ActorIDScheme + "::" + tinScheme.String() + ":" + tin.String()),
			})
		}
	}
	if inv.Customer == nil || !ParseAETransactionType(inv.Tax.GetExt(ExtKeyAETransactionType)).DeemedSupply {
		return
	}
	inv.Customer.Endpoints = []*org.Endpoint{
		{URI: cbc.URI(iso.ActorIDScheme + "::" + tinScheme.String() + ":" + endpointDeemedSupply)},
	}
	if len(inv.Customer.Inboxes) == 0 {
		return
	}
	var inboxes []*org.Inbox
	replaced := false
	for _, ib := range inv.Customer.Inboxes {
		if ib == nil {
			continue
		}
		if ib.Key == org.InboxKeyPeppol || ib.Scheme != cbc.CodeEmpty {
			if !replaced {
				ib.Scheme = tinScheme
				ib.Code = endpointDeemedSupply
				inboxes = append(inboxes, ib)
				replaced = true
			}
			continue
		}
		inboxes = append(inboxes, ib)
	}
	inv.Customer.Inboxes = inboxes
}

// normalizeIdentitiesAE gives the supplier its TIN identity when missing, and scopes UAE identities.
func normalizeIdentitiesAE(inv *bill.Invoice) {
	if inv == nil {
		return
	}
	if p := inv.Supplier; p != nil {
		hasTIN := slices.ContainsFunc(p.Identities, func(id *org.Identity) bool {
			return id != nil && (id.Type == ae.IdentityTypeTIN || id.Scope == org.IdentityScopeTax)
		})
		if tin := supplierTIN(p); tin != "" && !hasTIN {
			p.Identities = append(p.Identities, &org.Identity{
				Type:  ae.IdentityTypeTIN,
				Code:  tin,
				Scope: org.IdentityScopeTax,
				Ext:   tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: tinScheme}),
			})
		}
	}
	setIdentityScopes(inv.Supplier, org.IdentityScopeLegal, org.IdentityScopeTax)
	setIdentityScopes(inv.Customer, org.IdentityScopeLegal)
}

// normalizeIdentityAE gives TIN identities their ISO 6523 scheme, so they're written as 0235.
func normalizeIdentityAE(id *org.Identity) {
	if id == nil || id.Type != ae.IdentityTypeTIN || id.Ext.Has(iso.ExtKeySchemeID) {
		return
	}
	id.Ext = id.Ext.Set(iso.ExtKeySchemeID, tinScheme)
}

func normalizeOrgItemAE(it *org.Item) {
	if it == nil {
		return
	}
	switch it.Key {
	case org.ItemKeyGoods:
		it.Ext = it.Ext.SetOneOf(ExtKeyAEItemType, AEItemTypeGoods, AEItemTypeGoodsServices)
	case org.ItemKeyServices:
		it.Ext = it.Ext.SetOneOf(ExtKeyAEItemType, AEItemTypeServices, AEItemTypeGoodsServices)
	}
}

func orgPartyRulesAE() *rules.Set {
	return rules.For(new(org.Party),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAE...)),
			// IBR-183-AE exempts other 1XXXXXXXXX endpoints, but IBR-180-AE still requires a type.
			rules.When(
				is.Func(fmt.Sprintf("has UAE Peppol endpoint other than %s or %s", endpointNoPeppolID, endpointNoPeppolIDExport), partyHasNonPredefinedUAEEndpoint),
				rules.Field("identities", rules.Each(
					rules.When(
						is.Func("legal scope", identityScopeIn(org.IdentityScopeLegal)),
						rules.Assert("01", fmt.Sprintf("party legal identity must be a trade license, Emirates ID, passport or Cabinet Decision with a UAE Peppol endpoint other than %s or %s (IBR-173-AE, IBR-181-AE, IBR-180-AE, IBR-183-AE)", endpointNoPeppolID, endpointNoPeppolIDExport),
							is.Or(org.IdentityKeyIn(org.IdentityKeyPassport), org.IdentityTypeIn(identityTypesAE...)),
						),
					),
				)),
			),
		),
	)
}

func orgAddressRulesAE() *rules.Set {
	return rules.For(new(org.Address),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAE...)),
			rules.When(
				is.Func("UAE address", addressIsAE),
				rules.Field("region",
					rules.Assert("01", fmt.Sprintf("address region must be an emirate code (%s) when the country is AE (IBR-128-AE)", joinCodes(emirateCodesAE)),
						is.Present, is.Matches("^("+strings.Join(cbc.CodeStrings(emirateCodesAE), "|")+")$"),
					),
				),
			),
		),
	)
}

func orgIdentityRulesAE() *rules.Set {
	return rules.For(new(org.Identity),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAE...)),
			rules.When(
				org.IdentityKeyIn(org.IdentityKeyPassport),
				rules.Field("country",
					rules.Assert("01", "passport identity must have the issuing country (IBR-012-AE, IBR-010-AE)", is.Present),
				),
			),
			// IBR-101-AE exempts 9900000098/9900000099, but an identity rule cannot inspect its party's endpoint.
			rules.When(
				org.IdentityTypeIn(ae.IdentityTypeTradeLicense),
				rules.Field("description",
					rules.Assert("02", "trade license identity must have the issuing authority in its description (IBR-172-AE, IBR-101-AE)", is.Present),
				),
			),
		),
	)
}

func orgItemRulesAE() *rules.Set {
	return rules.For(new(org.Item),
		rules.When(
			is.InContext(tax.RegimeIn(regimesAE...)),
			rules.When(
				is.Func("goods or goods and services", itemExtIn(ExtKeyAEItemType, AEItemTypeGoods, AEItemTypeGoodsServices)),
				rules.Field("identities",
					rules.Assert("01", fmt.Sprintf("item of goods, or of goods and services, needs an HS classification identity with key %q (IBR-184-AE, IBR-186-AE)", org.IdentityKeyHSN),
						org.IdentitiesKeyIn(org.IdentityKeyHSN),
					),
				),
			),
			rules.Field("ext",
				rules.Assert("02", fmt.Sprintf("item type (%s) must be %s (BTAE-13)", ExtKeyAEItemType, joinCodes(extensionCodesAE(ExtKeyAEItemType))),
					tax.ExtensionHasValidCode(ExtKeyAEItemType),
				),
			),
		),
	)
}

func partyEndpointID(p *org.Party) (cbc.Code, string) {
	if e := p.Endpoint(iso.ActorIDScheme); e != nil {
		// ISO 6523 URI format: "iso6523-actorid-upis::<scheme>:<code>".
		scheme, code, ok := strings.Cut(strings.TrimPrefix(e.URI.Opaque(), ":"), ":")
		if ok && scheme != "" && code != "" {
			return cbc.Code(scheme), code
		}
	}
	for _, ib := range p.Inboxes {
		if ib == nil {
			continue
		}
		if ib.Scheme != "" {
			return ib.Scheme, ib.Code.String()
		}
	}
	return "", ""
}

func partyHasNonPredefinedUAEEndpoint(val any) bool {
	p, ok := val.(*org.Party)
	if !ok || p == nil {
		return false
	}
	scheme, code := partyEndpointID(p)
	return scheme == tinScheme && code != endpointNoPeppolID && code != endpointNoPeppolIDExport
}

func supplierTIN(p *org.Party) cbc.Code {
	for _, id := range p.Identities {
		if id != nil && id.Type == ae.IdentityTypeTIN {
			return id.Code
		}
	}
	if scheme, code := partyEndpointID(p); scheme == tinScheme {
		return cbc.Code(code)
	}
	if p.TaxID == nil || p.TaxID.Country != l10n.AE.Tax() || len(p.TaxID.Code) < 10 {
		return ""
	}
	return p.TaxID.Code[:10]
}

func addressIsAE(val any) bool {
	a, ok := val.(*org.Address)
	return ok && a != nil && a.Country == l10n.AE.ISO()
}

func setIdentityScopes(p *org.Party, scopes ...cbc.Key) {
	if p == nil {
		return
	}
	taken := make(map[cbc.Key]bool)
	for _, id := range p.Identities {
		if id != nil {
			taken[id.Scope] = true
		}
	}
	for _, id := range p.Identities {
		if id == nil || id.Scope != "" {
			continue
		}
		if scope := identityScopeAE(id); scope.In(scopes...) && !taken[scope] {
			id.Scope = scope
			taken[scope] = true
		}
	}
}

func identityScopeAE(id *org.Identity) cbc.Key {
	if id.Type == ae.IdentityTypeTIN {
		return org.IdentityScopeTax
	}
	if id.Key == org.IdentityKeyPassport || id.Type.In(identityTypesAE...) {
		return org.IdentityScopeLegal
	}
	return ""
}

func identityScopeIn(scopes ...cbc.Key) func(any) bool {
	return func(val any) bool {
		id, ok := val.(*org.Identity)
		return ok && id != nil && id.Scope.In(scopes...)
	}
}

func identitiesScopeIn(scopes ...cbc.Key) func(any) bool {
	match := identityScopeIn(scopes...)
	return func(val any) bool {
		ids, ok := val.([]*org.Identity)
		return ok && slices.ContainsFunc(ids, func(id *org.Identity) bool { return match(id) })
	}
}

func itemExtIn(key cbc.Key, codes ...cbc.Code) func(any) bool {
	return func(val any) bool {
		it, ok := val.(*org.Item)
		return ok && it != nil && it.Ext.Get(key).In(codes...)
	}
}
