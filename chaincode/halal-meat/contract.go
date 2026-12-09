package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

const (
	RPHMSP         = "Org1MSP"
	AuditorMSP     = "Org2MSP"
	DistributorMSP = "Org3MSP"
	RetailMSP      = "Org4MSP"
	StatusPending  = "PENDING_AUDIT"
	StatusVerified = "VERIFIED"
	StatusTransit  = "IN_TRANSIT"
	StatusReceived = "RECEIVED"
	StatusRetail   = "RETAIL"
)

type HalalMeatContract struct {
	contractapi.Contract
}

type BatchEvent struct {
	Type      string `json:"type"`
	ActorMSP  string `json:"actorMsp"`
	Timestamp string `json:"timestamp"`
	Note      string `json:"note,omitempty"`
}

type TransferProposal struct {
	ToMSP      string `json:"toMsp"`
	ShipmentID string `json:"shipmentId"`
	ProposedAt string `json:"proposedAt"`
}

type BatchHistoryRecord struct {
	TransactionID string      `json:"transactionId"`
	Timestamp     string      `json:"timestamp"`
	Status        string      `json:"status"`
	OwnerMSP      string      `json:"ownerMsp"`
	Event         *BatchEvent `json:"event,omitempty"`
}

type MeatBatch struct {
	ID                   string            `json:"id"`
	ProductName          string            `json:"productName"`
	Species              string            `json:"species"`
	WeightGrams          int64             `json:"weightGrams"`
	SlaughteredAt        string            `json:"slaughteredAt"`
	SlaughterhouseID     string            `json:"slaughterhouseId"`
	HalalCertificateID   string            `json:"halalCertificateId"`
	CertificateExpiresAt string            `json:"certificateExpiresAt"`
	CertificateCID       string            `json:"certificateCid"`
	Status               string            `json:"status"`
	CurrentOwnerMSP      string            `json:"currentOwnerMsp"`
	PendingTransfer      *TransferProposal `json:"pendingTransfer,omitempty"`
	CreatedAt            string            `json:"createdAt"`
	UpdatedAt            string            `json:"updatedAt"`
	Events               []BatchEvent      `json:"events"`
}

// GetAllBatches returns all current batch records for the operational dashboard.
func (c *HalalMeatContract) GetAllBatches(ctx contractapi.TransactionContextInterface) ([]MeatBatch, error) {
	iterator, err := ctx.GetStub().GetStateByPartialCompositeKey("meatBatch", nil)
	if err != nil {
		return nil, err
	}
	defer iterator.Close()

	batches := make([]MeatBatch, 0)
	for iterator.HasNext() {
		entry, err := iterator.Next()
		if err != nil {
			return nil, err
		}
		var batch MeatBatch
		if err := json.Unmarshal(entry.Value, &batch); err != nil {
			return nil, fmt.Errorf("decode batch record: %w", err)
		}
		batches = append(batches, batch)
	}
	return batches, nil
}

func (c *HalalMeatContract) CreateBatch(ctx contractapi.TransactionContextInterface, id, productName, species, weightGrams, slaughteredAt, slaughterhouseID, certificateID, certificateExpiresAt, certificateCID string) error {
	if err := requireMSP(ctx, RPHMSP); err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	if id == "" || strings.Contains(id, " ") {
		return fmt.Errorf("batch id must be non-empty and contain no spaces")
	}
	if strings.TrimSpace(productName) == "" || strings.TrimSpace(slaughterhouseID) == "" || strings.TrimSpace(certificateID) == "" || strings.TrimSpace(certificateCID) == "" {
		return fmt.Errorf("product, slaughterhouse, certificate id, and certificate CID are required")
	}
	weight, err := strconv.ParseInt(weightGrams, 10, 64)
	if err != nil || weight <= 0 {
		return fmt.Errorf("weightGrams must be a positive integer")
	}
	slaughterTime, err := time.Parse(time.RFC3339, slaughteredAt)
	if err != nil {
		return fmt.Errorf("slaughteredAt must be RFC3339: %w", err)
	}
	expires, err := time.Parse(time.RFC3339, certificateExpiresAt)
	if err != nil {
		return fmt.Errorf("certificateExpiresAt must be RFC3339: %w", err)
	}
	now, err := txTime(ctx)
	if err != nil {
		return err
	}
	if !expires.After(now) {
		return fmt.Errorf("halal certificate is expired")
	}
	if slaughterTime.After(now) {
		return fmt.Errorf("slaughteredAt cannot be in the future")
	}
	key, err := ctx.GetStub().CreateCompositeKey("meatBatch", []string{id})
	if err != nil {
		return err
	}
	existing, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("batch %q already exists", id)
	}
	stamp := now.UTC().Format(time.RFC3339)
	batch := MeatBatch{
		ID: id, ProductName: strings.TrimSpace(productName), Species: strings.TrimSpace(species),
		WeightGrams: weight, SlaughteredAt: slaughteredAt, SlaughterhouseID: strings.TrimSpace(slaughterhouseID),
		HalalCertificateID: strings.TrimSpace(certificateID), CertificateExpiresAt: expires.UTC().Format(time.RFC3339),
		CertificateCID: strings.TrimSpace(certificateCID), Status: StatusPending, CurrentOwnerMSP: RPHMSP,
		CreatedAt: stamp, UpdatedAt: stamp,
		Events: []BatchEvent{{Type: "BATCH_CREATED", ActorMSP: RPHMSP, Timestamp: stamp}},
	}
	return putBatch(ctx, key, batch)
}

