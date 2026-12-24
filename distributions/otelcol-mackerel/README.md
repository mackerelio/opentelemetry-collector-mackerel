# Mackerel OpenTelemetry Collector

🌎 [日本語](./README.ja.md) | English

This distribution is an OpenTelemetry Collector built for Mackerel users.

Even if you don't know config file format fof OpenTelemetry Collector, you can start a simple collector with just a few environment variables.

## Getting Started

You can start a OpenTelemetry Collector that receives telemetry via OTLP on the localhost domain, adds host resource attributes, and exports the data to Mackerel without a complex configuration file. All you need is your Mackerel API key.

### Docker

We publish images on Docker Hub and GitHub Container Registry:

- [mackerel/otelcol-mackerel](https://hub.docker.com/r/mackerel/otelcol-mackerel)
- [ghcr.io/mackerelio/opentelemetry-collector-mackerel/otelcol-mackerel](https://github.com/mackerelio/opentelemetry-collector-mackerel/pkgs/container/opentelemetry-collector-mackerel%2Fotelcol-mackerel)

```
$ docker run -e MACKEREL_APIKEY=your_api_key mackerel/otelcol-mackerel:latest
2025-11-04T13:13:41.242Z        info    builders/builders.go:26 Development component. May change in the future.        {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "mackerel_otlp", "otelcol.component.kind": "exporter", "otelcol.signal": "metrics"}
2025-11-04T13:13:41.243Z        info    builders/builders.go:26 Development component. May change in the future.        {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "mackerel_otlp", "otelcol.component.kind": "exporter", "otelcol.signal": "traces"}
2025-11-04T13:13:41.244Z        info    service@v0.138.0/service.go:222 Starting otelcol-mackerel...    {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "Version": "0.2.0", "NumCPU": 14}
2025-11-04T13:13:41.244Z        info    extensions/extensions.go:41     Starting extensions...  {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}}
2025-11-04T13:13:41.245Z        info    internal/resourcedetection.go:137       began detecting resource information    {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "resource_detection", "otelcol.component.kind": "processor", "otelcol.pipeline.id": "metrics", "otelcol.signal": "metrics"}
2025-11-04T13:13:41.246Z        info    internal/resourcedetection.go:188       detected resource information   {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "resource_detection", "otelcol.component.kind": "processor", "otelcol.pipeline.id": "metrics", "otelcol.signal": "metrics", "resource": {"host.name":"2bbb1dcc8491","os.type":"linux"}}
2025-11-04T13:13:41.246Z        info    otlpreceiver@v0.138.0/otlp.go:121       Starting GRPC server    {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "otlp", "otelcol.component.kind": "receiver", "endpoint": "127.0.0.1:4317"}
2025-11-04T13:13:41.246Z        info    otlpreceiver@v0.138.0/otlp.go:179       Starting HTTP server    {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}, "otelcol.component.id": "otlp", "otelcol.component.kind": "receiver", "endpoint": "127.0.0.1:4318"}
2025-11-04T13:13:41.246Z        info    service@v0.138.0/service.go:245 Everything is ready. Begin running and processing data. {"resource": {"service.instance.id": "ec2e6d20-2fb6-4017-b21e-cea7a01df4d7", "service.name": "otelcol-mackerel", "service.version": "0.2.0"}}
```

### Linux (deb Package)

```sh
curl -fsSL https://mackerel.io/file/script/opentelemetry-collector-mackerel/setup-apt.sh | MACKEREL_APIKEY='<YOUR_API_KEY>' sh
```

<details>
<summary>Manual installation</summary>

```console
$ # Get the asset URL for the corresponding architecture from the GitHub release page.
$ sudo apt install https://github.com/mackerelio/opentelemetry-collector-mackerel/releases/download/v0.2.0/otelcol-mackerel_0.2.0_linux_amd64.deb
$ echo "MACKEREL_APIKEY=your_api_key" | sudo tee -a /etc/otelcol-mackerel/otelcol-mackerel.conf
$ sudo systemctl status otelcol-mackerel.service  --no-pager --lines=0
● otelcol-mackerel.service - Mackerel OpenTelemetry Collector
     Loaded: loaded (/usr/lib/systemd/system/otelcol-mackerel.service; enabled; preset: disabled)
     Active: active (running) since Tue 2025-11-04 11:17:21 JST; 10h ago
 Invocation: 90d09569ad9147d798cb41e55c14b717
   Main PID: 30011 (otelcol-mackere)
      Tasks: 14 (limit: 10643)
     Memory: 31.9M (peak: 34.4M)
        CPU: 4.152s
     CGroup: /system.slice/otelcol-mackerel.service
             └─30011 /usr/bin/otelcol-mackerel --config=mackerel:default
```

</details>

### Linux (rpm Package)

```sh
curl -fsSL https://mackerel.io/file/script/opentelemetry-collector-mackerel/setup-yum.sh | MACKEREL_APIKEY='<YOUR_API_KEY>' sh
```

<details>
<summary>Manual installation</summary>

```console
$ # Get the asset URL for the corresponding architecture from the GitHub release page.
$ sudo apt install https://github.com/mackerelio/opentelemetry-collector-mackerel/releases/download/v0.2.0/otelcol-mackerel_0.2.0_linux_amd64.rpm
$ echo "MACKEREL_APIKEY=your_api_key" | sudo tee -a /etc/otelcol-mackerel/otelcol-mackerel.conf
$ sudo systemctl status otelcol-mackerel.service  --no-pager --lines=0
● otelcol-mackerel.service - Mackerel OpenTelemetry Collector
     Loaded: loaded (/usr/lib/systemd/system/otelcol-mackerel.service; enabled; preset: disabled)
     Active: active (running) since Tue 2025-11-04 11:17:21 JST; 10h ago
 Invocation: 90d09569ad9147d798cb41e55c14b717
   Main PID: 30011 (otelcol-mackere)
      Tasks: 14 (limit: 10643)
     Memory: 31.9M (peak: 34.4M)
        CPU: 4.152s
     CGroup: /system.slice/otelcol-mackerel.service
             └─30011 /usr/bin/otelcol-mackerel --config=mackerel:default
```

</details>

## Options

You can modify the config from the default by setting additional environment variables.

| Environment Variable                   | Description                                                     |
| -------------------------------------- | --------------------------------------------------------------- |
| `OTELCOL_MACKEREL_HOST`                | bind address or hostname for OTLP receiver (default: localhost) |
| `OTELCOL_MACKEREL_SAMPLING_PERCENTAGE` | apply probabilistic sampling to the traces at this rate         |
| `OTELCOL_MACKEREL_SPAN_METRICS`        | set to `true` to enable span metrics (counts per route/method)  |
| `OTELCOL_MACKEREL_PREFER_IPV4`         | resolve the metrics gRPC endpoint to an IPv4 address            |

## Config Overlay

You can extend the default configuration by passing an additional `--config` flag. The OTel collector merges configs from multiple sources: key-value pairs like `processors:` are merged key by key, but lists like `[a, b]` are not combined — the later config's value replaces the earlier one entirely. This lets you add processors or change pipeline settings without writing a full config file.

```console
$ MACKEREL_APIKEY=xxxx \
  OTELCOL_MACKEREL_SPAN_METRICS=true \
  otelcol-mackerel --config=mackerel:default --config=overlay.yaml
```

### Base pipeline processors

When writing an overlay, you need to know what the base config (`mackerel:default`) puts into each pipeline's `processors` list, because lists are replaced — not combined. The table below shows the base processors per pipeline and env var combination. Re-list these when you override `processors` in an overlay.

| Condition                                     | Pipeline              | `processors`                                  |
| --------------------------------------------- | --------------------- | --------------------------------------------- |
| (always)                                      | `metrics`             | `[resource_detection]`                        |
| (always)                                      | `traces`              | `[resource_detection]`                        |
| (always)                                      | `logs`                | `[resource_detection]`                        |
| `OTELCOL_MACKEREL_SAMPLING_PERCENTAGE` is set | `traces`              | `[probabilistic_sampler, resource_detection]` |
| `OTELCOL_MACKEREL_SPAN_METRICS=true`          | `traces/span_metrics` | `[filter/span_metrics]`                       |
| `OTELCOL_MACKEREL_SPAN_METRICS=true`          | `metrics/span_metrics`| `[resource_detection]`                        |

> [!NOTE]
> This list is a compatibility contract. If new default processors are added to the base config in a future version, it will be treated as a breaking change and noted in the changelog.

### Example: tail sampling overlay

A common use case is replacing the default probabilistic sampler with tail sampling (100% errors, 1% others). With `OTELCOL_MACKEREL_SPAN_METRICS=true`, span metrics are counted on all spans before the tail sampling decision, so metric accuracy is unaffected by the sampling rate.

```yaml
# overlay.yaml
processors:
  tail_sampling:
    decision_wait: 10s
    num_traces: 10000
    policies:
      - name: errors
        type: status_code
        status_code:
          status_codes: [ERROR]
      - name: low-rate
        type: probabilistic
        probabilistic:
          sampling_percentage: 1

service:
  pipelines:
    traces:
      # Lists are replaced — resource_detection must be re-listed from the base config.
      processors: [tail_sampling, resource_detection]
```

```console
$ MACKEREL_APIKEY=xxxx \
  OTELCOL_MACKEREL_SPAN_METRICS=true \
  otelcol-mackerel --config=mackerel:default --config=overlay.yaml
```

## Advanced Usage

You can override the default configuration provided by Mackerel OpenTelemetry Collector.

### Docker

```console
$ cat config.yaml
receivers:
  otlp:
    protocols:
      grpc:
      http:

exporters:
  mackerel_otlp:

service:
  pipelines:
    metrics:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    traces:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    logs:
      receivers: [otlp]
      exporters: [mackerel_otlp]
$ docker run -e MACKEREL_APIKEY=your_api_key --mount type=bind,src=./config.yaml,dst=/home/nonroot/config.yaml mackerel/otelcol-mackerel:latest --config /home/nonroot/config.yaml validate
$ docker run -e MACKEREL_APIKEY=your_api_key --mount type=bind,src=./config.yaml,dst=/home/nonroot/config.yaml mackerel/otelcol-mackerel:latest --config /home/nonroot/config.yaml
```

### Linux

```console
$ cat /etc/otelcol-mackerel/config.yaml
receivers:
  otlp:
    protocols:
      grpc:
      http:

exporters:
  mackerel_otlp:

service:
  pipelines:
    metrics:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    traces:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    logs:
      receivers: [otlp]
      exporters: [mackerel_otlp]
$ MACKEREL_APIKEY="your_api_key" otelcol-mackerel --config=/etc/otelcol-mackerel/config.yaml validate
$ sudo vim /etc/otelcol-mackerel/otelcol-mackerel.conf
```

```diff
-OTELCOL_MACKEREL_OPTIONS="--config=mackerel:default"
+OTELCOL_MACKEREL_OPTIONS="--config=/etc/otelcol-mackerel/config.yaml"
```

```console
$ sudo systemctl restart otelcol-mackerel.service
```

### Buffering during destination maintenance (on-disk queue)

Even if the destination endpoint is temporarily unavailable (for example during Mackerel-side maintenance), combining the `file_storage` extension with `sending_queue` lets you spool unsent data to an on-disk queue instead of memory. The resident memory stays roughly at the size of the in-flight batch, and the queue survives process restarts.

```yaml
extensions:
  # Storage backend that spools the queue to disk. The directory must be writable.
  # The systemd unit shipped in the deb/rpm packages creates
  # /var/lib/otelcol-mackerel (owned by the service user) via StateDirectory.
  file_storage/queue:
    directory: /var/lib/otelcol-mackerel

receivers:
  otlp:
    protocols:
      grpc:
      http:

exporters:
  mackerel_otlp:
    sending_queue:
      enabled: true
      storage: file_storage/queue # spool the queue to disk
      queue_size: 30000000 # comfortably exceeds the number of data points for 3 hours
      num_consumers: 3 # limit concurrent send workers so recovery does not flood the backend
    retry_on_failure:
      enabled: true
      max_elapsed_time: 0s # must be 0s (indefinite); otherwise data is dropped after 5 minutes
      initial_interval: 5s
      max_interval: 1m

service:
  extensions: [file_storage/queue]
  pipelines:
    metrics:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    traces:
      receivers: [otlp]
      exporters: [mackerel_otlp]
    logs:
      receivers: [otlp]
      exporters: [mackerel_otlp]
```

> [!NOTE]
>
> - Data that overflows the queue is dropped, so make sure the disk backing `directory` has enough free space for the expected downtime multiplied by your normal send volume.
> - Even with `max_elapsed_time: 0`, data that OTLP treats as a permanent error (e.g. 4xx other than 429) is dropped without retry. Indefinite retries only apply to retryable errors such as 5xx or connection failures.
> - To persist the queue under Docker, mount a volume at `directory` (e.g. `--mount type=volume,src=otelcol-mackerel-queue,dst=/var/lib/otelcol-mackerel`). Without a volume, the queue is lost when the container is recreated.

## Components

We have selected components provided from the OpenTelemetry community that are particularly beneficial.

If you are a Mackerel user and would like to add OpenTelemetry Collector components to this distribution, please let us know by opening an issue.

### Exporters

| Component                               | Description            | Document                                                                                                           |
| --------------------------------------- | ---------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `debug`                                 | Debug Exporter         | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/debugexporter)             |
| `nop`                                   | No-op Exporter         | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/nopexporter)               |
| `otlp_grpc` (alias: `otlp`)             | OTLP/gRPC Exporter     | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/otlpexporter)              |
| `otlp_http` (alias: `otlphttp`)         | OTLP/HTTP Exporter     | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/otlphttpexporter)          |
| `mackerel_otlp` (alias: `mackerelotlp`) | Mackerel OTLP Exporter | [Document](https://github.com/mackerelio/opentelemetry-collector-mackerel/tree/main/exporter/mackerelotlpexporter) |

### Processors

| Component               | Description                      | Document                                                                                                                        |
| ----------------------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `batch`                 | Batch Processor                  | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/processor/batchprocessor)                        |
| `memory_limiter`        | Memory Limiter Processor         | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/processor/memorylimiterprocessor)                |
| `attributes`            | Attributes Processor             | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/attributesprocessor)           |
| `filter`                | Filter Processor                 | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/filterprocessor)               |
| `probabilistic_sampler` | Probabilistic Sampling Processor | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/probabilisticsamplerprocessor) |
| `resource_detection`     | Resource Detection Processor     | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/resourcedetectionprocessor)    |
| `resource`              | Resource Processor               | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/resourceprocessor)             |
| `span`                  | Span Processor                   | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/spanprocessor)                 |
| `tail_sampling`         | Tail Sampling Processor          | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/processor/tailsamplingprocessor)         |
| `transform`             | Transform Processor              | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/blob/main/processor/transformprocessor/README.md)  |

