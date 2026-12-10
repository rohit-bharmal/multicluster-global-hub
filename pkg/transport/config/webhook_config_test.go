package config

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func newFakeClient(t *testing.T) *fake.ClientBuilder {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	return fake.NewClientBuilder().WithScheme(scheme)
}

func TestGetWebhookConnBySecret(t *testing.T) {
	caCert := "-----BEGIN CERTIFICATE-----\nwebhook-ca\n-----END CERTIFICATE-----"
	webhookYaml := "url: https://webhook.example.com/events\n" +
		"ca.crt: " + base64.StdEncoding.EncodeToString([]byte(caCert)) + "\n"
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "transport-config"},
		Data:       map[string][]byte{"webhook.yaml": []byte(webhookYaml)},
	}

	conn, err := GetWebhookConnBySecret(secret, newFakeClient(t).Build())
	require.NoError(t, err)
	require.Equal(t, "https://webhook.example.com/events", conn.URL)
	// the certificate is base64-decoded in the final config
	require.Equal(t, caCert, conn.CACert)
}

func TestGetWebhookConnBySecretMissingYaml(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "transport-config"},
		Data:       map[string][]byte{"kafka.yaml": []byte("bootstrap.server: localhost:9092")},
	}

	_, err := GetWebhookConnBySecret(secret, newFakeClient(t).Build())
	require.Error(t, err)
	require.Contains(t, err.Error(), "must set the `webhook.yaml`")
}

func TestGetWebhookConnBySecretEmptyURL(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "transport-config"},
		Data:       map[string][]byte{"webhook.yaml": []byte("ca.crt: not-empty")},
	}

	_, err := GetWebhookConnBySecret(secret, newFakeClient(t).Build())
	require.Error(t, err)
	require.Contains(t, err.Error(), "`url`")
}

func TestGetWebhookConnBySecretFromReferencedSecret(t *testing.T) {
	webhookYaml := "url: https://webhook.example.com/events\nca.secret: webhook-ca\n"
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "transport-config"},
		Data:       map[string][]byte{"webhook.yaml": []byte(webhookYaml)},
	}
	caSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "webhook-ca"},
		Data:       map[string][]byte{"ca.crt": []byte("ca-cert-data")},
	}

	fakeClient := newFakeClient(t).WithRuntimeObjects(caSecret).Build()
	conn, err := GetWebhookConnBySecret(secret, fakeClient)
	require.NoError(t, err)
	require.Equal(t, "ca-cert-data", conn.CACert)
	require.True(t, conn.ClientCert == "" && conn.ClientKey == "")
}
