package verifactu

import (
	"bytes"
	"errors"

	"github.com/nbio/xml"
)

// InvoiceRequest represents the root element of a RegFactuSistemaFacturacion document
type InvoiceRequest struct {
	XMLName xml.Name              `xml:"sum:RegFactuSistemaFacturacion"`
	Header  *InvoiceRequestHeader `xml:"sum:Cabecera"`
	Lines   []*InvoiceRequestLine `xml:"sum:RegistroFactura,omitempty"`
}

// InvoiceRequestHeader contains the header information for a VeriFactu document
type InvoiceRequestHeader struct {
	Obligado              Issuer                 `xml:"sum1:ObligadoEmision"`
	Representante         *Issuer                `xml:"sum1:Representante,omitempty"`
	RemisionVoluntaria    *RemisionVoluntaria    `xml:"sum1:RemisionVoluntaria,omitempty"`
	RemisionRequerimiento *RemisionRequerimiento `xml:"sum1:RemisionRequerimiento,omitempty"`
}

// Issuer represents an obligated party in the document
type Issuer struct {
	NombreRazon string `xml:"sum1:NombreRazon"`
	NIF         string `xml:"sum1:NIF"`
}

// RemisionVoluntaria contains voluntary submission details
type RemisionVoluntaria struct {
	FechaFinVerifactu string `xml:"sum1:FechaFinVerifactu,omitempty"`
	Incidencia        string `xml:"sum1:Incidencia,omitempty"`
}

// RemisionRequerimiento contains the details of the agency's requirement being answered
type RemisionRequerimiento struct {
	RefRequerimiento string `xml:"sum1:RefRequerimiento"`
	FinRequerimiento string `xml:"sum1:FinRequerimiento,omitempty"`
}

// InvoiceRequestLine contains either an invoice registration, a cancellation or a stored record
type InvoiceRequestLine struct {
	Registration *InvoiceRegistration `xml:"sum1:RegistroAlta,omitempty"`
	Cancellation *InvoiceCancellation `xml:"sum1:RegistroAnulacion,omitempty"`
	// RecordXML is the XML of a stored registration or cancellation, sent as is
	RecordXML []byte `xml:",innerxml"`
}

// AddRegistration adds the provided document to the list of registrations.
func (req *InvoiceRequest) AddRegistration(d *InvoiceRegistration) {
	d.SUM1 = ""
	req.addRow(&InvoiceRequestLine{
		Registration: d,
	})
}

// AddCancellation adds the requested document to the request body.
func (req *InvoiceRequest) AddCancellation(d *InvoiceCancellation) {
	d.SUM1 = ""
	req.addRow(&InvoiceRequestLine{
		Cancellation: d,
	})
}

// AddRecord adds the XML of a stored invoice registration or cancellation as is, without its XML declaration.
func (req *InvoiceRequest) AddRecord(data []byte) error {
	name, start, err := recordRoot(data)
	if err != nil {
		return errParsingRecord(err)
	}
	if name != "RegistroAlta" && name != "RegistroAnulacion" {
		return ErrOnlyInvoiceRecords
	}
	data = data[start:]
	dec := xml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(new(struct{})); err != nil {
		return errParsingRecord(err)
	}
	if len(bytes.TrimSpace(data[dec.InputOffset():])) > 0 {
		return errParsingRecord(errors.New("unexpected content after the record"))
	}
	req.addRow(&InvoiceRequestLine{
		RecordXML: data,
	})
	return nil
}

func (req *InvoiceRequest) addRow(rf *InvoiceRequestLine) {
	if req.Lines == nil {
		req.Lines = make([]*InvoiceRequestLine, 0, 1)
	}
	req.Lines = append(req.Lines, rf)
}

// ChainData provides the chaining data for this line inside the
// invoice request, nil for stored records.
func (line *InvoiceRequestLine) ChainData() *ChainData {
	if r := line.Registration; r != nil {
		return r.ChainData()
	}
	if r := line.Cancellation; r != nil {
		return r.ChainData()
	}
	return nil
}

// Envelop provides a SOAP Envelope around the InvoiceRequest, ready to
// send off via the API.
func (req *InvoiceRequest) Envelop() *Envelope {
	e := newEnvelope()
	e.Body.InvoiceRequest = req
	return e
}
