package managerbuilder

import (
	"crypto/tls"
	"errors"

	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// ManagerConfig holds all settings used to build the controller manager.
// It is configured via ManagerOption functional options.
type ManagerConfig struct {
	Config *rest.Config
	Scheme *runtime.Scheme
	cacheOptions
	serverOptions
	metricsOptions
	webhookOptions
	TLSOpts []func(*tls.Config)
}

type metricsOptions struct {
	MetricsAddr     string
	SecureMetrics   bool
	MetricsCertPath string
	MetricsCertName string
	MetricsCertKey  string
}

type webhookOptions struct {
	WebhookCertPath string
	WebhookCertName string
	WebhookCertKey  string
}

type serverOptions struct {
	HealthProbeBindAddress string
	LeaderElection         bool
	LeaderElectionID       string
}

type cacheOptions struct {
	CacheByObjectMap            map[client.Object]cache.ByObject
	ReaderFailOnMissingInformer bool
}

// ManagerOption configures ManagerConfig via the functional options pattern.
type ManagerOption func(*ManagerConfig)

// WithConfig sets the Kubernetes rest config. If not set, ctrl.GetConfigOrDie() is used.
func WithConfig(cfg *rest.Config) ManagerOption {
	return func(c *ManagerConfig) {
		c.Config = cfg
	}
}

// WithScheme sets the runtime scheme for the manager.
func WithScheme(s *runtime.Scheme) ManagerOption {
	return func(c *ManagerConfig) {
		c.Scheme = s
	}
}

// WithFlags applies command-line–derived flags to the manager config.
func WithFlags(f ManagerFlags) ManagerOption {
	return func(c *ManagerConfig) {
		c.MetricsAddr = f.MetricsAddr
		c.SecureMetrics = f.SecureMetrics
		c.MetricsCertPath = f.MetricsCertPath
		c.MetricsCertName = f.MetricsCertName
		c.MetricsCertKey = f.MetricsCertKey
		c.WebhookCertPath = f.WebhookCertPath
		c.WebhookCertName = f.WebhookCertName
		c.WebhookCertKey = f.WebhookCertKey
		c.HealthProbeBindAddress = f.ProbeAddr
		c.LeaderElection = f.EnableLeaderElection
		c.LeaderElectionID = "controller-manager"
	}
}

// WithTLSOptions sets TLS options for webhook and metrics servers (e.g. disable HTTP/2).
func WithTLSOptions(opts []func(*tls.Config)) ManagerOption {
	return func(c *ManagerConfig) {
		c.TLSOpts = opts
	}
}

// WithLeaderElectionID overrides the default leader election ID.
func WithLeaderElectionID(id string) ManagerOption {
	return func(c *ManagerConfig) {
		c.LeaderElectionID = id
	}
}

// WithLabeledCacheObjects adds cache.ByObject entries filtered by a label selector.
// labelKey and labelValue define the selector (e.g. "app.kubernetes.io/managed-by", "my-operator").
// Multiple calls merge into the same ByObject map.
func WithLabeledCacheObjects(objects []client.Object, labelKey, labelValue string) ManagerOption {
	return func(c *ManagerConfig) {
		if c.CacheByObjectMap == nil {
			c.CacheByObjectMap = make(map[client.Object]cache.ByObject, len(objects))
		}
		sel := labels.SelectorFromSet(map[string]string{labelKey: labelValue})
		for _, obj := range objects {
			c.CacheByObjectMap[obj] = cache.ByObject{Label: sel}
		}
	}
}

// WithReaderFailOnMissingInformer makes the cache reader return an error when
// querying a type that has no registered informer, instead of implicitly starting one.
func WithReaderFailOnMissingInformer() ManagerOption {
	return func(c *ManagerConfig) {
		c.ReaderFailOnMissingInformer = true
	}
}

// NewManager builds a controller-runtime Manager from the given options.
// Defaults: Config from ctrl.GetConfigOrDie() if not set.
func NewManager(opts ...ManagerOption) (ctrl.Manager, error) {
	cfg := &ManagerConfig{}

	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.Config == nil {
		cfg.Config = ctrl.GetConfigOrDie()
	}
	if cfg.Scheme == nil {
		return nil, errors.New("scheme is required")
	}
	tlsOpts := cfg.TLSOpts
	if tlsOpts == nil {
		tlsOpts = []func(*tls.Config){}
	}

	return ctrl.NewManager(cfg.Config, ctrl.Options{
		Scheme: cfg.Scheme,
		Cache: cache.Options{
			ReaderFailOnMissingInformer: cfg.ReaderFailOnMissingInformer,
			ByObject:                    cfg.CacheByObjectMap,
		},
		Metrics: func() metricsserver.Options {
			metricsServerOptions := metricsserver.Options{
				BindAddress:   cfg.MetricsAddr,
				SecureServing: cfg.SecureMetrics,
				TLSOpts:       tlsOpts,
			}
			if cfg.SecureMetrics {
				metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
			}
			if cfg.MetricsCertPath != "" {
				metricsServerOptions.CertDir = cfg.MetricsCertPath
				metricsServerOptions.CertName = cfg.MetricsCertName
				metricsServerOptions.KeyName = cfg.MetricsCertKey
			}
			return metricsServerOptions
		}(),
		WebhookServer: func() webhook.Server {
			webhookServerOptions := webhook.Options{TLSOpts: tlsOpts}
			if cfg.WebhookCertPath != "" {
				webhookServerOptions.CertDir = cfg.WebhookCertPath
				webhookServerOptions.CertName = cfg.WebhookCertName
				webhookServerOptions.KeyName = cfg.WebhookCertKey
			}
			return webhook.NewServer(webhookServerOptions)
		}(),
		HealthProbeBindAddress: cfg.HealthProbeBindAddress,
		LeaderElection:         cfg.LeaderElection,
		LeaderElectionID:       cfg.LeaderElectionID,
	})
}
