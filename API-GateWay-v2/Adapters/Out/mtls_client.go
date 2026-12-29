package OutputAdapters

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"
)

func NewMTLSClient(certFile,keyFile,caFile string)(*http.Client,error){
	cert,err := tls.LoadX509KeyPair(certFile,keyFile)
	if err != nil {
		return nil,fmt.Errorf("load client certificate: %w",err)
	}
	caPEM, err := os.ReadFile(caFile)
	if err != nil {
		return nil,fmt.Errorf("read CA certificate: %w",err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caPEM){
		return nil,fmt.Errorf("CA file contains no valid certificate")
	}

	return &http.Client{
		Timeout: 10*time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
				RootCAs: caPool,
				MinVersion: tls.VersionTLS13,
			},
		},
	},nil
}