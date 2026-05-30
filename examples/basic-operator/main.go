// Package main demonstrates minimal usage of controller-manager-builder.
package main

import (
	"context"
	"os"

	mb "github.com/kazaych/codefestlibsample/pkg/managerbuilder"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
}

func main() {
	ctx := context.Background()
	ctrl.SetLogger(zap.New())

	// 1. Parse standard operator flags
	flags := mb.ParseFlags()

	// 2. Configure TLS (disable HTTP/2 by default)
	tlsOpts := mb.ManagerTLSOptions(flags.EnableHTTP2)

	// 3. Build the manager with functional options
	mgr, err := mb.NewManager(
		mb.WithScheme(scheme),
		mb.WithFlags(flags),
		mb.WithTLSOptions(tlsOpts),
		mb.WithReaderFailOnMissingInformer(),
		mb.WithLabeledCacheObjects(
			mb.DefaultLibraryInformerTypes(),
			"app.kubernetes.io/managed-by", "example-operator",
		),
	)
	if err != nil {
		panic(err)
	}

	// 4. Register webhooks and controllers
	if err := mb.RegisterComponents(ctx, mgr, flags, nil, registerControllers); err != nil {
		panic(err)
	}

	// 5. Health and readiness probes
	_ = mgr.AddHealthzCheck("healthz", healthz.Ping)
	_ = mb.AddInformerCacheReadyzCheck(mgr)

	// 6. Start
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		os.Exit(1)
	}
}

func registerControllers(ctx context.Context, mgr manager.Manager) error {
	// Register your reconcilers here, e.g.:
	// (&MyReconciler{Client: mgr.GetClient()}).SetupWithManager(mgr)

	// Warm additional informers
	types := mb.NewInformerTypesBuilder().
		WithUserTypes(&appsv1.StatefulSet{}).
		Build()
	return mb.SetupInformersWithManager(ctx, mgr, types)
}