func (c *HalalMeatContract) ReadBatch(ctx contractapi.TransactionContextInterface, id string) (*MeatBatch, error) {
	key, err := ctx.GetStub().CreateCompositeKey("meatBatch", []string{id})
	if err != nil {
		return nil, err
	}
	data, err := ctx.GetStub().GetState(key)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("batch %q not found", id)
	}
	var batch MeatBatch
	if err := json.Unmarshal(data, &batch); err != nil {
		return nil, err
	}
	return &batch, nil
}

func (c *HalalMeatContract) ApproveBatch(ctx contractapi.TransactionContextInterface, id, note string) error {
	if err := requireMSP(ctx, AuditorMSP); err != nil {
		return err
	}
	batch, key, err := readBatch(ctx, id)
	if err != nil {
		return err
	}
	if batch.Status != StatusPending {
		return fmt.Errorf("batch must be %s to approve; current status is %s", StatusPending, batch.Status)
	}
	expires, err := time.Parse(time.RFC3339, batch.CertificateExpiresAt)
	if err != nil {
		return fmt.Errorf("stored certificate expiry is invalid: %w", err)
	}
	now, err := txTime(ctx)
	if err != nil {
		return err
	}
	if !expires.After(now) {
		return fmt.Errorf("halal certificate is expired")
	}
	batch.Status = StatusVerified
	appendEvent(batch, "BATCH_VERIFIED", AuditorMSP, now, note)
	return putBatch(ctx, key, *batch)
}

func (c *HalalMeatContract) InitiateTransfer(ctx contractapi.TransactionContextInterface, id, toMSP, shipmentID string) error {
	caller, err := callerMSP(ctx)
	if err != nil {
		return err
	}
	batch, key, err := readBatch(ctx, id)
	if err != nil {
		return err
	}
	if caller != batch.CurrentOwnerMSP {
		return fmt.Errorf("only current owner %s can initiate transfer", batch.CurrentOwnerMSP)
	}
	if batch.PendingTransfer != nil {
		return fmt.Errorf("batch already has a pending transfer")
	}
	if batch.Status != StatusVerified && batch.Status != StatusReceived {
		return fmt.Errorf("batch must be verified or received before transfer")
	}
	if !allowedNextMSP(caller, toMSP) {
		return fmt.Errorf("transfer from %s to %s is not allowed", caller, toMSP)
	}
	if strings.TrimSpace(shipmentID) == "" {
		return fmt.Errorf("shipment id is required")
	}
	now, err := txTime(ctx)
	if err != nil {
		return err
	}
	stamp := now.UTC().Format(time.RFC3339)
	batch.Status = StatusTransit
	batch.PendingTransfer = &TransferProposal{ToMSP: toMSP, ShipmentID: strings.TrimSpace(shipmentID), ProposedAt: stamp}
	appendEvent(batch, "TRANSFER_INITIATED", caller, now, "to="+toMSP)
	return putBatch(ctx, key, *batch)
}

