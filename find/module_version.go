package find

import (
	"context"
	"fmt"
	"gopkg.in/nullstone-io/go-api-client.v0"
	"gopkg.in/nullstone-io/go-api-client.v0/artifacts"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

// ModuleVersion finds the version of a module that matches moduleSourceVersion ("latest" or an exact version).
// It returns nil when the module has no matching version.
//
// A module can have hundreds of versions, each with a large manifest.
// To keep the lookup small, the versions are listed without manifests to pick the match,
// then only the matching version is fetched in full.
func ModuleVersion(ctx context.Context, cfg api.Config, moduleSource, moduleSourceVersion string) (*types.ModuleVersion, error) {
	ms, err := artifacts.ParseSource(moduleSource)
	if err != nil {
		return nil, err
	}
	ms.OverrideBaseAddress(&cfg)

	client := api.Client{Config: cfg}
	versions, err := client.ModuleVersions().ListInclude(ctx, ms.OrgName, ms.ModuleName)
	if err != nil {
		return nil, fmt.Errorf("error retrieving module versions: %w", err)
	} else if versions == nil {
		return nil, fmt.Errorf("module %s does not exist in organization %s", ms.ModuleName, ms.OrgName)
	} else if len(versions) < 1 {
		return nil, nil
	}

	match := types.ModuleVersions(versions).Find(moduleSourceVersion)
	if match == nil {
		return nil, nil
	}

	mv, err := client.ModuleVersions().Get(ctx, ms.OrgName, ms.ModuleName, match.Version)
	if err != nil {
		return nil, fmt.Errorf("error retrieving module version %s: %w", match.Version, err)
	}
	return mv, nil
}
