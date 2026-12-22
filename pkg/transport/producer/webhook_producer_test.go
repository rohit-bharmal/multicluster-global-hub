// Copyright (c) 2026 Red Hat, Inc.
// Copyright Contributors to the Open Cluster Management project

package producer

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/stretchr/testify/require"

	"github.com/stolostron/multicluster-global-hub/pkg/transport"
)

type webhookRequestCapture struct {
	mu          sync.Mutex
	method      string
	contentType string
	body        []byte
}

func (c *webhookRequestCapture) record(r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.method = r.Method
	c.contentType = r.Header.Get("Content-Type")
	c.body = body
}

func (c *webhookRequestCapture) captured() (string, string, []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.method, c.contentType, c.body
}

func newWebhookTestEvent() cloudevents.Event {
	evt := cloudevents.NewEvent()
	evt.SetSource("hub1")
	evt.SetType("io.open-cluster-management.operator.multiclusterglobalhubs.event.managedcluster")
	_ = evt.SetData(cloudevents.ApplicationJSON, map[string]string{
		"eventNamespace": "cluster1",
		"message":        "Managed cluster cluster1 is available",
	})
	return evt
}

func serverCACertPEM(server *httptest.Server) string {
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: server.Certificate().Raw,
	}))
}

func TestWebhookProducerSendsStructuredCloudEvent(t *testing.T) {
	capture := &webhookRequestCapture{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capture.record(r)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	p, err := NewWebhookProducer(&transport.WebhookConfig{
		URL:    server.URL,
		CACert: serverCACertPEM(server),
	}, time.Second)
	require.NoError(t, err)

	evt := newWebhookTestEvent()
	require.NoError(t, p.SendEvent(context.Background(), evt))

	method, contentType, body := capture.captured()
	require.Equal(t, http.MethodPost, method)
	require.Equal(t, cloudevents.ApplicationCloudEventsJSON, contentType)

	var delivered map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &delivered))
	require.Equal(t, evt.Type(), delivered["type"])
	require.Equal(t, "hub1", delivered["source"])
	require.Contains(t, delivered, "data")
}

func TestWebhookProducerRejectsPlainHTPEndpoint(t *testing.T) {
	_, err := NewWebhookProducer(&transport.WebhookConfig{
		URL: "http://webhook.example.com/events",
	}, time.Second)
	require.Error(t, err)
	require.Contains(t, err.Error(), "TLS (https)")
}

func TestWebhookProducerFailsOnUntrustedServer(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// no ca.crt: the self-signed test certificate must not be trusted by the producer
	p, err := NewWebhookProducer(&transport.WebhookConfig{URL: server.URL}, time.Second)
	require.NoError(t, err)

	err = p.SendEvent(context.Background(), newWebhookTestEvent())
	require.Error(t, err)
}

func TestWebhookProducerFailsOnNonSuccessStatus(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	p, err := NewWebhookProducer(&transport.WebhookConfig{
		URL:    server.URL,
		CACert: serverCACertPEM(server),
	}, time.Second)
	require.NoError(t, err)

	err = p.SendEvent(context.Background(), newWebhookTestEvent())
	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected status")
}

func TestWebhookProducerInvalidConfig(t *testing.T) {
	_, err := NewWebhookProducer(nil, time.Second)
	require.Error(t, err)

	_, err = NewWebhookProducer(&transport.WebhookConfig{}, time.Second)
	require.Error(t, err)

	_, err = NewWebhookProducer(&transport.WebhookConfig{
		URL:    "https://webhook.example.com",
		CACert: "not-a-certificate",
	}, time.Second)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to append")

	_, err = NewWebhookProducer(&transport.WebhookConfig{
		URL:        "https://webhook.example.com",
		ClientCert: "client-cert-only",
	}, time.Second)
	require.Error(t, err)
	require.Contains(t, err.Error(), "client.crt and client.key must be set together")
}

func TestWebhookProducerReconnect(t *testing.T) {
	captureA := &webhookRequestCapture{}
	serverA := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captureA.record(r)
		w.WriteHeader(http.StatusOK)
	}))
	defer serverA.Close()

	captureB := &webhookRequestCapture{}
	serverB := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captureB.record(r)
		w.WriteHeader(http.StatusOK)
	}))
	defer serverB.Close()

	p, err := NewWebhookProducer(&transport.WebhookConfig{
		URL:    serverA.URL,
		CACert: serverCACertPEM(serverA),
	}, time.Second)
	require.NoError(t, err)

	require.NoError(t, p.SendEvent(context.Background(), newWebhookTestEvent()))
	_, _, bodyA := captureA.captured()
	require.NotEmpty(t, bodyA)

	// reconnect to a different endpoint
	require.NoError(t, p.Reconnect(&transport.TransportInternalConfig{
		TransportType:     string(transport.Webhook),
		WebhookCredential: &transport.WebhookConfig{URL: serverB.URL, CACert: serverCACertPEM(serverB)},
	}, ""))

	require.NoError(t, p.SendEvent(context.Background(), newWebhookTestEvent()))
	_, _, bodyB := captureB.captured()
	require.NotEmpty(t, bodyB)

	require.Error(t, p.Reconnect(&transport.TransportInternalConfig{}, ""))
}
