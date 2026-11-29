package cli

import (
	"fmt"
	"os"
	"path"
	"time"

	"github.com/cbrand/vodafone-billing-downloader/invoice"
	"github.com/cbrand/vodafone-billing-downloader/login"
	"github.com/schollz/progressbar/v3"
	"github.com/urfave/cli/v2"
)

var DumpInvoicesCommand = &cli.Command{
	Name:  "dump",
	Usage: "Dump all invoices to the specified directory.",
	Flags: []cli.Flag{
		FlagUsername,
		FlagPassword,
		FlagDirectory,
		FlagLatest,
		FlagInvoicesOnly,
	},
	Action: func(c *cli.Context) error {
		return DumpInvoice(
			c.String(FlagUsername.Name),
			c.String(FlagPassword.Name),
			c.Path(FlagDirectory.Name),
			c.Bool(FlagLatest.Name),
			c.Bool(FlagInvoicesOnly.Name),
		)
	},
}

func DumpInvoice(username string, password string, directory string, latestOnlyAndInvoicesOnly ...bool) error {
	fmt.Println("Logging in")
	loginData, err := login.Do(username, password)
	if err != nil {
		fmt.Println("Login failed")
		return err
	}

	fmt.Println("Retrieving user info")
	userInfo, err := login.GetUserInfo(loginData)
	if err != nil {
		fmt.Println("Retrieving user info failed")
		return err
	}

	fmt.Println("Retrieving invoices")
	invoices, err := invoice.List(userInfo, loginData)
	if err != nil {
		fmt.Println("Retrieving invoices failed")
		return err
	}

	latest := len(latestOnlyAndInvoicesOnly) > 0 && latestOnlyAndInvoicesOnly[0]
	invoicesOnly := len(latestOnlyAndInvoicesOnly) > 1 && latestOnlyAndInvoicesOnly[1]
	numDocuments := invoices.GetNumDocuments()
	var latestCustomerID invoice.ContractID
	var latestInvoice *invoice.Invoice
	if latest {
		latestCustomerID, latestInvoice = getLatestInvoice(invoices)
		if latestInvoice == nil {
			fmt.Println("Found 0 documents")
			return nil
		}
		numDocuments = latestInvoice.GetNumDocuments()
	}
	if invoicesOnly {
		numDocuments = countInvoiceDocuments(invoices, latest)
	}
	fmt.Printf("Found %d documents\n", numDocuments)
	progress := progressbar.Default(int64(numDocuments))
	os.MkdirAll(directory, os.ModePerm)

	for customerID, invoiceList := range invoices.Data {
		for _, invoice := range invoiceList.Invoices {
			if latest && (customerID != latestCustomerID || invoice != latestInvoice) {
				continue
			}
			for _, document := range invoice.Documents {
				if invoicesOnly && !isInvoiceDocument(document) {
					continue
				}
				documentData, err := document.Download(loginData)
				if err != nil {
					return err
				}
				targetPath := path.Join(directory, fmt.Sprintf("%s-%s-%s.pdf", customerID, invoice.Date, document.DocumentID))

				payload, err := documentData.Bytes()
				if err != nil {
					fmt.Println("Could not extract document data")
					return err
				}
				err = os.WriteFile(targetPath, payload, os.ModePerm)
				if err != nil {
					fmt.Println("Could not write document data")
					return err
				}
				progress.Add(1)
			}
		}
	}

	return nil
}

func isInvoiceDocument(document *invoice.InvoiceDocument) bool {
	return document != nil && document.Category == "invoice"
}

func countInvoiceDocuments(invoices *invoice.InvoiceOverview, latestOnly bool) int {
	count := 0
	latestCustomerID, latestInvoice := getLatestInvoice(invoices)

	for customerID, invoiceList := range invoices.Data {
		for _, candidate := range invoiceList.Invoices {
			if candidate == nil {
				continue
			}
			if latestOnly && (customerID != latestCustomerID || candidate != latestInvoice) {
				continue
			}
			for _, document := range candidate.Documents {
				if isInvoiceDocument(document) {
					count++
				}
			}
		}
	}
	return count
}

func getLatestInvoice(invoices *invoice.InvoiceOverview) (invoice.ContractID, *invoice.Invoice) {
	var latestCustomerID invoice.ContractID
	var latestInvoice *invoice.Invoice
	var latestDate time.Time
	foundParsedDate := false

	for customerID, invoiceList := range invoices.Data {
		for _, candidate := range invoiceList.Invoices {
			if candidate == nil {
				continue
			}

			candidateDate, candidateHasParsedDate := parseInvoiceDate(candidate.Date)
			if latestInvoice == nil ||
				candidateHasParsedDate && (!foundParsedDate ||
					candidateDate.After(latestDate)) ||
				!candidateHasParsedDate && !foundParsedDate &&
					candidate.Date > latestInvoice.Date {
				latestCustomerID = customerID
				latestInvoice = candidate
				latestDate = candidateDate
				foundParsedDate = candidateHasParsedDate
			}
		}
	}

	return latestCustomerID, latestInvoice
}

func parseInvoiceDate(value string) (time.Time, bool) {
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"02.01.2006",
		"2006-01-02T15:04:05",
		"January 2006",
		"02 January 2006",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}
