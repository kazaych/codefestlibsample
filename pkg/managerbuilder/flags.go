package managerbuilder

import "flag"

// ManagerFlags holds all command-line flags for the controller manager.
type ManagerFlags struct {
	CommonFlags
	MetricsFlags
	WebhookFlags
}

// CommonFlags contains general operator flags.
type CommonFlags struct {
	ProbeAddr              string
	EnableLeaderElection   bool
	SecureMetrics          bool
	EnableHTTP2            bool
	StartInWebhookModeOnly bool
}

// MetricsFlags contains metrics server flags.
type MetricsFlags struct {
	MetricsAddr     string
	MetricsCertPath string
	MetricsCertName string
	MetricsCertKey  string
}

// WebhookFlags contains webhook server flags.
type WebhookFlags struct {
	WebhookCertPath string
	WebhookCertName string
	WebhookCertKey  string
}

// ParseFlags registers standard operator flags, parses the command line, and returns the filled struct.
func ParseFlags() ManagerFlags {
	var f ManagerFlags
	flag.StringVar(&f.MetricsAddr, "metrics-bind-address", "0",
		"The address the metrics endpoint binds to. Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable.")
	flag.StringVar(&f.ProbeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&f.EnableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. Ensures only one active controller manager.")
	flag.BoolVar(&f.SecureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served via HTTPS. Use --metrics-secure=false for HTTP.")
	flag.StringVar(&f.WebhookCertPath, "webhook-cert-path", "", "Directory that contains the webhook certificate.")
	flag.StringVar(&f.WebhookCertName, "webhook-cert-name", "tls.crt", "Webhook certificate file name.")
	flag.StringVar(&f.WebhookCertKey, "webhook-cert-key", "tls.key", "Webhook key file name.")
	flag.StringVar(&f.MetricsCertPath, "metrics-cert-path", "", "Directory that contains the metrics server certificate.")
	flag.StringVar(&f.MetricsCertName, "metrics-cert-name", "tls.crt", "Metrics certificate file name.")
	flag.StringVar(&f.MetricsCertKey, "metrics-cert-key", "tls.key", "Metrics key file name.")
	flag.BoolVar(&f.EnableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics and webhook servers.")
	flag.BoolVar(&f.StartInWebhookModeOnly, "start-in-webhook-mode-only", false,
		"Start the controller manager in webhook mode only, without starting controllers.")

	flag.Parse()
	return f
}