func (c *HalalMeatContract) AcceptTransfer(ctx contractapi.TransactionContextInterface, id string) error {
	caller, err := callerMSP(ctx)
	if err != nil {
		return err
	}
	batch, key, err := readBatch(ctx, id)
	if err != nil {
		return err
	}
	if batch.Status != StatusTransit || batch.PendingTransfer == nil {
		return fmt.Errorf("batch has no transfer awaiting acceptance")
	}
	if caller != batch.PendingTransfer.ToMSP {
		return fmt.Errorf("only destination organization %s can accept transfer", batch.PendingTransfer.ToMSP)
	}
	now, err := txTime(ctx)
	if err != nil {
		return err
	}
	previousOwner := batch.CurrentOwnerMSP
	batch.CurrentOwnerMSP = caller
	batch.Status = StatusReceived
	if caller == RetailMSP {
		batch.Status = StatusRetail
	}
	batch.PendingTransfer = nil
	appendEvent(batch, "TRANSFER_ACCEPTED", caller, now, "from="+previousOwner)
	return putBatch(ctx, key, *batch)
}

func (c *HalalMeatContract) GetBatchHistory(ctx contractapi.TransactionContextInterface, id string) ([]BatchHistoryRecord, error) {
	_, key, err := readBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	iterator, err := ctx.GetStub().GetHistoryForKey(key)
	if err != nil {
		return nil, err
	}
	defer iterator.Close()

	records := make([]BatchHistoryRecord, 0)
	for iterator.HasNext() {
		modification, err := iterator.Next()
		if err != nil {
			return nil, err
		}
		if modification.IsDelete {
			continue
		}
		var snapshot MeatBatch
		if err := json.Unmarshal(modification.Value, &snapshot); err != nil {
			return nil, err
		}
		record := BatchHistoryRecord{
			TransactionID: modification.TxId,
			Timestamp:     modification.Timestamp.AsTime().UTC().Format(time.RFC3339),
			Status:        snapshot.Status,
			OwnerMSP:      snapshot.CurrentOwnerMSP,
		}
		if len(snapshot.Events) > 0 {
			event := snapshot.Events[len(snapshot.Events)-1]
			record.Event = &event
		}
		records = append(records, record)
	}
	return records, nil
}

func requireMSP(ctx contractapi.TransactionContextInterface, expected string) error {
	actual, err := callerMSP(ctx)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("transaction requires %s; caller is %s", expected, actual)
	}
	return nil
}

func callerMSP(ctx contractapi.TransactionContextInterface) (string, error) {
	return ctx.GetClientIdentity().GetMSPID()
}

func allowedNextMSP(from, to string) bool {
	switch from {
	case RPHMSP:
		return to == DistributorMSP
	case DistributorMSP:
		return to == RetailMSP
	default:
		return false
	}
}

func txTime(ctx contractapi.TransactionContextInterface) (time.Time, error) {
	stamp, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(stamp.Seconds, int64(stamp.Nanos)).UTC(), nil
}

func readBatch(ctx contractapi.TransactionContextInterface, id string) (*MeatBatch, string, error) {
	key, err := ctx.GetStub().CreateCompositeKey("meatBatch", []string{id})
	if err != nil {
		return nil, "", err
	}
	data, err := ctx.GetStub().GetState(key)
	if err != nil {
		return nil, key, err
	}
	if data == nil {
		return nil, key, fmt.Errorf("batch %q not found", id)
	}
	var batch MeatBatch
	if err := json.Unmarshal(data, &batch); err != nil {
		return nil, key, err
	}
	return &batch, key, nil
}

func putBatch(ctx contractapi.TransactionContextInterface, key string, batch MeatBatch) error {
	data, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(key, data)
}

func appendEvent(batch *MeatBatch, eventType, actor string, at time.Time, note string) {
	batch.UpdatedAt = at.UTC().Format(time.RFC3339)
	batch.Events = append(batch.Events, BatchEvent{Type: eventType, ActorMSP: actor, Timestamp: batch.UpdatedAt, Note: note})
}

func main() {
	chaincode, err := contractapi.NewChaincode(&HalalMeatContract{})
	if err != nil {
		panic(err)
	}
	if err := chaincode.Start(); err != nil {
		panic(err)
	}
}
