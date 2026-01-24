package ezpos_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	ezpos "github.com/mogilyoy/go-ezpos/client"
)

// getTerminalURL reads terminal URL from environment variable.
func getTerminalURL(t *testing.T) string {
	t.Helper()

	terminalURL := os.Getenv("EZPOS_TERMINAL_URL")
	if terminalURL == "" {
		t.Skip("EZPOS_TERMINAL_URL environment variable not set, skipping functional tests")
	}

	return terminalURL
}

// newTestClient creates a new client for functional tests.
func newTestClient(t *testing.T) *ezpos.Client {
	t.Helper()

	terminalURL := getTerminalURL(t)

	client, err := ezpos.NewClient(terminalURL)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	return client
}

// generateSaleID generates a unique sale ID for tests.
func generateSaleID() string {
	return fmt.Sprintf("test%d", time.Now().UnixNano())
}

// TestGetStatus tests the /status endpoint.
func TestGetStatus(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	res, err := client.GetStatus(ctx)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	switch v := res.(type) {
	case *ezpos.StatusResponse:
		t.Logf("Terminal status: %s", v.Status)
		t.Logf("Terminal S/N: %s", v.SSlashN)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Info: %s", info)
		}
		if lastOpID, ok := v.LastOpID.Get(); ok {
			t.Logf("Last operation ID: %s", lastOpID)
		}

		if v.Status != ezpos.StatusResponseStatusOk &&
			v.Status != ezpos.StatusResponseStatusBusy &&
			v.Status != ezpos.StatusResponseStatusFail {
			t.Errorf("unexpected status: %s", v.Status)
		}
	case *ezpos.GetStatusInternalServerError:
		t.Fatal("GetStatus returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", res)
	}
}

// TestCashlessSaleCardAndCancel tests creating a card payment and canceling it.
func TestCashlessSaleCardAndCancel(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	saleID := generateSaleID()
	t.Logf("Using sale ID: %s", saleID)

	// Step 1: Create a cashless sale by card
	saleReq := &ezpos.SaleRequest{
		ID:     saleID,
		Amount: 1.00, // Minimal amount for testing
	}

	saleRes, err := client.CashlessSaleCard(ctx, saleReq)
	if err != nil {
		t.Fatalf("CashlessSaleCard failed: %v", err)
	}

	switch v := saleRes.(type) {
	case *ezpos.SaleResponse:
		t.Logf("Sale response status: %s", v.Status)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Sale info: %s", info)
		}

		if v.Status != ezpos.SaleResponseStatusOk {
			t.Logf("Sale was not accepted (status: %s), skipping cancel test", v.Status)
			return
		}
	case *ezpos.CashlessSaleCardBadRequest:
		t.Fatal("CashlessSaleCard returned bad request")
	case *ezpos.CashlessSaleCardNotFound:
		t.Fatal("CashlessSaleCard returned not found")
	case *ezpos.CashlessSaleCardConflict:
		t.Log("CashlessSaleCard returned conflict - operation already exists")
		return
	case *ezpos.CashlessSaleCardInternalServerError:
		t.Fatal("CashlessSaleCard returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", saleRes)
	}

	// Give terminal some time to process
	time.Sleep(1 * time.Second)

	// Step 2: Cancel the sale
	cancelRes, err := client.CashlessSaleCancel(ctx, ezpos.CashlessSaleCancelParams{
		ID: saleID,
	})
	if err != nil {
		t.Fatalf("CashlessSaleCancel failed: %v", err)
	}

	switch v := cancelRes.(type) {
	case *ezpos.SaleResponse:
		t.Logf("Cancel response status: %s", v.Status)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Cancel info: %s", info)
		}
	case *ezpos.CashlessSaleCancelBadRequest:
		t.Error("CashlessSaleCancel returned bad request")
	case *ezpos.CashlessSaleCancelNotFound:
		t.Error("CashlessSaleCancel returned not found - operation not found")
	case *ezpos.CashlessSaleCancelForbidden:
		t.Log("CashlessSaleCancel returned forbidden - operation cannot be cancelled")
	case *ezpos.CashlessSaleCancelInternalServerError:
		t.Error("CashlessSaleCancel returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", cancelRes)
	}
}

