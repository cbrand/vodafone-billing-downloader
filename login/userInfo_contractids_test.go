package login

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetAllContractIDsUsesBroadbandCustomerURN(t *testing.T) {
	raw := `[
		{
			"userAssets": [
				{
					"id": "urn:vf-de-dxl-tmf:vf:mobile:msisdn:491726438671",
					"assetType": "Mobile",
					"externalIdentifier": [{"id":"110614480","type":"customerNumber"}]
				},
				{
					"id": "urn:vf-de-dxl-tmf:kd:cable:can:932932617",
					"assetType": "Broadband",
					"relatedAsset": [
						{"id":"urn:vf-de-dxl-tmf:kd:cable:can:932932617"}
					]
				}
			]
		}
	]`

	var info UserInfo
	err := json.Unmarshal([]byte(raw), &info)
	assert.NoError(t, err)

	assert.Equal(t, []string{"urn:vf-de-dxl-tmf:kd:cable:can:932932617"}, info.GetAllContractIDs())
	assert.Equal(t, "urn:vf-de-dxl-tmf:kd:cable:can:932932617", info.GetActiveContractCableID())
}

func TestGetAllContractIDsReturnsEmptyWithoutBroadbandAssets(t *testing.T) {
	raw := `[
		{
			"userAssets": [
				{
					"id": "urn:vf-de-dxl-tmf:vf:mobile:msisdn:491726438671",
					"assetType": "Mobile",
					"externalIdentifier": [{"id":"110614480","type":"customerNumber"}]
				}
			]
		}
	]`

	var info UserInfo
	err := json.Unmarshal([]byte(raw), &info)
	assert.NoError(t, err)
	assert.Empty(t, info.GetAllContractIDs())
}
