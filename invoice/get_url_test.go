package invoice

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvoiceURLForUsesFullCustomerURN(t *testing.T) {
	url := invoiceURLFor(ContractID("urn:vf-de-dxl-tmf:kd:cable:can:932932617"))
	assert.Equal(t, "https://api.vodafone.de/meinvodafone/v2/customer/urn:vf-de-dxl-tmf:kd:cable:can:932932617/invoice", url)
}
