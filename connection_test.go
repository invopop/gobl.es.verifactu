package verifactu

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/invopop/gobl.es.verifactu/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendInvoiceRequestEndpoint(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Header().Set("Content-Type", "text/xml")
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>
<env:Envelope xmlns:env="http://schemas.xmlsoap.org/soap/envelope/"><env:Body><tikR:RespuestaRegFactuSistemaFacturacion xmlns:tikR="https://www2.agenciatributaria.gob.es/static_files/common/internet/dep/aplicaciones/es/aeat/tike/cont/ws/RespuestaSuministro.xsd" xmlns:tik="https://www2.agenciatributaria.gob.es/static_files/common/internet/dep/aplicaciones/es/aeat/tike/cont/ws/SuministroInformacion.xsd"><tikR:CSV>A-TEST</tikR:CSV><tikR:Cabecera><tik:RemisionRequerimiento><tik:RefRequerimiento>REQ123</tik:RefRequerimiento><tik:FinRequerimiento>S</tik:FinRequerimiento></tik:RemisionRequerimiento></tikR:Cabecera><tikR:TiempoEsperaEnvio>60</tikR:TiempoEsperaEnvio><tikR:EstadoEnvio>Correcto</tikR:EstadoEnvio></tikR:RespuestaRegFactuSistemaFacturacion></env:Body></env:Envelope>`)
	}))
	defer srv.Close()

	c := &Client{conn: &connection{client: resty.New().SetBaseURL(srv.URL)}}
	_, inv := test.LoadInvoice("inv-base.json")

	t.Run("requirement", func(t *testing.T) {
		ir, err := c.NewRequirementInvoiceRequest(inv.Supplier, "REQ123", true)
		require.NoError(t, err)
		require.NoError(t, ir.AddRecord([]byte("<RegistroAlta/>")))
		res, err := c.SendInvoiceRequest(context.Background(), ir)
		require.NoError(t, err)
		assert.Equal(t, "/RequerimientoSOAP", path)
		assert.Equal(t, "A-TEST", res.CSV)
		assert.Equal(t, 60, res.Wait)
		assert.Contains(t, string(res.XML), "<tikR:CSV>A-TEST</tikR:CSV>")
	})

	t.Run("voluntary", func(t *testing.T) {
		ir, err := c.NewInvoiceRequest(inv.Supplier)
		require.NoError(t, err)
		require.NoError(t, ir.AddRecord([]byte("<RegistroAlta/>")))
		_, err = c.SendInvoiceRequest(context.Background(), ir)
		require.NoError(t, err)
		assert.Equal(t, "/VerifactuSOAP", path)
	})
}
