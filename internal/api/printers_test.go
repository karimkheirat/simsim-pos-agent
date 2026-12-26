package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/karimkheirat/simsim-pos-agent/internal/printer"
)

func printerTestConfig(list func() ([]printer.Installed, error), choose func(PrinterChoice) error) Config {
	return Config{
		ListenAddr:               "127.0.0.1:0",
		AllowedOrigins:           []string{"https://allowed.example"},
		Version:                  "test-1.0.0",
		Logger:                   discardLogger(),
		Secrets:                  pairedSecrets(),
		IdempotencyTTL:           time.Hour,
		IdempotencySweepInterval: time.Hour,
		ListPrinters:             list,
		ChooseReceiptPrinter:     choose,
	}
}

var twoPrinters = func() ([]printer.Installed, error) {
	return []printer.Installed{{Name: "XP-420B", Driver: "XP-420B", Port: "USB001"}, {Name: "EPSON TM-T20III", Port: "ESDPRT001"}}, nil
}

func TestPrinters_ListsWhatWindowsKnowsAndTheCurrentOne(t *testing.T) {
	_, ts := newTestServerWith(t, &fakePrinter{name: "XP-420B", reachable: true}, printerTestConfig(twoPrinters, nil))
	resp := authGet(t, ts, "/printers")
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), `"current":"XP-420B"`) || !strings.Contains(string(b), "EPSON TM-T20III") {
		t.Fatalf("body %s", b)
	}
}

func TestPrinters_UnavailableWithoutAListing(t *testing.T) {
	_, ts := newTestServerWith(t, &fakePrinter{name: "x", reachable: true}, printerTestConfig(nil, nil))
	resp := authGet(t, ts, "/printers")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestChoosePrinter_TakesOnlyAListedPrinter(t *testing.T) {
	chosen := ""
	choose := func(c PrinterChoice) error { chosen = c.Name; return nil }
	_, ts := newTestServerWith(t, &fakePrinter{name: "x", reachable: true}, printerTestConfig(twoPrinters, choose))

	resp := authPost(t, ts, "/printer", strings.NewReader(`{"name":"AnyDesk Printer"}`))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || chosen != "" {
		t.Fatalf("an unlisted printer must be refused: %d %q", resp.StatusCode, chosen)
	}

	resp = authPost(t, ts, "/printer", strings.NewReader(`{"name":"EPSON TM-T20III"}`))
	defer resp.Body.Close()
	var env struct {
		Data struct {
			Chosen     string `json:"chosen"`
			Restarting bool   `json:"restarting"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&env)
	if resp.StatusCode != 200 || chosen != "EPSON TM-T20III" || !env.Data.Restarting {
		t.Fatalf("status %d chosen %q env %+v", resp.StatusCode, chosen, env)
	}
}

func TestChoosePrinter_SaysWhenItCannotWrite(t *testing.T) {
	choose := func(PrinterChoice) error { return errors.New("disk full") }
	_, ts := newTestServerWith(t, &fakePrinter{name: "x", reachable: true}, printerTestConfig(twoPrinters, choose))
	resp := authPost(t, ts, "/printer", strings.NewReader(`{"name":"XP-420B"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestPrinters_RequireAuth(t *testing.T) {
	_, ts := newTestServerWith(t, &fakePrinter{name: "x", reachable: true}, printerTestConfig(twoPrinters, nil))
	resp, err := http.Get(ts.URL + "/printers")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestPrinters_SaysThePaperAndTheLanguageInUse(t *testing.T) {
	cfg := printerTestConfig(twoPrinters, nil)
	cfg.PaperWidthMM, cfg.ReceiptPrinterLanguage = 58, "tspl"
	_, ts := newTestServerWith(t, &fakePrinter{name: "XP-420B", reachable: true}, cfg)
	resp := authGet(t, ts, "/printers")
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), `"paper_width_mm":58`) || !strings.Contains(string(b), `"language":"tspl"`) {
		t.Fatalf("body %s", b)
	}
}

func TestChoosePrinter_TakesThePaperAndTheLanguage(t *testing.T) {
	var got PrinterChoice
	calls := 0
	choose := func(c PrinterChoice) error { got = c; calls++; return nil }
	_, ts := newTestServerWith(t, &fakePrinter{name: "x", reachable: true}, printerTestConfig(twoPrinters, choose))

	resp := authPost(t, ts, "/printer", strings.NewReader(`{"name":"XP-420B","paper_width_mm":58,"language":"tspl"}`))
	resp.Body.Close()
	if resp.StatusCode != 200 || got != (PrinterChoice{Name: "XP-420B", PaperWidthMM: 58, Language: "tspl"}) {
		t.Fatalf("status %d got %+v", resp.StatusCode, got)
	}

	for _, body := range []string{`{"name":"XP-420B","paper_width_mm":72}`, `{"name":"XP-420B","language":"zpl"}`} {
		resp = authPost(t, ts, "/printer", strings.NewReader(body))
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || calls != 1 {
			t.Fatalf("%s: status %d calls %d", body, resp.StatusCode, calls)
		}
	}
}