### Receivers

| Component     | Description           | Document                                                                                                             |
| ------------- | --------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `nop`             | No-op Receiver           | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/receiver/nopreceiver)                    |
| `otlp`            | OTLP Receiver            | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/receiver/otlpreceiver)                   |
| `awscloudwatch`   | AWS CloudWatch Receiver  | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/awscloudwatchreceiver)  |
| `awsxray`         | AWS X-Ray Receiver       | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/awsxrayreceiver)        |
| `file_log`         | File Log Receiver        | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/filelogreceiver)        |
| `fluent_forward`  | Fluent Forward Receiver  | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/fluentforwardreceiver)  |
| `host_metrics`    | Host Metrics Receiver    | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/hostmetricsreceiver)    |
| `http_check`      | HTTP Check Receiver      | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/httpcheckreceiver)      |
| `journald`        | Journald Receiver        | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/journaldreceiver)       |
| `mysql`           | MySQL Receiver           | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/mysqlreceiver)          |
| `oracledb`        | Oracle DB Receiver       | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/oracledbreceiver)       |
| `postgresql`      | PostgreSQL Receiver      | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/postgresqlreceiver)     |
| `redis`           | Redis Receiver           | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/redisreceiver)          |
| `syslog`          | Syslog Receiver          | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/receiver/syslogreceiver)         |

### Connectors

| Component       | Description             | Document                                                                                                                |
| --------------- | ----------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `forward`       | Forward Connector       | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/connector/forwardconnector)              |
| `routing`       | Routing Connector       | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/routingconnector)      |
| `service_graph` | Service Graph Connector | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/servicegraphconnector) |
| `span_metrics`  | Span Metrics Connector  | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/spanmetricsconnector)  |

### Extensions

| Component      | Description            | Document                                                                                                               |
| -------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `file_storage` | File Storage Extension | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/storage/filestorage)  |
| `health_check` | Health Check Extension | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/healthcheckextension) |
| `pprof`        | pprof Extension        | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/pprofextension)       |
