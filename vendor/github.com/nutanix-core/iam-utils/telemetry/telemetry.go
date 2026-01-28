package telemetry

import (
	grpcprometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

// PrometheusMetrics struct to add more prometheus metrics without changing function signatures
type PrometheusMetrics struct {
	RequestCounter                  *prometheus.CounterVec
	RequestDurationHistogram        prometheus.Histogram
	RequestDurationSummary          *prometheus.SummaryVec
	RequestDurationGauge            *prometheus.GaugeVec
	StorageRequestDurationHistogram prometheus.Histogram
	StorageQueryDurationHistogram   prometheus.Histogram
	StorageExecDurationHistogram    prometheus.Histogram
}

// InitPrometheus is a method to create a prometheus registery and register the metrics
func InitPrometheus(logger logrus.FieldLogger) (prometheusRegistry *prometheus.Registry, prometheusMetrics *PrometheusMetrics, grpcMetrics *grpcprometheus.ServerMetrics, err error) {

	// Create prometheus registry and register metrics
	prometheusRegistry = prometheus.NewRegistry()
	err = prometheusRegistry.Register(prometheus.NewGoCollector())
	if err != nil {
		logger.Errorf("failed to register Go runtime metrics: %v", err)
		return
	}

	err = prometheusRegistry.Register(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	if err != nil {
		logger.Errorf("failed to register process metrics: %v", err)
		return
	}

	grpcMetrics = grpcprometheus.NewServerMetrics()
	err = prometheusRegistry.Register(grpcMetrics)
	if err != nil {
		logger.Errorf("failed to register gRPC server metrics: %v", err)
		return
	}

	// Register the HTTP request counter
	requestCounter := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Count of all HTTP requests.",
	}, []string{"handler", "code", "method"})

	err = prometheusRegistry.Register(requestCounter)
	if err != nil {
		logger.Errorf("failed to register Prometheus HTTP metrics: %v", err)
		return
	}
	logger.Info("Prometheus HTTP request counter registered")

	// Register the HTTP request duration histogram
	requestDurationHistogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "http_request_duration_milliseconds",
		Help:    "Tracks the duration required for serving requests",
		Buckets: []float64{5, 10, 15, 20, 30, 50, 100, 200, 500, 1000},
	})
	err = prometheusRegistry.Register(requestDurationHistogram)
	if err != nil {
		logger.Errorf("failed to register request duration histogram: %v", err)
		return
	}
	logger.Info("Prometheus HTTP request duration histogram registered")

	// Register the HTTP request duration summary
        requestDurationSummary := prometheus.NewSummaryVec(prometheus.SummaryOpts{
                Name: "http_request_duration_summary_milliseconds",
                Help: "Tracks the duration required for serving requests",
        }, []string{"handler", "code", "method"})

        err = prometheusRegistry.Register(requestDurationSummary)
        if err != nil {
                logger.Errorf("failed to register request duration summary: %v", err)
                return
        }
        logger.Info("Prometheus HTTP request duration summary registered")

	// Register the HTTP request duration gauge
        requestDurationGauge := prometheus.NewGaugeVec(prometheus.GaugeOpts{
                Name: "http_request_duration_gauge_milliseconds",
                Help: "Tracks the duration required for serving requests",
        }, []string{"handler", "code", "method"})

        err = prometheusRegistry.Register(requestDurationGauge)
        if err != nil {
                logger.Errorf("failed to register request duration gauge: %v", err)
                return
        }
        logger.Info("Prometheus HTTP request duration gauge registered")

	// Register the storage layer request duration histogram
	storageReqDurationHistogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "storage_request_duration_milliseconds",
		Help:    "Tracks the duration required for reading/writing data to the storage layer",
		Buckets: []float64{10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000},
	})
	err = prometheusRegistry.Register(storageReqDurationHistogram)
	if err != nil {
		logger.Errorf("failed to register storage duration histogram: %v", err)
		return
	}
	logger.Info("server: Prometheus storage duration histogram registered")

	// Register the storage layer query duration histogram
	storageQueryDurationHistogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "storage_query_duration_milliseconds",
		Help:    "Tracks the duration required for Querying data from the storage layer",
		Buckets: []float64{10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000},
	})

	err = prometheusRegistry.Register(storageQueryDurationHistogram)
	if err != nil {
		logger.Errorf("failed to register storage query duration histogram: %v", err)
		return
	}
	logger.Info("server: Prometheus storage query duration histogram registered")

	// Register the storage layer query duration histogram
	storageExecDurationHistogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "storage_exec_duration_milliseconds",
		Help:    "Tracks the duration required for Exec(Write/Delete) data from the storage layer",
		Buckets: []float64{10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000},
	})

	err = prometheusRegistry.Register(storageExecDurationHistogram)
	if err != nil {
		logger.Errorf("failed to register storage exec duration histogram: %v", err)
		return
	}
	logger.Info("server: Prometheus storage exec duration histogram registered")

	prometheusMetrics = &PrometheusMetrics{
		RequestCounter:                  requestCounter,
		RequestDurationHistogram:        requestDurationHistogram,
		RequestDurationSummary:          requestDurationSummary,
		RequestDurationGauge:            requestDurationGauge,
		StorageRequestDurationHistogram: storageReqDurationHistogram,
		StorageQueryDurationHistogram:   storageQueryDurationHistogram,
		StorageExecDurationHistogram:    storageExecDurationHistogram,
	}

	logger.Infof("Prometheus successfully initialized")
	return
}
