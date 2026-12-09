package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func getBatches(gateway *fabricGateway, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if gateway == nil {
			writeError(w, http.StatusServiceUnavailable, "Fabric Gateway is not configured")
			return
		}
		result, err := gateway.evaluate("GetAllBatches")
		if err != nil {
			logger.Error("Fabric batch list query failed", "error", err)
			writeError(w, http.StatusBadGateway, "could not read batches from ledger")
			return
		}
		writeLedgerJSON(w, result)
	}
}

func getBatch(gateway *fabricGateway, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if gateway == nil {
			writeError(w, http.StatusServiceUnavailable, "Fabric Gateway is not configured")
			return
		}
		batchID := r.PathValue("batchID")
		result, err := gateway.evaluate("ReadBatch", batchID)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "not found") {
				writeError(w, http.StatusNotFound, "batch not found")
				return
			}
			logger.Error("Fabric batch query failed", "batch_id", batchID, "error", err)
			writeError(w, http.StatusBadGateway, "could not read batch from ledger")
			return
		}
		writeLedgerJSON(w, result)
	}
}

func getBatchHistory(gateway *fabricGateway, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if gateway == nil {
			writeError(w, http.StatusServiceUnavailable, "Fabric Gateway is not configured")
			return
		}
		batchID := r.PathValue("batchID")
		result, err := gateway.evaluate("GetBatchHistory", batchID)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "not found") {
				writeError(w, http.StatusNotFound, "batch not found")
				return
			}
			logger.Error("Fabric batch history query failed", "batch_id", batchID, "error", err)
			writeError(w, http.StatusBadGateway, "could not read batch history from ledger")
			return
		}
		writeLedgerJSON(w, result)
	}
}

func createBatch(logger *slog.Logger) func(http.ResponseWriter, *http.Request, string, *fabricGateway) {
	return func(w http.ResponseWriter, r *http.Request, _ string, gateway *fabricGateway) {
		var request struct {
			ID                   string `json:"id"`
			ProductName          string `json:"productName"`
			Species              string `json:"species"`
			WeightGrams          int64  `json:"weightGrams"`
			SlaughteredAt        string `json:"slaughteredAt"`
			SlaughterhouseID     string `json:"slaughterhouseId"`
			HalalCertificateID   string `json:"halalCertificateId"`
			CertificateExpiresAt string `json:"certificateExpiresAt"`
			CertificateCID       string `json:"certificateCid"`
		}
		if !decodeJSON(w, r, &request) {
			return
		}
		if request.WeightGrams <= 0 {
			writeError(w, http.StatusBadRequest, "weightGrams must be a positive integer")
			return
		}
		args := []string{request.ID, request.ProductName, request.Species, strconv.FormatInt(request.WeightGrams, 10), request.SlaughteredAt, request.SlaughterhouseID, request.HalalCertificateID, request.CertificateExpiresAt, request.CertificateCID}
		if _, err := gateway.submit("CreateBatch", args...); err != nil {
			logger.Error("Fabric CreateBatch transaction failed", "batch_id", request.ID, "error", err)
			writeError(w, http.StatusUnprocessableEntity, transactionMessage(err))
			return
		}
		writeActionAccepted(w)
	}
}

func approveBatch(logger *slog.Logger) func(http.ResponseWriter, *http.Request, string, *fabricGateway) {
	return func(w http.ResponseWriter, r *http.Request, _ string, gateway *fabricGateway) {
		var request struct {
			Note string `json:"note"`
		}
		if !decodeJSON(w, r, &request) {
			return
		}
		if _, err := gateway.submit("ApproveBatch", r.PathValue("batchID"), request.Note); err != nil {
			logger.Error("Fabric ApproveBatch transaction failed", "batch_id", r.PathValue("batchID"), "error", err)
			writeError(w, http.StatusUnprocessableEntity, transactionMessage(err))
			return
		}
		writeActionAccepted(w)
	}
}

func initiateTransfer(logger *slog.Logger) func(http.ResponseWriter, *http.Request, string, *fabricGateway) {
	return func(w http.ResponseWriter, r *http.Request, role string, gateway *fabricGateway) {
		var request struct {
			ShipmentID string `json:"shipmentId"`
		}
		if !decodeJSON(w, r, &request) {
			return
		}
		toMSP := "Org3MSP"
		if role == "distributor" {
			toMSP = "Org4MSP"
		}
		if _, err := gateway.submit("InitiateTransfer", r.PathValue("batchID"), toMSP, request.ShipmentID); err != nil {
			logger.Error("Fabric InitiateTransfer transaction failed", "batch_id", r.PathValue("batchID"), "error", err)
			writeError(w, http.StatusUnprocessableEntity, transactionMessage(err))
			return
		}
		writeActionAccepted(w)
	}
}

func acceptTransfer(logger *slog.Logger) func(http.ResponseWriter, *http.Request, string, *fabricGateway) {
	return func(w http.ResponseWriter, r *http.Request, _ string, gateway *fabricGateway) {
		if _, err := gateway.submit("AcceptTransfer", r.PathValue("batchID")); err != nil {
			logger.Error("Fabric AcceptTransfer transaction failed", "batch_id", r.PathValue("batchID"), "error", err)
			writeError(w, http.StatusUnprocessableEntity, transactionMessage(err))
			return
		}
		writeActionAccepted(w)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, "request body must contain valid JSON: "+err.Error())
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "request body must contain exactly one JSON object")
		return false
	}
	return true
}

func writeActionAccepted(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"submitted":true}`))
}

func transactionMessage(err error) string {
	message := strings.TrimSpace(err.Error())
	if len(message) > 400 {
		message = message[:400]
	}
	return message
}

func writeLedgerJSON(w http.ResponseWriter, result []byte) {
	if !json.Valid(result) {
		writeError(w, http.StatusBadGateway, "ledger returned invalid JSON")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result)
}
