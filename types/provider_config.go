package types

type ProviderConfig struct {
	Aws        *AwsProviderConfig        `json:"aws,omitempty"`
	Gcp        *GcpProviderConfig        `json:"gcp,omitempty"`
	Azure      *AzureProviderConfig      `json:"azure,omitempty"`
	Cloudflare *CloudflareProviderConfig `json:"cloudflare,omitempty"`
}

type AwsProviderConfig struct {
	ProviderName string `json:"providerName"`
	Region       string `json:"region"`
}

type GcpProviderConfig struct {
	ProviderName string `json:"providerName"`
	Region       string `json:"region"`
	Zone         string `json:"zone"`
}

type AzureProviderConfig struct {
	ProviderName string `json:"providerName"`
	Location     string `json:"location"`
}

// CloudflareProviderConfig has no region or location because Cloudflare accounts are global
type CloudflareProviderConfig struct {
	ProviderName string `json:"providerName"`
}
