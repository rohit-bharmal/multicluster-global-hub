

# Installing the Event Exporter Using Helm Chart

Follow these steps to deploy the event exporter.

### Step 1: Deploy the Event Exporter


Run the event exporter using the following command:

```bash
# Name of the standalone agent (default: event-exporter). Change as needed.
APP_NAME=event-exporter 
# Namespace where the agent will be deployed (default: open-cluster-management). Change as needed.
APP_NAMESPACE=open-cluster-management

helm install $APP_NAME ./doc/event-exporter -n $APP_NAMESPACE
```

### Step 2: Configure the `transport-config` Secret

The `transport-config` secret contains credentials that allow the `event-exporter` to deliver events. The customer chooses the way to receive the events with the entries in this secret: `kafka.yaml` delivers the events to a Kafka topic, `webhook.yaml` delivers them over TLS to a webhook endpoint.

#### Option 1: Kafka

The secret schema is as follows:

- Secret Structure: `transport-config`

```yaml
apiVersion: v1
data:
  kafka.yaml: Ym9v...
kind: Secret
metadata:
  name: transport-config
  namespace: $APP_NAME
type: Opaque
```

- Content of `kafka.yaml`

```bash
$ oc get secret transport-config -ojsonpath='{.data.kafka\.yaml}' | base64 -d
bootstrap.server: kafka-...       
topic.status: topic...           # topic for sending events
ca.crt: LS0...
client.crt: LS0...
client.key: LS0...
```

#### Option 2: WebHook (TLS only)

The first version of the webhook delivery only supports TLS (https) endpoints. The webhook receives every event as a
structured CloudEvent (`application/cloudevents+json`) with the same payloads documented in
[events-api.md](../events-api.md), and it must answer with a `2xx` status code.

- Secret Structure: `transport-config`

```yaml
apiVersion: v1
data:
  webhook.yaml: dXJsOiBodHRwczov...
kind: Secret
metadata:
  name: transport-config
  namespace: $APP_NAME
type: Opaque
```

- Content of `webhook.yaml`

```bash
$ oc get secret transport-config -ojsonpath='{.data.webhook\.yaml}' | base64 -d
url: https://webhook.example.com/events       # TLS (https) endpoint that receives the events
ca.crt: LS0...                                 # optional, CA that signs the webhook server certificate
client.crt: LS0...                             # optional, mutual TLS identity of the exporter
client.key: LS0...
```

The `ca.crt`, `client.crt` and `client.key` values are base64-encoded PEM data. When `kafka.yaml` and `webhook.yaml`
are both set, the Kafka delivery is used and `webhook.yaml` is ignored.

### Uninstallation

```bash
helm uninstall $APP_NAME -n $APP_NAMESPACE
```
