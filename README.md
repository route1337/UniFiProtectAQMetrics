UniFi Protect AQ Metrics
========================
This tool polls a local UniFi Protect console for the readings of its air quality sensors (`UP-AirQuality`), and serves
them as Prometheus metrics. Everything stays on your network, as it talks directly to the console and never to the cloud.

WARNING: Private API
--------------------
UniFi Protect's official API doesn't include air quality readings, so this tool uses the same private API as the
Protect web interface. Ubiquiti doesn't document or support that API, and any Protect update could break this tool.

This project is not affiliated with or endorsed by Ubiquiti.

Console Requirements
--------------------
1. At least one `UP-AirQuality` sensor adopted by UniFi Protect.
2. A local user on the console that can only view Protect. It must not be a Ubiquiti cloud account, and it can't use MFA.
3. A valid TLS certificate. Self-signed certificates are not supported, and verification can't be turned off. Using the console's built-in Let's Encrypt support is recommended.
4. A DNS name for the console that matches its certificate and resolves wherever this tool runs.

Settings File
-------------
This tool reads its settings from `/config/config.json`, unless the `--config-path` flag is used. The file must be mode `0400`, and the tool refuses to start
otherwise.

```json
{
  "protect": {
    "url": "https://nvr.initech.com",
    "name": "InitechSalesFloor",
    "username": "mwaddams",
    "password": "INeedYouToMoveDownToStorageRoomB"
  },
  "polling": {
    "interval": 300
  },
  "metrics": {
    "port": 9090
  }
}
```

**Required Settings:**

1. `protect.url` The HTTPS address of the console. It can include a port, but not a path.
2. `protect.username` The name of the local view-only user.
3. `protect.password` The password of the local view-only user.

**Optional Settings:**

1. `protect.name` (Default: none) A name for the console, which is added to every metric as the `nvr` label. Without it, the metrics have no `nvr` label.
2. `polling.interval` (Default: 300) The number of seconds between polls. The minimum is 10.
3. `metrics.port` (Default: 9090) The port to serve metrics on.

Metrics
-------
Metrics are served at `/metrics`. If `protect.name` is set, every metric has an `nvr` label with that name.

**Readings:**

Each reading has a `sensor_id` label, which stays the same when a sensor is renamed.

| Metric                                          | Description                                                                             |
|-------------------------------------------------|-----------------------------------------------------------------------------------------|
| `upaqmetrics_co2_ppm`                           | Carbon dioxide in parts per million                                                     |
| `upaqmetrics_temperature_celsius`               | Air temperature in degrees Celsius                                                      |
| `upaqmetrics_humidity_percent`                  | Relative humidity as a percentage                                                       |
| `upaqmetrics_air_quality_index`                 | Air quality index. Higher is worse                                                      |
| `upaqmetrics_pm1_0_micrograms_per_cubic_meter`  | Particles up to 1.0 microns                                                             |
| `upaqmetrics_pm2_5_micrograms_per_cubic_meter`  | Particles up to 2.5 microns                                                             |
| `upaqmetrics_pm4_0_micrograms_per_cubic_meter`  | Particles up to 4.0 microns                                                             |
| `upaqmetrics_pm10_0_micrograms_per_cubic_meter` | Particles up to 10.0 microns                                                            |
| `upaqmetrics_tvoc`                              | Total volatile organic compounds. Protect doesn't say what the unit is. Higher is worse |
| `upaqmetrics_voc_index`                         | Volatile organic compounds as a relative index. Higher is worse                         |
| `upaqmetrics_nox_index`                         | Nitrogen oxides as a relative index. Higher is worse                                    |
| `upaqmetrics_vape_index`                        | Vape detection score from 0 to 100                                                      |

A reading is left out when there is no current value for it, so a gap never looks like a real measurement. This happens when:

1. The sensor is disconnected or doesn't report that reading.
2. The console hasn't been polled successfully for three polling intervals.

**Sensors and Polling:**

`upaqmetrics_sensor_info` and `upaqmetrics_sensor_connected` also have the `sensor_id` label. The polling metrics are for the whole console.

| Metric                                               | Description                                                        |
|------------------------------------------------------|--------------------------------------------------------------------|
| `upaqmetrics_sensor_info`                            | Always 1. The `name` label has the current name of the sensor      |
| `upaqmetrics_sensor_connected`                       | Whether the console can reach the sensor (1) or not (0)            |
| `upaqmetrics_last_successful_poll_timestamp_seconds` | When the console was last polled successfully, as a Unix timestamp |
| `upaqmetrics_polls_total`                            | The number of times the console has been polled                    |
| `upaqmetrics_poll_failures_total`                    | The number of polls that failed                                    |

Running With Docker Compose
---------------------------
1. Write the settings to a file named `config.json` next to [docker-compose.yml](docker-compose.yml).
2. Run `chmod 0400 config.json`.
3. Run `docker compose up -d`.

The metrics are then available on the metrics port at `/metrics`. If you change `metrics.port`, change the container's port in
`docker-compose.yml` to match.

Running In Kubernetes
---------------------
The Helm chart in [charts/unifiprotectaqmetrics](charts/unifiprotectaqmetrics) deploys one pod with annotations that tell Prometheus to scrape
it. Install it once per console, with a different `name` value each time. The whole settings file comes from a Secret,
in one of two ways:

1. **An existing Secret:** Set `configSecret.manuallyCreatedSecret` to its name. The settings file must be under a `config.json` key.
2. **External Secrets:** Leave `configSecret.manuallyCreatedSecret` empty, and set `configSecret.secretName`, `configSecret.secretStore` and `configSecret.secretStoreKind`. The item in the secret store needs a `JSON_CONFIG` property with the settings file encoded in Base64, which `base64 < config.json` will print.

If you change `metrics.port`, set the `metricsPort` value to match. Restart the pod after changing the settings file, since
it is only read when the tool starts.

Donate To Support This Tool
---------------------------
Route 1337 LLC's open source code heavily relies on donations. If you find this tool useful, please consider using the GitHub Sponsors button to show your continued support.

Thank you for your support!
