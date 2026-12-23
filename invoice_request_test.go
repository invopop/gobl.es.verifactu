package verifactu_test

import (
	"encoding/xml"
	"strings"
	"testing"

	verifactu "github.com/invopop/gobl.es.verifactu"
	"github.com/invopop/gobl.es.verifactu/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRequirementInvoiceRequest(t *testing.T) {
	c := loadClient(t)
	_, inv := test.LoadInvoice("inv-base.json")

	reg, err := c.RegisterInvoice(test.LoadEnvelope("inv-base.json"), nil)
	require.NoError(t, err)
	can, err := c.CancelInvoice(test.LoadEnvelope("inv-base.json"), reg.ChainData())
	require.NoError(t, err)
	regData, err := reg.Bytes()
	require.NoError(t, err)
	canData, err := can.Bytes()
	require.NoError(t, err)

	t.Run("stored records sent as is", func(t *testing.T) {
		ir, err := c.NewRequirementInvoiceRequest(inv.Supplier, "REQ123", true)
		require.NoError(t, err)
		require.NoError(t, ir.AddRecord(regData))
		require.NoError(t, ir.AddRecord(canData))
		require.Len(t, ir.Lines, 2)

		data, err := ir.Envelop().Bytes()
		require.NoError(t, err)
		out := string(data)
		assert.Contains(t, out, "<sum1:RemisionRequerimiento><sum1:RefRequerimiento>REQ123</sum1:RefRequerimiento><sum1:FinRequerimiento>S</sum1:FinRequerimiento></sum1:RemisionRequerimiento>")
		assert.Equal(t, 1, strings.Count(out, "<?xml"))
		for _, rec := range [][]byte{regData, canData} {
			record := strings.TrimPrefix(string(rec), xml.Header)
			require.NotEqual(t, string(rec), record)
			assert.Contains(t, out, "<sum:RegistroFactura>"+record+"</sum:RegistroFactura>")
		}
	})

	t.Run("valid against the schema", func(t *testing.T) {
		schema, err := test.LoadSchema("main.xsd")
		require.NoError(t, err)
		// One by one, as the test client signs every record with the same ID
		for _, rec := range [][]byte{regData, canData} {
			ir, err := c.NewRequirementInvoiceRequest(inv.Supplier, "REQ123", true)
			require.NoError(t, err)
			require.NoError(t, ir.AddRecord(rec))
			data, err := ir.Envelop().Bytes()
			require.NoError(t, err)
			assert.Empty(t, test.ValidateXML(schema, data))
		}
	})

	t.Run("not the last request", func(t *testing.T) {
		ir, err := c.NewRequirementInvoiceRequest(inv.Supplier, "REQ123", false)
		require.NoError(t, err)
		assert.Empty(t, ir.Header.RemisionRequerimiento.FinRequerimiento)
	})

	t.Run("missing reference", func(t *testing.T) {
		_, err := c.NewRequirementInvoiceRequest(inv.Supplier, "", true)
		assert.ErrorIs(t, err, verifactu.ErrValidation)
	})

	t.Run("event record", func(t *testing.T) {
		ev, err := c.RegisterEvent(test.LoadEnvelope("status-system-startup.json"), nil)
		require.NoError(t, err)
		data, err := ev.Bytes()
		require.NoError(t, err)
		assert.ErrorIs(t, new(verifactu.InvoiceRequest).AddRecord(data), verifactu.ErrOnlyInvoiceRecords)
	})

	t.Run("not a record", func(t *testing.T) {
		assert.ErrorIs(t, new(verifactu.InvoiceRequest).AddRecord([]byte("nope")), verifactu.ErrValidation)
	})

	t.Run("incomplete record", func(t *testing.T) {
		ir := new(verifactu.InvoiceRequest)
		assert.ErrorIs(t, ir.AddRecord(regData[:len(regData)-10]), verifactu.ErrValidation)
		assert.Empty(t, ir.Lines)
	})

	t.Run("content after the record", func(t *testing.T) {
		ir := new(verifactu.InvoiceRequest)
		assert.ErrorIs(t, ir.AddRecord(append(regData[:len(regData):len(regData)], "</broken>"...)), verifactu.ErrValidation)
		assert.ErrorIs(t, ir.AddRecord(append(regData[:len(regData):len(regData)], canData...)), verifactu.ErrValidation)
		assert.Empty(t, ir.Lines)
	})
}
