package clients

import (
	"encoding/json"

	"github.com/pkg/errors"
)

// credentials is the format of the credentials referenced by a ProviderConfig.
// The keys are the arguments of the Terraform provider.
type credentials struct {
	URL                       string         `json:"url"`
	ServiceAccount            string         `json:"service_account"`
	ServiceKey                string         `json:"service_key"`
	WorkloadIdentityEmail     string         `json:"workload_identity_email"`
	WorkloadIdentityToken     string         `json:"workload_identity_token"`
	WorkloadIdentityTokenFile string         `json:"workload_identity_token_file"`
	CustomHeader              []customHeader `json:"custom_header"`
}

type customHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (c *credentials) validate() error {
	if c.URL == "" {
		return errors.New("credentials must contain url")
	}
	if err := c.validateCustomHeader(); err != nil {
		return err
	}
	service := c.ServiceAccount != "" || c.ServiceKey != ""
	workload := c.WorkloadIdentityEmail != "" || c.WorkloadIdentityToken != "" || c.WorkloadIdentityTokenFile != ""
	switch {
	case service && workload:
		return errors.New("credentials must contain either a service account or a workload identity, not both")
	case service:
		return c.validateServiceAccount()
	case workload:
		return c.validateWorkloadIdentity()
	}
	return errors.New("credentials must contain a service account or a workload identity")
}

func (c *credentials) validateCustomHeader() error {
	for _, h := range c.CustomHeader {
		if h.Name == "" {
			return errors.New("each custom_header in credentials must have a name")
		}
	}
	return nil
}

func (c *credentials) validateServiceAccount() error {
	if c.ServiceAccount == "" || c.ServiceKey == "" {
		return errors.New("credentials must contain both service_account and service_key")
	}
	return nil
}

func (c *credentials) validateWorkloadIdentity() error {
	if c.WorkloadIdentityEmail == "" {
		return errors.New("credentials must contain workload_identity_email")
	}
	if (c.WorkloadIdentityToken == "") == (c.WorkloadIdentityTokenFile == "") {
		return errors.New("credentials must contain exactly one of workload_identity_token and workload_identity_token_file")
	}
	return nil
}

// providerConfiguration converts the credentials in JSON format to the
// configuration of the Terraform provider.
func providerConfiguration(data []byte) (map[string]any, error) {
	c := credentials{}
	if err := json.Unmarshal(data, &c); err != nil {
		// The error is not wrapped, because it may contain parts of the input.
		return nil, errors.New(errUnmarshalCredentials)
	}
	if err := c.validate(); err != nil {
		return nil, err
	}

	cfg := map[string]any{}
	for k, v := range map[string]string{
		"url":                          c.URL,
		"service_account":              c.ServiceAccount,
		"service_key":                  c.ServiceKey,
		"workload_identity_email":      c.WorkloadIdentityEmail,
		"workload_identity_token":      c.WorkloadIdentityToken,
		"workload_identity_token_file": c.WorkloadIdentityTokenFile,
	} {
		if v != "" {
			cfg[k] = v
		}
	}
	if len(c.CustomHeader) > 0 {
		headers := make([]any, 0, len(c.CustomHeader))
		for _, h := range c.CustomHeader {
			headers = append(headers, map[string]any{"name": h.Name, "value": h.Value})
		}
		cfg["custom_header"] = headers
	}
	return cfg, nil
}
