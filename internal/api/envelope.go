package api

import (
	"encoding/json"
	"net/http"
)

// Error codes returned in the response envelope. Defined as constants so
// callers (POS web app, agentctl) can switch on them.
const (
	CodeUnauthenticated      = "UNAUTHENTICATED"
	CodeNotPaired            = "NOT_PAIRED"
	CodePrinterNotConfigured = "PRINTER_NOT_CONFIGURED"
	// M13 Track B PR 1 — distinguishes "no LABEL printer wired" from
	// the receipt-printer PRINTER_NOT_CONFIGURED case. Surfaced by
	// printerForIntent("label") and by handler intent='label' branches.
	CodeNoLabelPrinterConfigured = "NO_LABEL_PRINTER_CONFIGURED"
	CodePrinterOffline           = "PRINTER_OFFLINE"
	CodePrintFailed              = "PRINT_FAILED"
	CodeDrawerFailed             = "DRAWER_FAILED"
	CodeInvalidReceipt       = "INVALID_RECEIPT"
	CodeRateLimited          = "RATE_LIMITED" // unused until M3 rate-limit work
	CodeInternal             = "INTERNAL"

	// M13 Track B PR 2 — /print-label endpoint error codes.
	//
	// CodeLabelInvalid is the 400 returned when the request body's
	// label fails Label.Validate (dimensions, element coordinates,
	// per-element-type required fields). Distinct from
	// CodeInvalidReceipt so the web client can route label errors
	// to the label-template editor rather than the receipt path.
	CodeLabelInvalid = "LABEL_INVALID"

	// CodeLabelRequiresUnsupportedCapability is the 400 returned when
	// the label references a printer feature (currently only QR) the
	// configured label printer does NOT report via /capabilities. The
	// message carries the specific feature name so the web client can
	// surface "this template requires a printer with QR support."
	CodeLabelRequiresUnsupportedCapability = "LABEL_REQUIRES_UNSUPPORTED_CAPABILITY"

	// CodeLabelPrintFailed mirrors CodePrintFailed but for the
	// /print-label transport path. Kept distinct so dashboards can
	// chart the two pipelines separately.
	CodeLabelPrintFailed = "LABEL_PRINT_FAILED"

	// M13 print-verification hardening — /report-verified endpoint.
	//
	// CodeCloudUnreachable is the 502 returned when the loopback
	// /report-verified handler successfully receives the operator's
	// confirmation but the downstream cloud call to
	// /api/pos-agent/print-verified fails (cloud rejected the token,
	// network error, 5xx). Distinct from CodeInternal so the web
	// client + installer can decide whether to retry the cloud hop
	// without re-prompting the operator for the same confirmation.
	CodeCloudUnreachable = "CLOUD_UNREACHABLE"

	// Scale sync — POST /scale/sync-plu error codes.
	//
	// CodeNoScaleConfigured is the 503 returned when no scale is wired
	// (scale_ip/scale_port unset). Mirrors NO_LABEL_PRINTER_CONFIGURED.
	CodeNoScaleConfigured = "NO_SCALE_CONFIGURED"

	// CodeScaleOffline is the 503 returned when the configured scale
	// does not answer the reachability probe. Mirrors PRINTER_OFFLINE.
	CodeScaleOffline = "SCALE_OFFLINE"

	// CodeInvalidPluPayload is the 400 for a malformed /scale/sync-plu
	// body (bad JSON, no entries, over the LS2's 12000-PLU capacity).
	CodeInvalidPluPayload = "INVALID_PLU_PAYLOAD"

	// CodeScaleSyncFailed is the 502 returned when the scale session
	// itself fails (dial, timeout, protocol breakdown) — the sync is
	// idempotent, so the caller retries the whole payload. Per-PLU
	// rejections do NOT use this: they come back 200 with per-PLU
	// results. 502 per the CLOUD_UNREACHABLE downstream-hop precedent.
	CodeScaleSyncFailed = "SCALE_SYNC_FAILED"

	// M13 A.1 — JWT handshake auth codes.
	//
	// CodeAgentUnpaired is distinct from CodeNotPaired: NOT_PAIRED is
	// returned by the legacy requireTerminalToken middleware; AGENT_UNPAIRED
	// is the GET /handshake response when no terminal token is on disk to
	// sign with. Same root cause, separate code per the M13 A.1 task spec
	// so the web client can branch on "the handshake endpoint itself says
	// unpaired" vs "a protected endpoint rejected me."
	CodeAgentUnpaired = "AGENT_UNPAIRED"

	// First printer setup (simsim États G 14, 10 Nov 2026).
	CodePrinterListUnavailable   = "PRINTER_LIST_UNAVAILABLE"
	CodePrinterChoiceUnavailable = "PRINTER_CHOICE_UNAVAILABLE"
	CodePrinterUnknown           = "PRINTER_UNKNOWN"
	CodePrinterSettingInvalid    = "PRINTER_SETTING_INVALID"
	// The four JWT-verification failure codes. The requireAuth middleware
	// maps jwt.ErrMalformed → JWT_INVALID, jwt.ErrBadSignature →
	// SIGNATURE_INVALID, jwt.ErrExpired → JWT_EXPIRED, and does the
	// aud / iss policy checks itself → AUDIENCE_MISMATCH / ISSUER_MISMATCH.
	CodeJWTInvalid       = "JWT_INVALID"
	CodeJWTExpired       = "JWT_EXPIRED"
	CodeSignatureInvalid = "SIGNATURE_INVALID"
	CodeAudienceMismatch = "AUDIENCE_MISMATCH"
	CodeIssuerMismatch   = "ISSUER_MISMATCH"
)

type envelopeOK struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

type envelopeError struct {
	OK    bool         `json:"ok"`
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeOK serializes data inside an {ok:true,data:...} envelope.
func writeOK(w http.ResponseWriter, data any) {
	if data == nil {
		data = struct{}{}
	}
	writeJSON(w, http.StatusOK, envelopeOK{OK: true, Data: data})
}

// writeError serializes an {ok:false,error:{code,message}} envelope at status.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, envelopeError{
		OK:    false,
		Error: errorPayload{Code: code, Message: message},
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}