// TestGetSaleStatus tests the /sale endpoint.
func TestGetSaleStatus(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	// First, create a sale to have something to check
	saleID := generateSaleID()
	t.Logf("Using sale ID: %s", saleID)

	// Create a sale
	saleReq := &ezpos.SaleRequest{
		ID:     saleID,
		Amount: 1.00,
	}

	saleRes, err := client.CashlessSaleCard(ctx, saleReq)
	if err != nil {
		t.Fatalf("CashlessSaleCard failed: %v", err)
	}

	switch v := saleRes.(type) {
	case *ezpos.SaleResponse:
		t.Logf("Sale created with status: %s", v.Status)
		if v.Status != ezpos.SaleResponseStatusOk {
			t.Logf("Sale was not accepted, but will try to get status anyway")
		}
	default:
		t.Logf("Sale creation returned: %T", saleRes)
	}

	// Give terminal some time
	time.Sleep(500 * time.Millisecond)

	// Get sale status
	statusRes, err := client.GetSaleStatus(ctx, ezpos.GetSaleStatusParams{
		ID: saleID,
	})
	if err != nil {
		t.Fatalf("GetSaleStatus failed: %v", err)
	}

	switch v := statusRes.(type) {
	case *ezpos.SaleStatusResponse:
		t.Logf("Sale status: %s", v.Status)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Info: %s", info)
		}
		if fiscalQr, ok := v.FiscalQr.Get(); ok {
			t.Logf("Fiscal QR: %s", fiscalQr)
		}
		if saleType, ok := v.Type.Get(); ok {
			t.Logf("Type: %s", saleType)
		}
		if slip, ok := v.Slip.Get(); ok {
			t.Logf("Slip received: %+v", slip)
		}
	case *ezpos.GetSaleStatusBadRequest:
		t.Error("GetSaleStatus returned bad request")
	case *ezpos.GetSaleStatusNotFound:
		t.Log("GetSaleStatus returned not found - sale not found (may be expected)")
	case *ezpos.GetSaleStatusInternalServerError:
		t.Error("GetSaleStatus returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", statusRes)
	}

	// Clean up: try to cancel the sale
	_, _ = client.CashlessSaleCancel(ctx, ezpos.CashlessSaleCancelParams{
		ID: saleID,
	})
}

