package accesscheck

const accessProviderType = "ucloud"

type accessConfig struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey string `json:"privateKey"`
	ProjectId  string `json:"projectId,omitempty"`
}
