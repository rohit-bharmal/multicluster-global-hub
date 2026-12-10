// Copyright (c) 2026 Red Hat, Inc.
// Copyright Contributors to the Open Cluster Management project

package producer

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
	"go.uber.org/zap"

	"github.com/stolostron/multicluster-global-hub/pkg/logger"
	"github.com/stolostron/multicluster-global-hub/pkg/transport"
)

// DefaultWebhookTimeout is the default request timeout when delivering an event
// to a webhook endpoint.
const DefaultWebhookTimeout = 30 * time.Second

// WebhookProducer is a transport.Producer that delivers each event to a
// customer webhook endpoint. Only TLS (https) endpoints are supported. Every
// event is posted as a structured CloudEvent with the
// `application/cloudevents+json` content type, and the webhook must answer
// with a 2xx status code for the delivery to be considered successful.
type WebhookProducer struct {
	log     *zap.SugaredLogger
	url     string
	timeout time.Duration
	client  *http.Client
	sendMu  sync.Mutex
}

func NewWebhookProducer(webhookConfig *transport.WebhookConfig, timeout time.Duration) (*WebhookProducer, error) {
	if webhookConfig == nil {
		return nil, fmt.Errorf("the webhook config must not be nil")
	}
	if timeout <= 0 {
		timeout = DefaultWebhookTimeout
	}
	p := &WebhookProducer{
		log:     logger.ZapLogger("webhook-producer"),
		timeout: timeout,
	}
	if err := p.initClient(webhookConfig); err != nil {
		return nil, err
	}
	return p, nil
}

// SendEvent posts the event to the webhook endpoint in the structured
// CloudEvents content mode.
func (p *WebhookProducer) SendEvent(ctx context.Context, evt cloudevents.Event) error {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()

	payload, err := evt.MarshalJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal the event to a structured cloudevent: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to build the webhook request: %w", err)
	}
	req.Header.Set("Content-Type", cloudevents.ApplicationCloudEventsJSON)

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send the event to the webhook(%s): %w", p.url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	// drain the body to allow the connection to be reused
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode < http.StatusOK || resp.StatusCode > 299 {
		return fmt.Errorf("the webhook(%s) returned an unexpected status: %s", p.url, resp.Status)
	}

	p.log.Debugw("sent the event to the webhook",
		"url", p.url,
		"type", evt.Type(),
		"id", evt.ID())
	return nil
}

// Reconnect closes the previous producer state and init a new producer based
// on the given transport config. The topic parameter is ignored: a webhook has
// no topic equivalent, all events are delivered to the same endpoint.
func (p *WebhookProducer) Reconnect(config *transport.TransportInternalConfig, _ string) error {
	if config == nil || config.WebhookCredential == nil {
		return fmt.Errorf("the webhook credential in the transport config must not be nil")
	}
	return p.initClient(config.WebhookCredential)
}

// initClient validates the webhook config and builds the HTTPS client.
func (p *WebhookProducer) initClient(webhookConfig *transport.WebhookConfig) error {
	endpoint, err := url.Parse(webhookConfig.URL)
	if err != nil {
		return fmt.Errorf("failed to parse the webhook url: %w", err)
	}
	if endpoint.Scheme != string(transport.Webhook) && endpoint.Scheme != "https" {
		return fmt.Errorf("the webhook url(%s) must be a TLS (https) endpoint, got scheme: %s",
			webhookConfig.URL, endpoint.Scheme)
	}

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	if webhookConfig.CACert != "" {
		caPool := x509.NewCertPool()
		if !caPool.AppendCertsFromPEM([]byte(webhookConfig.CACert)) {
			return fmt.Errorf("failed to append the webhook ca.crt to the certificate pool")
		}
		tlsConfig.RootCAs = caPool
	}
	if webhookConfig.ClientCert != "" || webhookConfig.ClientKey != "" {
		if webhookConfig.ClientCert == "" || webhookConfig.ClientKey == "" {
			return fmt.Errorf("the webhook client.crt and client.key must be set together")
		}
		clientCert, err := tls.X509KeyPair([]byte(webhookConfig.ClientCert), []byte(webhookConfig.ClientKey))
		if err != nil {
			return fmt.Errorf("failed to load the webhook client certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{clientCert}
	}

	p.url = webhookConfig.URL
	p.client = &http.Client{
		Timeout:   p.timeout,
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
	}
	return nil
}
