package cli

import (
	"testing"

	"github.com/cbrand/vodafone-billing-downloader/invoice"
	"github.com/stretchr/testify/assert"
)

func TestGetLatestInvoice(t *testing.T) {
	old := &invoice.Invoice{Date: "2025-08-15"}
	latest := &invoice.Invoice{Date: "2025-09-15"}
	invoices := &invoice.InvoiceOverview{Data: map[invoice.ContractID]*invoice.InvoiceList{
		invoice.ContractID("contract-a"): {
			Invoices: []*invoice.Invoice{latest},
		},
		invoice.ContractID("contract-b"): {
			Invoices: []*invoice.Invoice{old},
		},
	}}

	customerID, result := getLatestInvoice(invoices)

	assert.Equal(t, invoice.ContractID("contract-a"), customerID)
	assert.Same(t, latest, result)
}

func TestGetLatestInvoiceWithUnparsedDates(t *testing.T) {
	old := &invoice.Invoice{Date: "September 2025"}
	latest := &invoice.Invoice{Date: "October 2025"}
	invoices := &invoice.InvoiceOverview{Data: map[invoice.ContractID]*invoice.InvoiceList{
		invoice.ContractID("contract-a"): {
			Invoices: []*invoice.Invoice{old, latest},
		},
	}}

	_, result := getLatestInvoice(invoices)

	assert.Same(t, latest, result)
}

func TestGetLatestInvoiceReturnsNilForEmptyOverview(t *testing.T) {
	invoices := &invoice.InvoiceOverview{Data: map[invoice.ContractID]*invoice.InvoiceList{}}

	_, result := getLatestInvoice(invoices)

	assert.Nil(t, result)
}

func TestIsInvoiceDocument(t *testing.T) {
	assert.True(t, isInvoiceDocument(&invoice.InvoiceDocument{Category: "invoice"}))
	assert.False(t, isInvoiceDocument(&invoice.InvoiceDocument{Category: "detailedItems"}))
	assert.False(t, isInvoiceDocument(nil))
}

func TestCountInvoiceDocuments(t *testing.T) {
	invoices := &invoice.InvoiceOverview{Data: map[invoice.ContractID]*invoice.InvoiceList{
		invoice.ContractID("contract-a"): {
			Invoices: []*invoice.Invoice{
				{
					Date: "2025-09-15",
					Documents: []*invoice.InvoiceDocument{
						{Category: "invoice"},
						{Category: "detailedItems"},
					},
				},
				{
					Date: "2025-10-15",
					Documents: []*invoice.InvoiceDocument{
						{Category: "invoice"},
					},
				},
			},
		},
	}}

	assert.Equal(t, 2, countInvoiceDocuments(invoices, false))
	assert.Equal(t, 1, countInvoiceDocuments(invoices, true))
}