// TestCashlessSaleCardAndFiscal tests creating a card payment and attempting fiscalization.
func TestCashlessSaleCardAndFiscal(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	saleID := generateSaleID()
	t.Logf("Using sale ID: %s", saleID)

	// Step 1: Create a cashless sale by card
	saleReq := &ezpos.SaleRequest{
		ID:     saleID,
		Amount: 1.00,
		Products: []ezpos.Product{
			{
				Name: "Test Product",
				ID:   1,
				Cost: 1.00,
			},
		},
	}

	saleRes, err := client.CashlessSaleCard(ctx, saleReq)
	if err != nil {
		t.Fatalf("CashlessSaleCard failed: %v", err)
	}

	switch v := saleRes.(type) {
	case *ezpos.SaleResponse:
		t.Logf("Sale response status: %s", v.Status)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Sale info: %s", info)
		}

		if v.Status != ezpos.SaleResponseStatusOk {
			t.Logf("Sale was not accepted (status: %s), skipping fiscal test", v.Status)
			return
		}
	case *ezpos.CashlessSaleCardBadRequest:
		t.Fatal("CashlessSaleCard returned bad request")
	case *ezpos.CashlessSaleCardNotFound:
		t.Fatal("CashlessSaleCard returned not found")
	case *ezpos.CashlessSaleCardConflict:
		t.Log("CashlessSaleCard returned conflict - operation already exists")
		return
	case *ezpos.CashlessSaleCardInternalServerError:
		t.Fatal("CashlessSaleCard returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", saleRes)
	}

	// Give terminal some time to process
	time.Sleep(1 * time.Second)

	// Step 2: Try to fiscalize (this may fail if sale is not completed)
	fiscalRes, err := client.AsyncFiscal(ctx, ezpos.AsyncFiscalParams{
		ID: saleID,
	})
	if err != nil {
		t.Fatalf("AsyncFiscal failed: %v", err)
	}

	switch v := fiscalRes.(type) {
	case *ezpos.FiscalResponse:
		t.Logf("Fiscal response status: %s", v.Status)
		if info, ok := v.Info.Get(); ok {
			t.Logf("Fiscal info: %s", info)
		}
	case *ezpos.AsyncFiscalBadRequest:
		t.Log("AsyncFiscal returned bad request")
	case *ezpos.AsyncFiscalNotFound:
		t.Log("AsyncFiscal returned not found - operation not found")
	case *ezpos.AsyncFiscalMethodNotAllowed:
		t.Log("AsyncFiscal returned not allowed - fiscalization not possible for this operation (expected if sale not completed)")
	case *ezpos.AsyncFiscalConflict:
		t.Log("AsyncFiscal returned conflict - operation already in fiscalization queue or fiscalized")
	case *ezpos.AsyncFiscalInternalServerError:
		t.Error("AsyncFiscal returned internal server error")
	default:
		t.Fatalf("unexpected response type: %T", fiscalRes)
	}

	// Clean up: try to cancel the sale
	_, _ = client.CashlessSaleCancel(ctx, ezpos.CashlessSaleCancelParams{
		ID: saleID,
	})
}

// TestIntegrationFlow runs a full integration test with all endpoints.
func TestIntegrationFlow(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	// Step 1: Check terminal status
	t.Run("CheckStatus", func(t *testing.T) {
		res, err := client.GetStatus(ctx)
		if err != nil {
			t.Fatalf("GetStatus failed: %v", err)
		}

		status, ok := res.(*ezpos.StatusResponse)
		if !ok {
			t.Fatalf("unexpected response type: %T", res)
		}

		t.Logf("Terminal status: %s, S/N: %s", status.Status, status.SSlashN)

		if status.Status == ezpos.StatusResponseStatusFail {
			t.Skip("Terminal is in fail state, skipping further tests")
		}
		if status.Status == ezpos.StatusResponseStatusBusy {
			t.Skip("Terminal is busy, skipping further tests")
		}
	})

	saleID := generateSaleID()

	// Step 2: Create sale
	t.Run("CreateSale", func(t *testing.T) {
		saleReq := &ezpos.SaleRequest{
			ID:     saleID,
			Amount: 1.00,
		}

		res, err := client.CashlessSaleCard(ctx, saleReq)
		if err != nil {
			t.Fatalf("CashlessSaleCard failed: %v", err)
		}

		t.Logf("Sale creation response: %T", res)
	})

	time.Sleep(500 * time.Millisecond)

	// Step 3: Check sale status
	t.Run("CheckSaleStatus", func(t *testing.T) {
		res, err := client.GetSaleStatus(ctx, ezpos.GetSaleStatusParams{
			ID: saleID,
		})
		if err != nil {
			t.Fatalf("GetSaleStatus failed: %v", err)
		}

		t.Logf("Sale status response: %T", res)
		if status, ok := res.(*ezpos.SaleStatusResponse); ok {
			t.Logf("Sale status: %s", status.Status)
		}
	})

	// Step 4: Cancel sale
	t.Run("CancelSale", func(t *testing.T) {
		res, err := client.CashlessSaleCancel(ctx, ezpos.CashlessSaleCancelParams{
			ID: saleID,
		})
		if err != nil {
			t.Fatalf("CashlessSaleCancel failed: %v", err)
		}

		t.Logf("Cancel response: %T", res)
	})
}
