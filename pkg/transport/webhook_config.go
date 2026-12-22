package transport

import (
	"sigs.k8s.io/kustomize/kyaml/yaml"
)

// WebhookConfig specifies the configuration for delivering events to a customer
// webhook endpoint. The first version only supports TLS (https) endpoints.
// It follows the same secret-based credential layout as KafkaConfig and
// RestfulConfig: the certificate can be embedded directly (base64 encoded in
// webhook.yaml) or referenced via the ca.secret/client.secret entries that
// point to secrets with the same keys as the ones generated for the kafka
// transport.
type WebhookConfig struct {
	URL              string `yaml:"url"`
	CACert           string `yaml:"ca.crt,omitempty"`
	ClientCert       string `yaml:"client.crt,omitempty"`
	ClientKey        string `yaml:"client.key,omitempty"`
	CASecretName     string `yaml:"ca.secret,omitempty"`
	ClientSecretName string `yaml:"client.secret,omitempty"`
}

// YamlMarshal marshals the webhook connection credential object, rawCert
// specifies whether to keep the cert in the data directly
func (k *WebhookConfig) YamlMarshal(rawCert bool) ([]byte, error) {
	copy := k.DeepCopy()
	if rawCert {
		copy.CASecretName = ""
		copy.ClientSecretName = ""
	} else {
		copy.CACert = ""
		copy.ClientCert = ""
		copy.ClientKey = ""
	}
	bytes, err := yaml.Marshal(copy)
	return bytes, err
}

func (k *WebhookConfig) DeepCopy() *WebhookConfig {
	return &WebhookConfig{
		URL:              k.URL,
		CACert:           k.CACert,
		ClientCert:       k.ClientCert,
		ClientKey:        k.ClientKey,
		CASecretName:     k.CASecretName,
		ClientSecretName: k.ClientSecretName,
	}
}

func (k *WebhookConfig) GetCACert() string {
	return k.CACert
}

func (k *WebhookConfig) SetCACert(cert string) {
	k.CACert = cert
}

func (k *WebhookConfig) GetClientCert() string {
	return k.ClientCert
}

func (k *WebhookConfig) SetClientCert(cert string) {
	k.ClientCert = cert
}

func (k *WebhookConfig) GetClientKey() string {
	return k.ClientKey
}

func (k *WebhookConfig) SetClientKey(key string) {
	k.ClientKey = key
}

func (k *WebhookConfig) GetCASecretName() string {
	return k.CASecretName
}

func (k *WebhookConfig) GetClientSecretName() string {
	return k.ClientSecretName
}
