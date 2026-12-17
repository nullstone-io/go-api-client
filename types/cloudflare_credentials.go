package types

const (
	CloudflareAuthTypeApiToken = "apiToken"
)

type CloudflareCredentials struct {
	AuthType string `json:"authType"`
	// ApiToken is an account-owned Cloudflare API token
	ApiToken string `json:"apiToken"`
}
