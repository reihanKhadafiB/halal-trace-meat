package main

import (
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/hash"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type fabricConfig struct {
	peerEndpoint  string
	peerHostAlias string
	mspID         string
	certificate   string
	privateKeyDir string
	tlsCert       string
	channel       string
	chaincode     string
}

type fabricGateway struct {
	connection *grpc.ClientConn
	client     *client.Gateway
	contract   *client.Contract
}

func newFabricGateway(config fabricConfig) (*fabricGateway, error) {
	for label, value := range map[string]string{
		"peer endpoint":         config.peerEndpoint,
		"peer host alias":       config.peerHostAlias,
		"MSP ID":                config.mspID,
		"certificate path":      config.certificate,
		"private key directory": config.privateKeyDir,
		"TLS certificate path":  config.tlsCert,
		"channel":               config.channel,
		"chaincode":             config.chaincode,
	} {
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("Fabric %s is required", label)
		}
	}

	certificatePEM, err := os.ReadFile(config.certificate)
	if err != nil {
		return nil, fmt.Errorf("read Fabric identity certificate: %w", err)
	}
	certificate, err := identity.CertificateFromPEM(certificatePEM)
	if err != nil {
		return nil, fmt.Errorf("parse Fabric identity certificate: %w", err)
	}
	clientIdentity, err := identity.NewX509Identity(config.mspID, certificate)
	if err != nil {
		return nil, fmt.Errorf("create Fabric identity: %w", err)
	}

	privateKeyPEM, err := readFabricPrivateKey(config.privateKeyDir)
	if err != nil {
		return nil, err
	}
	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parse Fabric identity private key: %w", err)
	}
	signer, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		return nil, fmt.Errorf("create Fabric identity signer: %w", err)
	}

	tlsPEM, err := os.ReadFile(config.tlsCert)
	if err != nil {
		return nil, fmt.Errorf("read Fabric peer TLS certificate: %w", err)
	}
	tlsCertificate, err := identity.CertificateFromPEM(tlsPEM)
	if err != nil {
		return nil, fmt.Errorf("parse Fabric peer TLS certificate: %w", err)
	}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(tlsCertificate)

	endpoint := config.peerEndpoint
	if !strings.Contains(endpoint, "://") {
		endpoint = "dns:///" + endpoint
	}
	connection, err := grpc.NewClient(
		endpoint,
		grpc.WithTransportCredentials(credentials.NewClientTLSFromCert(rootCAs, config.peerHostAlias)),
	)
	if err != nil {
		return nil, fmt.Errorf("create Fabric Gateway gRPC connection: %w", err)
	}

	gateway, err := client.Connect(
		clientIdentity,
		client.WithSign(signer),
		client.WithHash(hash.SHA256),
		client.WithClientConnection(connection),
		client.WithEvaluateTimeout(5*time.Second),
		client.WithEndorseTimeout(15*time.Second),
		client.WithSubmitTimeout(5*time.Second),
		client.WithCommitStatusTimeout(time.Minute),
	)
	if err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("connect to Fabric Gateway: %w", err)
	}

	contract := gateway.GetNetwork(config.channel).GetContract(config.chaincode)
	return &fabricGateway{connection: connection, client: gateway, contract: contract}, nil
}

func (g *fabricGateway) evaluate(transaction string, args ...string) ([]byte, error) {
	return g.contract.EvaluateTransaction(transaction, args...)
}

func (g *fabricGateway) submit(transaction string, args ...string) ([]byte, error) {
	return g.contract.SubmitTransaction(transaction, args...)
}

func (g *fabricGateway) close() {
	if g == nil {
		return
	}
	if g.client != nil {
		g.client.Close()
	}
	if g.connection != nil {
		_ = g.connection.Close()
	}
}

func readFabricPrivateKey(directory string) ([]byte, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read Fabric private key directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		keyPath := filepath.Join(directory, entry.Name())
		keyPEM, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("read Fabric private key: %w", err)
		}
		if _, err := identity.PrivateKeyFromPEM(keyPEM); err == nil {
			return keyPEM, nil
		}
	}
	return nil, fmt.Errorf("no valid Fabric private key found in %s", directory)
}
