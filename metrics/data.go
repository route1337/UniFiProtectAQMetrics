/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package metrics

import (
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// measurement Ties one of Protect's air quality measurements to the metric it is served as
type measurement struct {
	protectName string
	description *prometheus.Desc
}

// sensorCollector Holds the sensors from the last good poll and serves them as metrics until they expire
type sensorCollector struct {
	mutex      sync.Mutex
	sensors    map[string]protect.Sensor
	lastUpdate time.Time
	expiresAt  time.Time
}

// MetricsRegistry A custom registry so the default Go and process collectors are left out. RegisterMetrics fills it
var MetricsRegistry = prometheus.NewRegistry()

// consoleLabel The label that holds the console's name on every metric
var consoleLabel = "nvr"

// airQualityCollector The collector that every sensor metric comes from
var airQualityCollector = &sensorCollector{}

var (
	// PollsTotal Count of polls attempted
	PollsTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "upaqmetrics_polls_total",
		Help: "The number of times the console has been polled.",
	})
	// PollFailuresTotal Count of polls that failed
	PollFailuresTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "upaqmetrics_poll_failures_total",
		Help: "The number of polls that failed.",
	})
)

// lastSuccessDescription Describes the metric for when the last good poll was
var lastSuccessDescription = prometheus.NewDesc("upaqmetrics_last_successful_poll_timestamp_seconds", "When the console was last polled successfully, as a Unix timestamp.", nil, nil)

// sensorInfoDescription Describes the metric that ties a sensor's ID to its current name
var sensorInfoDescription = prometheus.NewDesc("upaqmetrics_sensor_info", "The current name of each sensor. The value is always 1.", []string{"sensor_id", "name"}, nil)

// sensorConnectedDescription Describes the metric for whether a sensor is online
var sensorConnectedDescription = prometheus.NewDesc("upaqmetrics_sensor_connected", "Whether the console can reach the sensor (1) or not (0).", []string{"sensor_id"}, nil)

// measurements Every measurement that is served, with the units in the metric names wherever Protect makes them clear
var measurements = []measurement{
	{"co2", prometheus.NewDesc("upaqmetrics_co2_ppm", "Carbon dioxide in parts per million.", []string{"sensor_id"}, nil)},
	{"temperature", prometheus.NewDesc("upaqmetrics_temperature_celsius", "Air temperature in degrees Celsius.", []string{"sensor_id"}, nil)},
	{"humidity", prometheus.NewDesc("upaqmetrics_humidity_percent", "Relative humidity as a percentage.", []string{"sensor_id"}, nil)},
	{"aqi", prometheus.NewDesc("upaqmetrics_air_quality_index", "Air quality index. Higher is worse.", []string{"sensor_id"}, nil)},
	{"pm1p0", prometheus.NewDesc("upaqmetrics_pm1_0_micrograms_per_cubic_meter", "Particles up to 1.0 microns in micrograms per cubic meter.", []string{"sensor_id"}, nil)},
	{"pm2p5", prometheus.NewDesc("upaqmetrics_pm2_5_micrograms_per_cubic_meter", "Particles up to 2.5 microns in micrograms per cubic meter.", []string{"sensor_id"}, nil)},
	{"pm4p0", prometheus.NewDesc("upaqmetrics_pm4_0_micrograms_per_cubic_meter", "Particles up to 4.0 microns in micrograms per cubic meter.", []string{"sensor_id"}, nil)},
	{"pm10p0", prometheus.NewDesc("upaqmetrics_pm10_0_micrograms_per_cubic_meter", "Particles up to 10.0 microns in micrograms per cubic meter.", []string{"sensor_id"}, nil)},
	{"tvoc", prometheus.NewDesc("upaqmetrics_tvoc", "Total volatile organic compounds. Protect doesn't say what the unit is. Higher is worse.", []string{"sensor_id"}, nil)},
	{"voc", prometheus.NewDesc("upaqmetrics_voc_index", "Volatile organic compounds as a relative index. Higher is worse.", []string{"sensor_id"}, nil)},
	{"nox", prometheus.NewDesc("upaqmetrics_nox_index", "Nitrogen oxides as a relative index. Higher is worse.", []string{"sensor_id"}, nil)},
	{"vape", prometheus.NewDesc("upaqmetrics_vape_index", "Vape detection score from 0 to 100.", []string{"sensor_id"}, nil)},
}
