package main

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"os"
	"strings"
)

type fabricRegistry struct {
	gateways map[string]*fabricGateway
	tokens   map[string]string
}

var organizationConfig = []struct {
	role, prefix, defaultMSP string
}{
	{"rph", "FABRIC_RPH", "Org1MSP"},
	{"auditor", "FABRIC_AUDITOR", "Org2MSP"},
	{"distributor", "FABRIC_DISTRIBUTOR", "Org3MSP"},
	{"retail", "FABRIC_RETAIL", "Org4MSP"},
}

func newFabricRegistry(logger *slog.Logger) *fabricRegistry {
	registry := &fabricRegistry{gateways: make(map[string]*fabricGateway), tokens: make(map[string]string)}
	endpoint := os.Getenv("FABRIC_PEER_ENDPOINT")
	hostAlias := os.Getenv("FABRIC_PEER_HOST_ALIAS")
	tlsCert := os.Getenv("FABRIC_TLS_CERT_PATH")
	channel := os.Getenv("FABRIC_CHANNEL")
	chaincode := os.Getenv("FABRIC_CHAINCODE")

	for _, organization := range organizationConfig {
		certPath := os.Getenv(organization.prefix + "_CERT_PATH")
		keyDir := os.Getenv(organization.prefix + "_KEY_DIR")
		if organization.role == "rph" {
			if certPath == "" {
				certPath = os.Getenv("FABRIC_CERT_PATH")
			}
			if keyDir == "" {
				keyDir = os.Getenv("FABRIC_KEY_DIR")
			}
		}
		token := os.Getenv("API_TOKEN_" + strings.ToUpper(organization.role))
		if token != "" {
			if len(token) < 32 {
				logger.Warn("API role token must contain at least 32 characters; role disabled", "role", organization.role)
			} else {
				registry.tokens[organization.role] = token
			}
		}
		if certPath == "" || keyDir == "" {
			logger.Warn("Fabric role identity is not configured", "role", organization.role)
			continue
		}
		mspID := os.Getenv(organization.prefix + "_MSP_ID")
		if mspID == "" {
			mspID = organization.defaultMSP
		}
		gateway, err := newFabricGateway(fabricConfig{
			peerEndpoint: endpoint, peerHostAlias: hostAlias, mspID: mspID,
			certificate: certPath, privateKeyDir: keyDir, tlsCert: tlsCert,
			channel: channel, chaincode: chaincode,
		})
		if err != nil {
			logger.Warn("Fabric role identity could not connect", "role", organization.role, "error", err)
			continue
		}
		registry.gateways[organization.role] = gateway
	}
	return registry
}

func (registry *fabricRegistry) close() {
	for _, gateway := range registry.gateways {
		gateway.close()
	}
}

func (registry *fabricRegistry) queryGateway() *fabricGateway {
	if gateway := registry.gateways["rph"]; gateway != nil {
		return gateway
	}
	for _, gateway := range registry.gateways {
		return gateway
	}
	return nil
}

func (registry *fabricRegistry) requireRole(allowed []string, next func(http.ResponseWriter, *http.Request, string, *fabricGateway)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role, ok := registry.authenticate(r)
		if !ok {
			if len(registry.tokens) == 0 {
				writeError(w, http.StatusServiceUnavailable, "API role tokens are not configured")
			} else {
				writeError(w, http.StatusUnauthorized, "valid bearer token required")
			}
			return
		}
		permitted := false
		for _, candidate := range allowed {
			if role == candidate {
				permitted = true
				break
			}
		}
		if !permitted {
			writeError(w, http.StatusForbidden, "this organization cannot perform the requested action")
			return
		}
		gateway := registry.gateways[role]
		if gateway == nil {
			writeError(w, http.StatusServiceUnavailable, "Fabric identity for this organization is not configured")
			return
		}
		next(w, r, role, gateway)
	}
}

func (registry *fabricRegistry) authenticate(r *http.Request) (string, bool) {
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "Bearer ") {
		return "", false
	}
	provided := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
	if provided == "" {
		return "", false
	}
	matchedRole := ""
	matches := 0
	for role, token := range registry.tokens {
		if len(provided) == len(token) && subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1 {
			matchedRole = role
			matches++
		}
	}
	return matchedRole, matches == 1
}
