package mocks

import (
	"encoding/json"
	"github.com/gorilla/mux"
	"github.com/nullstone-io/module/config"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
	"net/http"
	"strings"
)

// ListModuleVersions serves the versions of a single module: the list and each version by name.
// The list leaves out manifests unless the request asks for them with `include`, or sends no `include` at all.
func ListModuleVersions(router *mux.Router, orgName, moduleName string, versions []types.ModuleVersion) {
	router.Methods(http.MethodGet).
		Path("/orgs/{orgName}/modules/{moduleName}/versions").
		HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			vars := mux.Vars(r)
			if vars["orgName"] != orgName || vars["moduleName"] != moduleName {
				http.NotFound(w, r)
				return
			}

			withManifest := true
			if r.URL.Query().Has("include") {
				withManifest = false
				for _, include := range strings.Split(r.URL.Query().Get("include"), ",") {
					if include == string(types.ModuleVersionIncludeManifest) {
						withManifest = true
					}
				}
			}

			result := make([]types.ModuleVersion, 0)
			for _, mv := range versions {
				if !withManifest {
					mv.Manifest = config.Manifest{}
				}
				result = append(result, mv)
			}
			raw, _ := json.Marshal(result)
			w.Write(raw)
		})
	router.Methods(http.MethodGet).
		Path("/orgs/{orgName}/modules/{moduleName}/versions/{version}").
		HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			vars := mux.Vars(r)
			if vars["orgName"] == orgName && vars["moduleName"] == moduleName {
				for _, mv := range versions {
					if mv.Version == vars["version"] {
						raw, _ := json.Marshal(mv)
						w.Write(raw)
						return
					}
				}
			}
			http.NotFound(w, r)
		})
}
