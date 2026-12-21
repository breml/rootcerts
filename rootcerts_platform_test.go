//go:build darwin || ios || windows

package rootcerts

import (
	"crypto/x509"
	"os"
	"testing"

	"github.com/breml/rootcerts/embedded"
)

func TestPlatformVerifierIsKept(t *testing.T) {
	if os.Getenv(forceEnableEnvVar) == "1" {
		t.Skipf("%s=1 forces the use of the embedded certificates", forceEnableEnvVar)
	}
	if os.Getenv("SSL_CERT_FILE") != "" || os.Getenv("SSL_CERT_DIR") != "" {
		t.Skip("SSL_CERT_FILE or SSL_CERT_DIR may replace the platform verifier")
	}

	pool, err := x509.SystemCertPool()
	if err != nil {
		t.Fatal(err)
	}

	embeddedPool := x509.NewCertPool()
	embeddedPool.AppendCertsFromPEM([]byte(embedded.MozillaCACertificatesPEM()))

	if pool.Equal(embeddedPool) {
		t.Fatal("platform verifier has been replaced by the embedded certificates")
	}
}
