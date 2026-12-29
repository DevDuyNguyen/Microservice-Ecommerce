package InputAdapters

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

func NewServerTLSConfig(certFile,keyFile,caFile string)(*tls.Config,error){
	cert,err := tls.LoadX509KeyPair(certFile,keyFile)
	if err != nil {
		return nil,fmt.Errorf("load server certificate: %w",err)
	}
	caPEM,err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read CA certificate: %w", err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("CA file contains no valid certificate")
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13,
	},nil
}