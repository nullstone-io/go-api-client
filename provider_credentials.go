package api

import (
	"context"
	"encoding/json"
	"fmt"
	"gopkg.in/nullstone-io/go-api-client.v0/response"
	"net/http"
)

type ProviderCredentials struct {
	Client *Client
}

func (s ProviderCredentials) path(providerName string) string {
	return fmt.Sprintf("orgs/%s/providers/%s/credentials", s.Client.Config.OrgName, providerName)
}

// Update - PUT /orgs/:orgName/providers/:name/credentials
func (s ProviderCredentials) Update(ctx context.Context, providerName string, credentials interface{}) (*json.RawMessage, error) {
	rawPayload, _ := json.Marshal(credentials)
	res, err := s.Client.Do(ctx, http.MethodPut, s.path(providerName), nil, nil, json.RawMessage(rawPayload))
	if err != nil {
		return nil, err
	}

	var updatedCreds json.RawMessage
	if err := response.ReadJson(res, &updatedCreds); response.IsNotFoundError(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &updatedCreds, nil
}
