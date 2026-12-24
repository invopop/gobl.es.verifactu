package verifactu

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/go-resty/resty/v2"
	"github.com/invopop/xmldsig"
)

// Environment defines the environment to use for connections
type Environment string

// Environment to use for connections
const (
	EnvironmentProduction Environment = "production"
	EnvironmentSandbox    Environment = "sandbox"

	BaseURLProduction         = "https://www1.agenciatributaria.gob.es/wlpl/TIKE-CONT/ws/SistemaFacturacion"
	BaseURLProductionWithSeal = "https://www10.agenciatributaria.gob.es/wlpl/TIKE-CONT/ws/SistemaFacturacion"
	BaseURLTesting            = "https://prewww1.aeat.es/wlpl/TIKE-CONT/ws/SistemaFacturacion"
	BaseURLTestingWithSeal    = "https://prewww10.aeat.es/wlpl/TIKE-CONT/ws/SistemaFacturacion"

	// Paths for voluntary submissions and for answering a requirement ("requerimiento") from the agency.
	pathVerifactu   = "/VerifactuSOAP"
	pathRequirement = "/RequerimientoSOAP"
)

// connection defines what is expected from a connection to a gateway.
type connection struct {
	client *resty.Client
}

// newConnection instantiates and configures a new connection to the VeriFactu gateway.
func newConnection(env Environment, cert *xmldsig.Certificate, withSeal bool) (*connection, error) {
	// Prepare the tls configuration
	tlsConf, err := cert.TLSAuthConfig()
	if err != nil {
		return nil, ErrValidation.WithMessage(fmt.Errorf("preparing TLS config: %v", err).Error())
	}
	certs, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("preparing cert pool: %w", err)
	}
	tlsConf.RootCAs = certs
	tlsConf.Renegotiation = tls.RenegotiateOnceAsClient

	c := new(connection)
	c.client = resty.New()

	switch env {
	case EnvironmentProduction:
		if withSeal {
			c.client.SetBaseURL(BaseURLProductionWithSeal)
		} else {
			c.client.SetBaseURL(BaseURLProduction)
		}
	default:
		if withSeal {
			c.client.SetBaseURL(BaseURLTestingWithSeal)
		} else {
			c.client.SetBaseURL(BaseURLTesting)
		}
	}
	// tlsConf.InsecureSkipVerify = true
	c.client.SetTLSClientConfig(tlsConf)
	c.client.SetDebug(os.Getenv("DEBUG") == "true")
	return c, nil
}

// post sends the payload, returning the parsed answer along with its raw body.
func (c *connection) post(ctx context.Context, path string, payload []byte) (*EnvelopeResponse, []byte, error) {
	out := new(EnvelopeResponse)
	req := c.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/xml").
		SetContentLength(true).
		SetBody(payload).
		SetResult(out).
		// SOAP faults may also be sent alongside an error status code, and
		// will only be parsed if we define them as the error result.
		SetError(out)

	res, err := req.Post(path)
	if err != nil {
		return nil, nil, err
	}
	// Always prefer the fault, it describes the problem in much more detail
	// than the status code alone.
	if out.Body.Fault != nil {
		return nil, nil, out.Body.Fault.Err()
	}
	if res.StatusCode() != http.StatusOK {
		e := ErrValidation
		if res.StatusCode() >= http.StatusInternalServerError {
			// Remote service problem, may be worth trying again later.
			e = ErrServer
		}
		return nil, nil, e.WithCode(strconv.Itoa(res.StatusCode())).WithMessage(res.String())
	}

	return out, res.Body(), nil
}
