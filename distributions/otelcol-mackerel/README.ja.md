# Mackerel OpenTelemetry コレクター

🌎 日本語 | [English](./README.md)

このディストリビューションは Mackerel ユーザーのために作られた OpenTelemetry コレクターのビルドです。

OpenTelemetry コレクターの設定ファイルのフォーマットが分からなくても、いくつかの環境変数をセットするだけでシンプルな設定のコレクターを起動できます。

## はじめかた

ローカルホスト上で OTLP 経由でテレメトリーを受信し、ホストのリソース属性を追加した上で Mackerel にエクスポートする OpenTelemetry コレクターを複雑な設定ファイルなしで起動できます。必要なのは Mackerel の API キーだけです。

### Docker

Docker Hub と GitHub Container Registry にてコンテナイメージを配布しています：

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

### Linux (deb パッケージ)

```sh
curl -fsSL https://mackerel.io/file/script/opentelemetry-collector-mackerel/setup-apt.sh | MACKEREL_APIKEY='<YOUR_API_KEY>' sh
```

<details>
<summary>マニュアルインストール</summary>

```console
$ # GitHubのリリースページから対応するアーキテクチャのasset URLを入手してください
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

### Linux (rpm パッケージ)

```sh
curl -fsSL https://mackerel.io/file/script/opentelemetry-collector-mackerel/setup-yum.sh | MACKEREL_APIKEY='<YOUR_API_KEY>' sh
```

<details>
<summary>マニュアルインストール</summary>

```console
$ # GitHubのリリースページから対応するアーキテクチャのasset URLを入手してください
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

## 追加設定

追加の環境変数をセットすることでデフォルトの設定を変更することができます。

| 環境変数                               | 説明                                                                      |
| -------------------------------------- | ------------------------------------------------------------------------- |
| `OTELCOL_MACKEREL_HOST`                | OTLP レシーバーが受信する IP アドレスやホスト名 (デフォルト値: localhost) |
| `OTELCOL_MACKEREL_SAMPLING_PERCENTAGE` | 指定したパーセンテージでトレースに確率的サンプリングを適用します          |
| `OTELCOL_MACKEREL_SPAN_METRICS`        | スパンメトリックを有効化します（`true` を指定）                           |
| `OTELCOL_MACKEREL_PREFER_IPV4`         | メトリック用gRPCエンドポイントをIPv4アドレスに名前解決します             |

## コンフィグオーバーレイ

追加の `--config` フラグを渡すことでデフォルト設定を拡張できます。コレクターは複数ソースの設定をマージします。`processors:` のようなキーと値のペアはキーごとに個別に統合されますが、`[a, b]` のようなリストは統合されず、後に指定した設定の値で丸ごと置き換わります。これにより、フルの設定ファイルを書かずにプロセッサーの追加やパイプラインの変更ができます。

```console
$ MACKEREL_APIKEY=xxxx \
  OTELCOL_MACKEREL_SPAN_METRICS=true \
  otelcol-mackerel --config=mackerel:default --config=overlay.yaml
```

### ベース設定のプロセッサー一覧

オーバーレイを書く際には、`mackerel:default` が各パイプラインの `processors` リストに何を設定するかを把握しておく必要があります。リストは統合されず丸ごと置き換わるためです。オーバーレイで `processors` を上書きする際にはベースのプロセッサーも再記述してください。

| 条件                                          | パイプライン            | `processors`                                  |
| --------------------------------------------- | ----------------------- | --------------------------------------------- |
| (常時)                                        | `metrics`               | `[resource_detection]`                        |
| (常時)                                        | `traces`                | `[resource_detection]`                        |
| (常時)                                        | `logs`                  | `[resource_detection]`                        |
| `OTELCOL_MACKEREL_SAMPLING_PERCENTAGE` を設定 | `traces`                | `[probabilistic_sampler, resource_detection]` |
| `OTELCOL_MACKEREL_SPAN_METRICS=true`          | `traces/span_metrics`   | `[filter/span_metrics]`                       |
| `OTELCOL_MACKEREL_SPAN_METRICS=true`          | `metrics/span_metrics`  | `[resource_detection]`                        |

> [!NOTE]
> このリストは互換性の約束です。将来のバージョンでベース設定にデフォルトプロセッサーが追加された場合は、破壊的変更として変更履歴に記載されます。

### 例：テールサンプリングのオーバーレイ

