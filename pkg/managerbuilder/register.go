package managerbuilder

import (
	"context"

	"sigs.k8s.io/controller-runtime/pkg/manager"
)

// WebhookSetup registers admission webhooks on the manager.
type WebhookSetup func(ctx context.Context, mgr manager.Manager) error

// ControllerSetup registers reconcilers and any follow-up work (e.g. warming cache informers).
type ControllerSetup func(ctx context.Context, mgr manager.Manager) error

// RegisterComponents runs webhooks or controllers depending on StartInWebhookModeOnly flag.
// Nil webhooks or controllers are skipped for the corresponding mode.
func RegisterComponents(ctx context.Context, mgr manager.Manager, f ManagerFlags, webhooks WebhookSetup, controllers ControllerSetup) error {
	if f.StartInWebhookModeOnly {
		if webhooks == nil {
			return nil
		}
		return webhooks(ctx, mgr)
	}
	if controllers == nil {
		return nil
	}
	return controllers(ctx, mgr)
}
