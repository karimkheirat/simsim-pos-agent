package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// printersResponse is GET /printers: the printers Windows knows (virtual ones
// dropped) and the one this agent prints receipts on now ("" when none).
type printersResponse struct {
	Printers any    `json:"printers"`
	Current  string `json:"current"`
	// How receipts are laid out on it now. Their presence also tells the web
	// app that POST /printer takes them (0.3.19 and later).
	PaperWidthMM int    `json:"paper_width_mm"`
	Language     string `json:"language"`
}

// handlePrinters lists the printers for the web app's first setup (simsim
// États G 14, 10 Nov 2026): "Recherche…", then the shop picks one.
func (s *Server) handlePrinters(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.ListPrinters == nil {
		writeError(w, http.StatusServiceUnavailable, CodePrinterListUnavailable, "printer listing unavailable")
		return
	}
	list, err := s.cfg.ListPrinters()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, CodePrinterListUnavailable, err.Error())
		return
	}
	current := ""
	if s.receiptPrinter != nil {
		current = s.receiptPrinter.Name()
	}
	paper, language := s.cfg.PaperWidthMM, s.cfg.ReceiptPrinterLanguage
	if paper == 0 {
		paper = 80
	}
	if language == "" {
		language = "escpos"
	}
	writeOK(w, printersResponse{Printers: list, Current: current, PaperWidthMM: paper, Language: language})
}

// PrinterChoice is what the shop settled for its receipt printer: which one,
// the width of its paper and the command language it understands. A zero width
// or an empty language leaves that setting as it is.
type PrinterChoice struct {
	Name         string `json:"name"`
	PaperWidthMM int    `json:"paper_width_mm"`
	Language     string `json:"language"`
}

func (c PrinterChoice) valid() bool {
	paper := c.PaperWidthMM == 0 || c.PaperWidthMM == 58 || c.PaperWidthMM == 80
	language := c.Language == "" || c.Language == "escpos" || c.Language == "tspl"
	return paper && language
}

// handleChoosePrinter records the shop's pick and restarts the agent so it
// prints there. Only a printer Windows lists is accepted. The answer goes out
// before the restart; the web app waits for /health, then prints its test.
func (s *Server) handleChoosePrinter(w http.ResponseWriter, r *http.Request) {
	if s.cfg.ChooseReceiptPrinter == nil || s.cfg.ListPrinters == nil {
		writeError(w, http.StatusServiceUnavailable, CodePrinterChoiceUnavailable, "printer choice unavailable")
		return
	}
	var req PrinterChoice
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, CodePrinterUnknown, "a printer name is required")
		return
	}
	if !req.valid() {
		writeError(w, http.StatusBadRequest, CodePrinterSettingInvalid, "paper_width_mm is 58 or 80, language is escpos or tspl")
		return
	}
	list, err := s.cfg.ListPrinters()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, CodePrinterListUnavailable, err.Error())
		return
	}
	known := false
	for _, p := range list {
		if p.Name == req.Name {
			known = true
			break
		}
	}
	if !known {
		writeError(w, http.StatusBadRequest, CodePrinterUnknown, "not a printer Windows lists")
		return
	}
	if err := s.cfg.ChooseReceiptPrinter(req); err != nil {
		writeError(w, http.StatusInternalServerError, CodeInternal, err.Error())
		return
	}
	writeOK(w, map[string]any{"chosen": req.Name, "restarting": true})
}
