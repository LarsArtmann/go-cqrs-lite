package systemcatalog

import (
	"maps"
	"slices"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ErrDuplicateDataStore is returned when a hand-registered data store uses
// the id of an engine derived from the deployment: the two would silently
// overwrite each other, so derivation refuses instead.
var ErrDuplicateDataStore error = errorfamily.NewRejection(
	"systemcatalog.duplicate_data_store",
	"systemcatalog: a hand-registered data store collides with a derived engine",
)

// ErrInvalidDeployment is returned when the deployment is not one
// system.New would accept: an instance without engines, a reference to an
// undeclared engine, or an unknown instance role.
var ErrInvalidDeployment error = errorfamily.NewRejection(
	"systemcatalog.invalid_deployment",
	"systemcatalog: deployment config cannot be derived",
)

// DeriveDeployment registers the operator's deployment as catalog truth on
// an existing builder:
//
//   - one [catalog.DataStore] per entry of Engines (id = engine name,
//     ContainerType "database", Technology = driver, summary = the instance
//     roles it serves);
//   - the given service's ReadsFrom and WritesTo, as the union of every
//     engine its Instances sit on. Every role is both: the event log is
//     replayed, the command audit is listed, projections are queried.
//
// The DSN never reaches the catalog; it can carry credentials. Existing
// ReadsFrom/WritesTo entries of the service are kept (union).
//
// A hand-registered store whose id equals a derived engine id is an error
// ([ErrDuplicateDataStore]), never a silent overwrite.
func DeriveDeployment(
	b *catalog.Builder,
	serviceID catalog.ServiceID,
	deployment system.DeploymentConfig,
) error {
	if b == nil {
		return errorfamily.NewRejection(
			"systemcatalog.nil_builder",
			"derive deployment requires a non-nil catalog builder",
		)
	}

	_, err := deriveDeployment(b, serviceID, deployment)

	return err
}

// deriveDeployment is DeriveDeployment's body; it returns the derived
// engine stores so DeriveInto can prove the curator left them intact.
func deriveDeployment(
	b *catalog.Builder,
	serviceID catalog.ServiceID,
	deployment system.DeploymentConfig,
) (map[catalog.DataStoreID]catalog.DataStore, error) {
	stores, err := deploymentStores(deployment)
	if err != nil {
		return nil, err
	}

	registered := b.Build()
	for _, existing := range registered.DataStores {
		if _, derived := stores[existing.ID]; derived {
			return nil, errorfamily.WrapRejectionf(
				ErrDuplicateDataStore,
				"systemcatalog.duplicate_data_store",
				"data store %q is hand-registered and also engine %q of the deployment",
				existing.ID, existing.ID,
			)
		}
	}

	service := serviceOf(registered, serviceID)

	for _, store := range slices.SortedFunc(maps.Values(stores), compareStoreIDs) {
		b.AddDataStore(store)
	}

	b.ConfigureService(serviceID,
		catalog.ServiceReadsFrom(mergeStoreIDs(service.ReadsFrom, stores)...),
		catalog.ServiceWritesTo(mergeStoreIDs(service.WritesTo, stores)...),
	)

	return stores, nil
}

// deploymentStores maps a deployment to its engines, keyed by engine name.
func deploymentStores(deployment system.DeploymentConfig) (map[catalog.DataStoreID]catalog.DataStore, error) {
	stores := make(map[catalog.DataStoreID]catalog.DataStore, len(deployment.Engines))
	roles := make(map[catalog.DataStoreID][]string, len(deployment.Engines))

	for name, engine := range deployment.Engines {
		stores[catalog.DataStoreID(name)] = catalog.DataStore{ //nolint:exhaustruct_v5 // only name+driver are deployment truth; curation owns the rest
			ID:            catalog.DataStoreID(name),
			Name:          catalog.Name(name),
			ContainerType: "database",
			Technology:    engine.Driver,
		}
	}

	for _, instance := range deployment.Instances {
		if !slices.Contains([]system.InstanceRole{
			system.RoleSourceOfTruth,
			system.RoleEvents,
			system.RoleCommands,
			system.RoleQueries,
			system.RoleSnapshots,
			system.RoleProjections,
		}, instance.Role) {
			return nil, errorfamily.WrapRejectionf(
				ErrInvalidDeployment, "systemcatalog.invalid_deployment",
				"instance role %q is not a system.InstanceRole", instance.Role)
		}

		engines := instance.Engines
		if instance.Engine != "" {
			engines = append(slices.Clone(engines), instance.Engine)
		}

		if len(engines) == 0 {
			return nil, errorfamily.WrapRejectionf(
				ErrInvalidDeployment, "systemcatalog.invalid_deployment",
				"instance %q names no engine", instance.Role)
		}

		for _, engineName := range engines {
			storeID := catalog.DataStoreID(engineName)
			if _, declared := stores[storeID]; !declared {
				return nil, errorfamily.WrapRejectionf(
					ErrInvalidDeployment, "systemcatalog.invalid_deployment",
					"instance %q references undeclared engine %q", instance.Role, engineName)
			}

			roles[storeID] = append(roles[storeID], string(instance.Role))
		}
	}

	for id, store := range stores {
		if served := roles[id]; len(served) > 0 {
			store.Summary = catalog.Summary("serves " + strings.Join(slices.Sorted(slices.Values(served)), ", "))
			stores[id] = store
		}
	}

	return stores, nil
}

func knownInstanceRole(role system.InstanceRole) bool {
	return slices.Contains([]system.InstanceRole{
		system.RoleSourceOfTruth,
		system.RoleEvents,
		system.RoleCommands,
		system.RoleQueries,
		system.RoleSnapshots,
		system.RoleProjections,
	}, role)
}

func serviceOf(cat *catalog.Catalog, serviceID catalog.ServiceID) catalog.Service {
	for _, svc := range cat.Services {
		if svc.ID == serviceID {
			return svc
		}
	}

	return catalog.Service{} //nolint:exhaustruct_v5 // zero value = "service not registered yet"
}

// mergeStoreIDs unions existing references with the derived engine ids,
// sorted and duplicate-free.
func mergeStoreIDs(
	existing []catalog.DataStoreID,
	stores map[catalog.DataStoreID]catalog.DataStore,
) []catalog.DataStoreID {
	ids := slices.Clone(existing)
	for id := range stores {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	return slices.Compact(ids)
}

func sameStore(a, b catalog.DataStore) bool {
	return a.ID == b.ID && a.Name == b.Name && a.Summary == b.Summary &&
		a.ContainerType == b.ContainerType && a.Technology == b.Technology
}

func compareStoreIDs(a, b catalog.DataStore) int {
	return strings.Compare(string(a.ID), string(b.ID))
}

// assertDerivedStoresIntact fails when a curator replaced a derived engine
// store after derivation registered it.
func assertDerivedStoresIntact(
	b *catalog.Builder,
	derived map[catalog.DataStoreID]catalog.DataStore,
) error {
	for _, store := range b.Build().DataStores {
		want, ok := derived[store.ID]
		if !ok {
			continue
		}

		if sameStore(store, want) {
			continue
		}

		return errorfamily.WrapRejectionf(
			ErrDuplicateDataStore, "systemcatalog.duplicate_data_store",
			"data store %q was replaced after derivation", store.ID)
	}

	return nil
}
