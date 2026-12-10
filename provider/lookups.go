package mengi

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	shim "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfshim"
)

// lookupAlwaysSet names, per data source, the read-only lists, objects and
// attributes inside them that the Terraform provider always fills in, as
// dotted paths. The bridge types every read-only attribute of a lookup result
// as always present, yet the API leaves out an empty list, a health check
// that is not set, or an environment variable's value when it reads a
// secret: accessing those would fail at run time in a program its types let
// through. markNullableLookupResults types the others optional. Top-level
// scalars keep the bridge's typing, which every bridged provider shares.
var lookupAlwaysSet = map[string][]string{
	"mengi_cluster":  {},
	"mengi_database": {},
	"mengi_deployment": {
		"additional_ports.port", "backups.enabled", "backups.retention_days", "backups.schedule",
		"environment_variables.name", "health_checks.liveness.enabled", "health_checks.readiness.enabled",
		"health_checks.startup.enabled", "volumes.path", "volumes.size_gb",
	},
	"mengi_organization": {},
}

// markNullableLookupResults marks optional each read-only data source list,
// object and attribute inside one that lookupAlwaysSet does not name. It
// fails on a data source lookupAlwaysSet leaves out, and on a name in it that
// is no such attribute, so a Terraform provider change cannot slip past it.
func markNullableLookupResults(p *tfbridge.ProviderInfo) error {
	var problems []string
	p.P.DataSourcesMap().Range(func(name string, ds shim.Resource) bool {
		alwaysSet, ok := lookupAlwaysSet[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("data source %s is missing from lookupAlwaysSet", name))
			return true
		}
		unseen := map[string]bool{}
		for _, attr := range alwaysSet {
			unseen[attr] = true
		}
		if p.DataSources == nil {
			p.DataSources = map[string]*tfbridge.DataSourceInfo{}
		}
		if p.DataSources[name] == nil {
			p.DataSources[name] = &tfbridge.DataSourceInfo{}
		}
		info := p.DataSources[name]
		visitAttributes(ds.Schema(), nil, func(path []string, s shim.Schema) {
			readOnly := s.Computed() && !s.Optional() && !s.Required()
			nested := len(path) > 1 || s.Elem() != nil
			if !readOnly || !nested {
				return
			}
			attr := attributeName(path)
			if slices.Contains(alwaysSet, attr) {
				delete(unseen, attr)
				return
			}
			schemaInfoAt(&info.Fields, path).MarkAsOptional = tfbridge.True()
		})
		for attr := range unseen {
			problems = append(problems, fmt.Sprintf("%s.%s in lookupAlwaysSet is no read-only list, object or "+
				"attribute inside one", name, attr))
		}
		return true
	})
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

// visitAttributes calls visit with every attribute below m and its path:
// attribute names, with "" for each step into an element. The steps are the
// ones the bridge's schema generator takes to find an attribute's SchemaInfo,
// which steps into Elem for a nested object too, not only for a collection.
func visitAttributes(m shim.SchemaMap, path []string, visit func([]string, shim.Schema)) {
	m.Range(func(key string, s shim.Schema) bool {
		attrPath := append(slices.Clip(path), key)
		visit(attrPath, s)
		visitElements(s, attrPath, visit)
		return true
	})
}

func visitElements(s shim.Schema, path []string, visit func([]string, shim.Schema)) {
	switch elem := s.Elem().(type) {
	case shim.Resource:
		visitAttributes(elem.Schema(), append(slices.Clip(path), ""), visit)
	case shim.Schema:
		visitElements(elem, append(slices.Clip(path), ""), visit)
	}
}

// attributeName is path's dotted attribute name.
func attributeName(path []string) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(path), func(step string) bool { return step == "" }), ".")
}

// schemaInfoAt returns the SchemaInfo at path below fields, creating the ones
// on the way that do not exist yet.
func schemaInfoAt(fields *map[string]*tfbridge.SchemaInfo, path []string) *tfbridge.SchemaInfo {
	var info *tfbridge.SchemaInfo
	for _, step := range path {
		if step == "" {
			if info.Elem == nil {
				info.Elem = &tfbridge.SchemaInfo{}
			}
			info = info.Elem
		} else {
			if *fields == nil {
				*fields = map[string]*tfbridge.SchemaInfo{}
			}
			if (*fields)[step] == nil {
				(*fields)[step] = &tfbridge.SchemaInfo{}
			}
			info = (*fields)[step]
		}
		fields = &info.Fields
	}
	return info
}
