package managerbuilder

import (
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// InformerTypes lists client.Object types for which the manager cache
// runs GetInformer to warm informers. Used with SetupInformersWithManager.
type InformerTypes struct {
	// LibraryTypes are default core types always included by this library.
	LibraryTypes []client.Object
	// UserTypes are additional types from the consuming operator.
	UserTypes []client.Object
}

// InformerTypesBuilder accumulates UserTypes; LibraryTypes are filled in Build.
type InformerTypesBuilder struct {
	userTypes []client.Object
}

// NewInformerTypesBuilder starts a fluent builder chain.
func NewInformerTypesBuilder() *InformerTypesBuilder {
	return &InformerTypesBuilder{}
}

// WithUserTypes appends types whose informers should be registered.
func (b *InformerTypesBuilder) WithUserTypes(objs ...client.Object) *InformerTypesBuilder {
	b.userTypes = append(b.userTypes, objs...)
	return b
}

// Build returns InformerTypes with library defaults and accumulated user types.
func (b *InformerTypesBuilder) Build() *InformerTypes {
	userCopy := append([]client.Object(nil), b.userTypes...)
	return &InformerTypes{
		LibraryTypes: DefaultLibraryInformerTypes(),
		UserTypes:    userCopy,
	}
}

// NewInformerTypes is shorthand for NewInformerTypesBuilder().WithUserTypes(userTypes...).Build().
func NewInformerTypes(userTypes ...client.Object) *InformerTypes {
	return NewInformerTypesBuilder().WithUserTypes(userTypes...).Build()
}

// DefaultLibraryInformerTypes returns core types (Pod, Secret, Service, PVC)
// commonly needed by operators. Pair with WithLabeledCacheObjects for filtered caches.
func DefaultLibraryInformerTypes() []client.Object {
	return []client.Object{
		&corev1.Pod{},
		&corev1.Secret{},
		&corev1.Service{},
		&corev1.PersistentVolumeClaim{},
	}
}
