package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karimkheirat/simsim-pos-agent/internal/api"
	"github.com/karimkheirat/simsim-pos-agent/internal/config"
)

func TestChooseReceiptPrinter_WritesBothFieldsAndAsksForARestart(t *testing.T) {
	dir := t.TempDir()
	activeConfigPath = filepath.Join(dir, "config.json")
	t.Cleanup(func() { activeConfigPath = ""; restartForPrinter = nil })
	restarted := make(chan struct{}, 1)
	restartForPrinter = func() { restarted <- struct{}{} }

	if err := chooseReceiptPrinter(api.PrinterChoice{Name: "XP-420B"}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(activeConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"receipt_printer_name": "XP-420B"`) || !strings.Contains(string(raw), `"printer_name": "XP-420B"`) {
		t.Fatalf("config %s", raw)
	}
	<-restarted
}

func TestChooseReceiptPrinter_SetsThePaperAndTheLanguage(t *testing.T) {
	activeConfigPath = filepath.Join(t.TempDir(), "config.json")
	t.Cleanup(func() { activeConfigPath = "" })
	load := func() config.Config {
		t.Helper()
		cfg, err := config.Load(activeConfigPath)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}

	if err := chooseReceiptPrinter(api.PrinterChoice{Name: "XP-420B", PaperWidthMM: 58, Language: "tspl"}); err != nil {
		t.Fatal(err)
	}
	if c := load(); c.PaperWidthMM != 58 || c.ReceiptPrinterLanguage != "tspl" || c.EffectiveReceiptWidthDots() != 384 {
		t.Fatalf("paper %d language %q", c.PaperWidthMM, c.ReceiptPrinterLanguage)
	}

	// An older web app sends the name alone: what was settled stays.
	if err := chooseReceiptPrinter(api.PrinterChoice{Name: "XP-420B"}); err != nil {
		t.Fatal(err)
	}
	if c := load(); c.PaperWidthMM != 58 || c.ReceiptPrinterLanguage != "tspl" {
		t.Fatalf("paper %d language %q", c.PaperWidthMM, c.ReceiptPrinterLanguage)
	}

	if err := chooseReceiptPrinter(api.PrinterChoice{Name: "XP-420B", PaperWidthMM: 72}); err == nil {
		t.Fatal("a width the config refuses must never be written")
	}
	if c := load(); c.PaperWidthMM != 58 {
		t.Fatalf("paper %d", c.PaperWidthMM)
	}
}
