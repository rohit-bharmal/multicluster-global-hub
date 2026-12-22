package config

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/kustomize/kyaml/yaml"

	"github.com/stolostron/multicluster-global-hub/pkg/transport"
	"github.com/stolostron/multicluster-global-hub/pkg/utils"
)

// GetWebhookConnBySecret parses the webhook delivery configuration from the
// `webhook.yaml` entry of the transport secret. The URL must be a TLS (https)
// endpoint; the optional certificates authenticate the connection: ca.crt
// verifies the webhook server and client.crt/client.key identify the agent
// to servers that require mutual TLS.
func GetWebhookConnBySecret(transportSecret *corev1.Secret, c client.Client) (*transport.WebhookConfig, error) {
	webhookYaml, ok := transportSecret.Data["webhook.yaml"]
	if !ok {
		return nil, fmt.Errorf("must set the `webhook.yaml` in the transport secret(%s)", transportSecret.Name)
	}
	conn := &transport.WebhookConfig{}
	if err := yaml.Unmarshal(webhookYaml, conn); err != nil {
		return nil, fmt.Errorf("failed to unmarshal webhook config to transport credentail: %w", err)
	}
	if conn.URL == "" {
		return nil, fmt.Errorf("the `url` in the `webhook.yaml` of the transport secret(%s) must not be empty",
			transportSecret.Name)
	}

	err := utils.DecodeTransportCertificate(transportSecret.Namespace, c, conn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the cert credentail: %w", err)
	}
	return conn, nil
}
