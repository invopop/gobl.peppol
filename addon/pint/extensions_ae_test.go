package pint_test

import (
	"testing"

	"github.com/invopop/gobl.peppol/addon/pint"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddonExtensions(t *testing.T) {
	ad := tax.AddonForKey(pint.V1)
	require.NotNil(t, ad)
	aeExts := tax.FilterExtensionDefs(nil, []cbc.Code{"AE"})
	auExts := tax.FilterExtensionDefs([]cbc.Key{pint.V1}, []cbc.Code{"AU"})

	for _, def := range ad.Extensions {
		assert.Contains(t, aeExts, def, def.Key)
		assert.NotContains(t, auExts, def, def.Key)
	}
}
