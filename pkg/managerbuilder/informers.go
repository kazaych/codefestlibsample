package managerbuilder

import (
	"context"
	"errors"
	"net/http"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"
)

// SetupInformersWithManager registers GetInformer for each type in types
// (library defaults plus user types), warming the cache before the manager starts.
func SetupInformersWithManager(ctx context.Context, mgr manager.Manager, types *InformerTypes) error {
	for _, obj := range types.LibraryTypes {
		if _, err := mgr.GetCache().GetInformer(ctx, obj); err != nil {
			return err
		}
	}
	for _, obj := range types.UserTypes {
		if _, err := mgr.GetCache().GetInformer(ctx, obj); err != nil {
			return err
		}
	}
	return nil
}

// AddInformerCacheReadyzCheck registers a readiness probe "informer-cache" that
// succeeds only after WaitForCacheSync completes for all registered informers.
func AddInformerCacheReadyzCheck(mgr ctrl.Manager) error {
	informerSynced := make(chan struct{})
	go func() {
		if mgr.GetCache().WaitForCacheSync(context.Background()) {
			close(informerSynced)
		}
	}()
	return mgr.AddReadyzCheck("informer-cache", func(_ *http.Request) error {
		select {
		case <-informerSynced:
			return nil
		default:
			return errors.New("cache not synced yet")
		}
	})
}
