# HalalTrace

**Traceability for halal meat supply chains, from slaughterhouse to retail.**

HalalTrace is an academic prototype for recording batch data and supply-chain handoffs on Hyperledger Fabric. Supporting documents are stored in local IPFS, while a public verification page lets consumers view a batch history through a QR code.

> **Project status:** Local development prototype. It records and verifies digital claims; it does not independently inspect meat, validate a certificate with its issuing authority, or prove that a physical product matches its ledger record.

## Contents

- [Highlights](#highlights)
- [Architecture](#architecture)
- [Batch lifecycle](#batch-lifecycle)
- [Repository layout](#repository-layout)
- [Technology stack](#technology-stack)
- [Getting started](#getting-started)
- [API reference](#api-reference)
- [Development commands](#development-commands)
- [Security and trust model](#security-and-trust-model)
- [Project docs](#project-docs)

## Highlights

- Record meat batches and halal certificate references on a Fabric ledger.
- Enforce role and state-transition rules in Go chaincode.
- Track handoffs between slaughterhouse, auditor, distributor, and retail organizations.
- Store PDF and image documents in Kubo IPFS and reference them by CID.
- Browse batch details and ledger history on a public verification page.
- Generate a QR code that links directly to the public batch page.
- Operate a four-organization Fabric test network locally with Docker.

## Architecture

```mermaid
flowchart LR
    Consumer[Consumer] -->|QR / public page| Web[Next.js web app]
    Operator[Supply-chain operator] -->|Dashboard / role token| Web
    Web -->|REST + JSON| API[Go API]
    API -->|Fabric Gateway| Fabric[Hyperledger Fabric]
    API -->|Upload / retrieve by CID| IPFS[Kubo IPFS]
    Fabric --> RPH[Org1MSP · Slaughterhouse]
    Fabric --> AUD[Org2MSP · Auditor]
    Fabric --> DIST[Org3MSP · Distributor]
    Fabric --> RET[Org4MSP · Retail]
```

The API is the application boundary for Fabric and IPFS. Fabric signing identities and private keys stay on the server. Public pages use read-only API routes; organization actions are submitted with the matching server-side identity.

## Batch lifecycle

```text
PENDING_AUDIT → VERIFIED → IN_TRANSIT → RECEIVED → IN_TRANSIT → RETAIL
```

1. The slaughterhouse registers a batch and its certificate CID.
2. An auditor reviews and approves the batch.
3. The current owner proposes a shipment to the next organization.
4. The receiving organization accepts the transfer.
5. Retail acceptance marks the batch as available for public verification.

The chaincode enforces the caller’s MSP and the allowed state transitions. Fabric transaction history provides the audit trail.

## Repository layout

```text
apps/
  api/                 Go REST API and Fabric Gateway client
  web/                 Next.js dashboard and public verification pages
chaincode/
  halal-meat/          Go smart contract for batch lifecycle rules
docs/
  architecture.md      System architecture and trust boundaries
  implementation-roadmap.md  MVP phases and completion status
network/
  compose.yaml         Local Kubo IPFS service
  fabric/             Fabric test-network setup and deployment scripts
```

## Technology stack

| Area | Technology |
| --- | --- |
| Web | Next.js, React, TypeScript, Tailwind CSS v4 |
| REST API | Go `net/http`, Hyperledger Fabric Gateway |
| Ledger | Hyperledger Fabric, Go chaincode using Fabric Contract API |
| File storage | Kubo IPFS (local Docker service) |
| Local network | Fabric test-network with four organizations |
| QR | `qrcode.react` |

## Getting started

### Prerequisites

- Go `1.26.7` or newer. The chaincode module requires Go `1.26.7`.
- Node.js supported by Next.js 16 and npm.
- Docker Engine and Docker Compose.
- Hyperledger Fabric samples and binaries. See the [Fabric setup guide](network/fabric/README.md) for installation instructions.

### 1. Start the Fabric network

From the repository root:

```bash
bash network/fabric/test-network.sh up
bash network/fabric/test-network.sh add-org3
bash network/fabric/test-network.sh add-org4
bash network/fabric/test-network.sh deploy-chaincode
```

The local role mapping is `Org1MSP` = slaughterhouse, `Org2MSP` = auditor, `Org3MSP` = distributor, and `Org4MSP` = retail. The deploy script starts at version `1.0` / sequence `1` on a new channel and increments the active definition for subsequent upgrades.

### 2. Start IPFS

```bash
docker compose -f network/compose.yaml up -d
```

Kubo’s API is bound to loopback at `127.0.0.1:5001`; the local gateway is available at `http://localhost:8081`.

### 3. Configure and run the API

```bash
cd apps/api
cp .env.example .env
```

The example file points to the local test-network identities and uses development-only API tokens. Replace each `API_TOKEN_*` with a different random secret before sharing the service or exposing it beyond your machine. Then load the environment and start the API:

```bash
set -a
source .env
set +a
go run ./cmd/server
```

The API listens on `http://localhost:8080` by default. Its health endpoint is [`/healthz`](http://localhost:8080/healthz).

### 4. Install and run the web app

From the repository root:

```bash
cp apps/web/.env.local.example apps/web/.env.local
npm install
npm run dev:web
```

Open [`http://localhost:3000`](http://localhost:3000). The dashboard reads batches from Fabric. To submit an organization action, select the role and enter its matching API token from `apps/api/.env`. The public verification page is available at `/verify/<batch-id>` and includes a QR code and certificate link.

## API reference

All API responses are JSON. The document upload endpoint accepts multipart form data. Write requests require an `Authorization: Bearer <token>` header. Tokens are mapped to organization identities by the API; the chaincode independently checks the signing identity and batch state.

| Method | Endpoint | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/healthz` | Public | API liveness check |
| `GET` | `/api/v1/batches` | Public | List ledger batches |
| `GET` | `/api/v1/batches/{batchID}` | Public | Read a batch |
| `GET` | `/api/v1/batches/{batchID}/history` | Public | Read ledger history |
| `POST` | `/api/v1/documents` | Any configured organization | Upload a PDF, JPEG, or PNG (up to 10 MiB) as multipart field `file` |
| `POST` | `/api/v1/batches` | Slaughterhouse | Create a batch |
| `POST` | `/api/v1/batches/{batchID}/approve` | Auditor | Approve a batch; body: `{"note":"Reviewed"}` (`note` may be an empty string) |
| `POST` | `/api/v1/batches/{batchID}/transfer` | Slaughterhouse or distributor | Propose the next handoff; body: `{"shipmentId":"SHIP-001"}` |
| `POST` | `/api/v1/batches/{batchID}/accept` | Distributor or retail | Accept a transfer addressed to the caller’s organization |

The create-batch request uses this shape:

```json
{
  "id": "HT-2026-0001",
  "productName": "Fresh beef",
  "species": "Cattle",
  "weightGrams": 125000,
  "slaughteredAt": "2026-12-09T06:30:00+07:00",
  "slaughterhouseId": "SH-001",
  "halalCertificateId": "CERT-001",
  "certificateExpiresAt": "2027-12-31T23:59:59+07:00",
  "certificateCid": "bafy..."
}
```

Upload the certificate first using `POST /api/v1/documents`, then pass the returned `cid` as `certificateCid`. Timestamps must use RFC 3339. Transfer destinations are selected by the API from the authenticated role, rather than accepted from the browser.

## Development commands

Run these from the repository root unless noted otherwise:

```bash
npm run dev:web
npm run lint:web
npm run build:web
```

Compile the Go services:

```bash
(cd apps/api && go build ./cmd/server)
(cd chaincode/halal-meat && go build ./...)
```

To stop the local Fabric network:

```bash
bash network/fabric/test-network.sh down
```

## Security and trust model

- The API’s static bearer tokens are a local prototype mechanism, not production user authentication.
- Do not put Fabric private keys or API tokens in frontend environment variables or browser code.
- The bundled organization identities and MSP mapping are for the local Fabric test-network only.
- The current endorsement policy and four-organization network are development settings. Review governance, identity issuance, endorsement, transport security, secret rotation, and hosting before any real deployment.
- A CID identifies document content, but document availability depends on IPFS pinning and node availability.
- Ledger integrity proves that the network recorded a claim; it does not prove the claim is physically true or that a certificate is valid with its issuer.

## Project docs

- [Architecture and trust boundaries](docs/architecture.md)
- [Implementation roadmap and MVP status](docs/implementation-roadmap.md)
- [Local Fabric network guide](network/fabric/README.md)
- [Local IPFS configuration](network/compose.yaml)
