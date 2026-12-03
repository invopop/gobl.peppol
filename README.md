# GOBL ➡️ Peppol

Peppol BIS and PINT support for [GOBL](https://github.com/invopop/gobl): the tax addons
plus the UBL and CII formats built on [`gobl.ubl`](https://github.com/invopop/gobl.ubl)'s
and [`gobl.cii`](https://github.com/invopop/gobl.cii)'s base import and export.

Released under the Apache 2.0 [LICENSE](https://github.com/invopop/gobl.peppol/blob/main/LICENSE), Copyright 2026 [Invopop S.L.](https://invopop.com).

[![Lint](https://github.com/invopop/gobl.peppol/actions/workflows/lint.yaml/badge.svg)](https://github.com/invopop/gobl.peppol/actions/workflows/lint.yaml)
[![Test Go](https://github.com/invopop/gobl.peppol/actions/workflows/test.yaml/badge.svg)](https://github.com/invopop/gobl.peppol/actions/workflows/test.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/invopop/gobl.peppol)](https://goreportcard.com/report/github.com/invopop/gobl.peppol)
[![codecov](https://codecov.io/gh/invopop/gobl.peppol/graph/badge.svg)](https://codecov.io/gh/invopop/gobl.peppol)
[![GoDoc](https://godoc.org/github.com/invopop/gobl.peppol?status.svg)](https://godoc.org/github.com/invopop/gobl.peppol)
![Latest Tag](https://img.shields.io/github/v/tag/invopop/gobl.peppol)

This module implements the Peppol billing models as a set of GOBL tax addons:

- **BIS** (`peppol-bis-v3`) — the [Peppol BIS Billing 3.0](https://docs.peppol.eu/poacc/billing/3.0/)
  profile, layering the Peppol business rules (`PEPPOL-EN16931-*`) on top of
  EN 16931. Rules already guaranteed by EN 16931 or GOBL's calculation engine
  are not duplicated; country-specific CIUS rules belong in dedicated
  jurisdiction addons.
- **PINT** (`peppol-pint-v1`) — the [Peppol International (PINT)](https://docs.peppol.eu/poac/pint/)
  billing model. It builds on EN 16931 but recognises indirect tax schemes
  beyond VAT (such as GST). Jurisdiction-specific rules are applied according
  to the document's tax regime: Australian (`AU`) and New Zealand (`NZ`)
  documents are also validated against the
  [PINT A-NZ](https://docs.peppol.eu/poac/aunz/pint-aunz/bis/) rules, and UAE
  (`AE`) documents against the
  [PINT AE](https://docs.peppol.eu/poac/ae/v1.0.5/pint-ae/) rules.

A document must declare the addon that applies to it.

## Usage

Import the aggregator package for its side effects to register every addon:

```go
import _ "github.com/invopop/gobl.peppol/addon"
```

Or import an individual addon directly:

```go
import _ "github.com/invopop/gobl.peppol/addon/pint"
```

Then declare the addon on the document:

```yaml
$regime: "AU"
$addons:
  - "peppol-pint-v1"
```

See the [`examples`](./examples) directory for complete invoices.

### PINT

These apply to every PINT document, A-NZ and UAE included:

- The supplier and customer need an electronic address (`endpoints`). An email
  inbox can stay on the party, but isn't written when it has an endpoint.
- One note on the document and one per line at most.
- Only the first payment due date (IBT-009) is written, without its amount, so a
  partial due date is written as if it were for the whole amount. On credit
  notes it goes inside the payment means, so it's only written when there are
  payment instructions.
- Party identities other than the first legal one and the tax ones are written
  with their type as the ISO 6523 scheme, which PINT rejects unless it's a
  real one. Give them an `iso-scheme-id` extension, or leave the type out.

### PINT AE

UAE documents are modelled as usual in GOBL, plus:

- **Transaction type** (BTAE-02): `peppol-pint-ae-transaction-type`, 8 flags
  of 0 or 1 in this order: free trade zone, deemed supply, margin scheme,
  summary, continuous supply, disclosed agent, e-commerce, export. It's
  `00000000` when not set. In Go, build it with
  `pint.AETransactionType{FreeTradeZone: true}.Code()`.
- **Supplier**: a trade licence (`TL`, with its issuing authority as the
  `description`), Emirates ID (`EID`), Cabinet Decision (`CD`) or `passport`
  (with its `country`) as legal identity. Its `TIN` identity and `0235:<TIN>`
  endpoint are filled in from the TRN when missing; a VAT tax group member
  must give its own TIN.
- **Addresses**: UAE addresses need the emirate code as `region`: `AUH`,
  `DXB`, `SHJ`, `UAQ`, `FUJ`, `AJM` or `RAK`.
- **Items**: every item needs a `description`. The item type
  (`peppol-pint-ae-item-type`) follows the item `key`, `goods` or
  `services`; set `B` for both by hand. `G` and `B` items need an HS code as
  an identity with `key: "hsn"`.
- **Exempt supplies**: the `exempt` VAT key with a `peppol-pint-ae-exemption`
  reason, `DL8.46.1` to `DL8.46.4`. Invoices and credit notes whose lines are
  all exempt or outside the scope of VAT get the type code 480 or 81.
- **Reverse charge**: the `reverse-charge` VAT key, with the item's
  `peppol-pint-ae-goods-type` and a GTIN identity (`key: "gtin"`), and the
  customer's TRN.
- **Margin scheme**: flag 3 of the transaction type, with the `exempt` VAT
  key and no exemption reason on every line, and no discounts or charges. No
  statement is added; write one as a note if you need it.
- **Credit notes**: the reason in `peppol-pint-ae-credit-note-reason`. A
  volume discount (`VD`) has no `preceding` invoice, so it can't be made with
  `gobl correct`.
- **Free trade zone and disclosed agent**: the beneficiary ID in
  `ordering.buyer.identities` (type `TIN` or `TRN`) and the principal's TRN in
  `ordering.seller.identities` (type `TRN`). A party's own TRN always goes in
  its `tax_id`; the `TRN` type is only for these two.
- **Predefined endpoints**: a deemed supply's customer endpoint is set to
  `0235:9900000097`. Use `0235:9900000098` for a buyer without a Peppol ID,
  or `0235:9900000099` on exports.
- **Tax point**: don't set `tax.point`, as PINT AE uses its element for the
  billing frequency.

#### Extensions

These are only used on UAE (`AE`) documents:

| Key | On | Description |
| --- | --- | --- |
| `peppol-pint-ae-transaction-type` | `tax` | Transaction type (BTAE-02), 8 binary flags. |
| `peppol-pint-ae-credit-note-reason` | `tax` | Credit note reason (BTAE-03): `DL8.61.1.A` to `DL8.61.1.E`, or `VD`. Only written on credit notes. |
| `peppol-pint-ae-exemption` | tax combo | VAT exemption reason (UAE VAT Decree-Law, Article 46): `DL8.46.1` to `DL8.46.4`. |
| `peppol-pint-ae-goods-type` | item | Reverse charge goods or services type (BTAE-09, Article 48). |
| `peppol-pint-ae-item-type` | item | Item type (BTAE-13): `G`, `S` or `B`. |

#### Examples

| Case | Example |
| --- | --- |
| Standard invoice with goods, services and both | [`invoice-ae.yaml`](./examples/invoice-ae.yaml) |
| Exempt supply (type 480) | [`invoice-ae-exempt.yaml`](./examples/invoice-ae-exempt.yaml) |
| Credit note | [`credit-note-ae.yaml`](./examples/credit-note-ae.yaml) |
| Reverse charge | [`invoice-ae-reverse-charge.yaml`](./examples/invoice-ae-reverse-charge.yaml) |
| Margin scheme | [`invoice-ae-margin-scheme.yaml`](./examples/invoice-ae-margin-scheme.yaml) |
| Export in USD | [`invoice-ae-export.yaml`](./examples/invoice-ae-export.yaml) |
| Free trade zone | [`invoice-ae-free-trade-zone.yaml`](./examples/invoice-ae-free-trade-zone.yaml) |
| Disclosed agent | [`invoice-ae-disclosed-agent.yaml`](./examples/invoice-ae-disclosed-agent.yaml) |

## Layout

- `addon/` — the GOBL addons (`addon/bis` and `addon/pint`): extensions,
  normalizers, scenarios and validation rules that register into GOBL on
  import. These packages are kept dependency-light so importing them never
  pulls in conversion tooling.
- `ubl/` — the Peppol BIS and PINT UBL formats, registered with `gobl.ubl` and
  GOBL's `convert` register.
- `cii/` — the Peppol BIS CII format, registered with `gobl.cii` and GOBL's
  `convert` register.
- `examples/` — sample GOBL documents and their golden calculated envelopes
  under `examples/out/`, verified with GOBL's `pkg/examples` helpers.

## Conversion

Blank-import the `ubl` package to register the Peppol formats with both `gobl.ubl`
and GOBL's central [`convert`](https://github.com/invopop/gobl/tree/main/convert)
register, then convert through either:

```go
import (
	"github.com/invopop/gobl/convert"
	_ "github.com/invopop/gobl.peppol/ubl"
)

out, err := convert.Export(env, "ubl+peppol+pint+aunz-v1")   // GOBL -> UBL
env, err := convert.Import(data)                             // UBL -> GOBL
```

The format is picked from the document's `CustomizationID` and `ProfileID` on
import, and the exported XML carries them back:

| Format | Key | CustomizationID (`ibt-024`) | ProfileID (`ibt-023`) |
| --- | --- | --- | --- |
| `FormatBIS` | `ubl+peppol+bis-v3` | `urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0` | `urn:fdc:peppol.eu:2017:poacc:billing:01:1.0` |
| `FormatPINT` | `ubl+peppol+pint-v1` | `urn:peppol:pint:billing-1` | `urn:peppol:bis:billing` |
| `FormatAUNZ` | `ubl+peppol+pint+aunz-v1` | `urn:peppol:pint:billing-1@aunz-1` | `urn:peppol:bis:billing` |
| `FormatAE` | `ubl+peppol+pint+ae-v1` | `urn:peppol:pint:billing-1@ae-1` | `urn:peppol:bis:billing` |

`FormatBIS` writes self-billed invoices with `SpecificationBISSelfBilling`
(Peppol BIS Self-Billing 3.0) and statuses (`bill.Status`) as Peppol Invoice
Response 3 application responses with `SpecificationBISInvoiceResponse`,
mapping the status events, reasons and actions to the UNCL4343,
OPStatusReason and OPStatusAction codes and back. It joins the notes into one,
as Peppol BIS allows a single note.

`FormatAUNZ` writes self-billed invoices (those tagged `self-billed`) with its
`SpecificationAUNZSelfBilling` instead: `urn:peppol:pint:selfbilling-1@aunz-1`
and `urn:peppol:bis:selfbilling`. Documents carrying either are imported with
`FormatAUNZ`. `FormatAE` does the same with `SpecificationAESelfBilling`
(`urn:peppol:pint:selfbilling-1@ae-1`).

Each one's Peppol document type identifier is
`urn:oasis:names:specification:ubl:schema:xsd:Invoice-2::Invoice##<CustomizationID>::2.1`,
with `CreditNote-2::CreditNote` replacing `Invoice-2::Invoice` for credit notes.
The A-NZ and AE formats also claim the wildcard customizations the SMP registrations
are made under, and `FormatPINT` is the jurisdiction-neutral base: it takes any
other `urn:peppol:pint:billing-1@…` specialization and validates it against the
base PINT rule set.

To hold a format directly, use `gobl.ubl` itself:

```go
import (
	peppolubl "github.com/invopop/gobl.peppol/ubl"
	ubl "github.com/invopop/gobl.ubl"
)

doc, err := ubl.ExportInvoice(env, ubl.WithFormat(peppolubl.FormatAUNZ))
data, err := ubl.Encode(doc)
```

### CII

Peppol BIS Billing 3.0 also allows the UN/CEFACT CII syntax. Blank-import the
`cii` package to register it:

```go
import (
	"github.com/invopop/gobl/convert"
	_ "github.com/invopop/gobl.peppol/cii"
)

out, err := convert.Export(env, "cii+peppol+bis-v3")   // GOBL -> CII
```

| Format | Key | GuidelineID (`BT-24`) | BusinessProcess (`BT-23`) |
| --- | --- | --- | --- |
| `FormatBIS` | `cii+peppol+bis-v3` | `urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0` | `urn:fdc:peppol.eu:2017:poacc:billing:01:1.0` |

Like its UBL counterpart, it joins the notes into one. PINT, self-billing and
the Invoice Response are UBL only. phive carries no Peppol CII rule set, so
CII documents are validated against the EN 16931 CII one.

## Validation

Converted documents are checked against the Peppol BIS and PINT schematrons. The
schematron is XSLT 2.0, so validation runs in a [phive](https://github.com/phax/phive)
rule engine fronted by a [phorm](https://github.com/invopop/phorm) HTTP service
rather than in-process. Each format and specification carries the VESIDs of its
rule sets, which `Format.VESID` picks for the document.

`TestConvertExamples` and `TestParseExamples` validate every document under
`ubl/testdata` and `cii/testdata` when `-validate` is passed. Like `-update` it is off by default,
so a plain `go test ./...` needs no phorm service:

```sh
go test ./ubl/ ./cii/ -args -validate=true   # posts to $PHORM_URL, default http://localhost:8080
```

CI runs it against a `phelger/phorm:2.2.15` service container (see
`.github/workflows/test.yaml`).

## Development

Run the full test suite:

```sh
go test ./...
```

After intentional changes to addon normalization or examples, regenerate the
golden envelopes under `examples/out/` (verified via GOBL's `pkg/examples`
helpers):

```sh
go test . -run TestExamples -update
```

## Sources

- [Peppol BIS Billing 3.0](https://docs.peppol.eu/poacc/billing/3.0/) and
  [UBL business rules](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-peppol/)
- [Peppol PINT specifications](https://docs.peppol.eu/poac/pint/)
- [Peppol PINT A-NZ Billing specification](https://docs.peppol.eu/poac/aunz/pint-aunz/bis/)
  and [jurisdiction-aligned rules](https://docs.peppol.eu/poac/aunz/pint-aunz/trn-invoice/rule/PINT-jurisdiction-aligned-rules/)
- [Peppol PINT AE Billing specification (1.0.5)](https://docs.peppol.eu/poac/ae/v1.0.5/pint-ae/bis/)
  and [jurisdiction-aligned rules (1.0.5)](https://docs.peppol.eu/poac/ae/v1.0.5/pint-ae/trn-invoice/rule/PINT-jurisdiction-aligned-rules/)
