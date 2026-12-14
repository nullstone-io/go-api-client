package types

// ModuleVersionInclude names a set of large fields that a module versions list can carry for each version
type ModuleVersionInclude string

const (
	// ModuleVersionIncludeManifest adds the module manifest to each listed version
	ModuleVersionIncludeManifest ModuleVersionInclude = "manifest"
	// ModuleVersionIncludeDocs adds the readme and changelog to each listed version
	ModuleVersionIncludeDocs ModuleVersionInclude = "docs"
)