よくあるユースケースとして、デフォルトの確率的サンプラーをテールサンプリング（エラー 100%、その他 1%）に置き換えることがあります。`OTELCOL_MACKEREL_SPAN_METRICS=true` と組み合わせると、スパンメトリックはテールサンプリングの決定前に全スパンに対して集計されるため、サンプリング率に関わらずメトリックの精度が保たれます。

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
      # リストは置き換わるため、ベース設定の resource_detection も再記述が必要
      processors: [tail_sampling, resource_detection]
```

```console
$ MACKEREL_APIKEY=xxxx \
  OTELCOL_MACKEREL_SPAN_METRICS=true \
  otelcol-mackerel --config=mackerel:default --config=overlay.yaml
```

## 高度な使い方

Mackerel OpenTelemetry コレクターが提供するデフォルト設定を上書きして、標準の方法で設定を記述することもできます。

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

### 送信先メンテナンス時のバッファリング（ディスク退避）

Mackerel 側のメンテナンスなどで送信先エンドポイントが一時的に停止しても、`file_storage` エクステンションと `sending_queue` を組み合わせることで、未送信データをメモリではなくディスク上のキューに退避できます。メモリ常駐分は処理中のバッチ程度に抑えられ、プロセス再起動を跨いでもキューは保持されます。

```yaml
extensions:
  # キューをディスクに退避するストレージ。directory は書き込み可能である必要があります。
  # deb/rpm パッケージの systemd ユニットは StateDirectory により
  # /var/lib/otelcol-mackerel をサービスユーザー所有で自動作成します。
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
      storage: file_storage/queue # キューの実体をディスクへ
      queue_size: 30000000 # 3時間分のデータポイント数を余裕で上回る値を設定
      num_consumers: 3 # 復旧時に一気に送りつけないよう、同時送信ワーカー数を絞る
    retry_on_failure:
      enabled: true
      max_elapsed_time: 0s # ここを0s（無期限）にしないと5分でデータが消滅する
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
> - キューの溢れた分は破棄されるため、`directory` を置くディスクには想定停止時間 × 平常時の送信量に見合う空き容量を確保してください。
> - `max_elapsed_time: 0` でも、OTLP が恒久エラー (429 を除く 4xx など) とみなしたデータは再送されず破棄されます。無期限リトライの対象は 5xx や接続不可といった再送可能なエラーに限られます。
> - Docker で永続化する場合は、`directory` にボリュームをマウントしてください (例: `--mount type=volume,src=otelcol-mackerel-queue,dst=/var/lib/otelcol-mackerel`)。マウントしない場合、コンテナの再作成時にキューは失われます。

## コンポーネント

OpenTelemetry コミュニティが提供する OpenTelemetry コレクターコンポーネントの中から、特に有用なものをいくつか選択してバンドルしています。

もし Mackerel ユーザーの方でこのディストリビューションに追加してほしいコンポーネントがあれば、GitHub で Issue を開いてリクエストしてください。

### エクスポーター

| コンポーネント                          | 説明                   | ドキュメント                                                                                                       |
| --------------------------------------- | ---------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `debug`                                 | Debug Exporter         | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/debugexporter)             |
| `nop`                                   | No-op Exporter         | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/nopexporter)               |
| `otlp_grpc` (alias: `otlp`)             | OTLP/gRPC Exporter     | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/otlpexporter)              |
| `otlp_http` (alias: `otlphttp`)         | OTLP/HTTP Exporter     | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/otlphttpexporter)          |
| `mackerel_otlp` (alias: `mackerelotlp`) | Mackerel OTLP Exporter | [Document](https://github.com/mackerelio/opentelemetry-collector-mackerel/tree/main/exporter/mackerelotlpexporter) |

### プロセッサー

| コンポーネント          | 説明                             | ドキュメント                                                                                                                    |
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

### レシーバー

| コンポーネント | 説明                  | ドキュメント                                                                                                         |
| -------------- | --------------------- | -------------------------------------------------------------------------------------------------------------------- |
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

### コネクター

| コンポーネント  | 説明                    | ドキュメント                                                                                                            |
| --------------- | ----------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `forward`       | Forward Connector       | [Document](https://github.com/open-telemetry/opentelemetry-collector/tree/main/connector/forwardconnector)              |
| `routing`       | Routing Connector       | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/routingconnector)      |
| `service_graph` | Service Graph Connector | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/servicegraphconnector) |
| `span_metrics`  | Span Metrics Connector  | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/connector/spanmetricsconnector)  |

### エクステンション

| コンポーネント | 説明                   | ドキュメント                                                                                                           |
| -------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `file_storage` | File Storage Extension | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/storage/filestorage)  |
| `health_check` | Health Check Extension | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/healthcheckextension) |
| `pprof`        | pprof Extension        | [Document](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/pprofextension)       |
