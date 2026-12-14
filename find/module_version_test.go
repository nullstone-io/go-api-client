package find

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/gorilla/mux"
	"github.com/nullstone-io/module/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/nullstone-io/go-api-client.v0/mocks"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

func TestModuleVersion(t *testing.T) {
	manifestFor := func(output string) config.Manifest {
		return config.Manifest{Outputs: map[string]config.Output{output: {Type: "string"}}}
	}
	versions := []types.ModuleVersion{
		{Version: "0.1.0", ToolName: "terraform", Manifest: manifestFor("from_0_1_0")},
		{Version: "0.2.0", ToolName: "terraform", Manifest: manifestFor("from_0_2_0")},
		{Version: "0.10.0", ToolName: "terraform", Manifest: manifestFor("from_0_10_0")},
		{Version: "0.11.0+build.5", ToolName: "terraform", Manifest: manifestFor("from_build")},
	}

	tests := []struct {
		name         string
		source       string
		constraint   string
		versions     []types.ModuleVersion
		wantVersion  string
		wantOutput   string
		wantNil      bool
		wantErr      string
		wantRequests []string
	}{
		{
			name:        "latest skips versions with build metadata",
			source:      "nullstone/my-module",
			constraint:  "latest",
			versions:    versions,
			wantVersion: "0.10.0",
			wantOutput:  "from_0_10_0",
			wantRequests: []string{
				"/orgs/nullstone/modules/my-module/versions?include=none",
				"/orgs/nullstone/modules/my-module/versions/0.10.0",
			},
		},
		{
			name:        "exact version",
			source:      "nullstone/my-module",
			constraint:  "0.2.0",
			versions:    versions,
			wantVersion: "0.2.0",
			wantOutput:  "from_0_2_0",
			wantRequests: []string{
				"/orgs/nullstone/modules/my-module/versions?include=none",
				"/orgs/nullstone/modules/my-module/versions/0.2.0",
			},
		},
		{
			name:        "exact version with v prefix",
			source:      "nullstone/my-module",
			constraint:  "v0.1.0",
			versions:    versions,
			wantVersion: "0.1.0",
			wantOutput:  "from_0_1_0",
			wantRequests: []string{
				"/orgs/nullstone/modules/my-module/versions?include=none",
				"/orgs/nullstone/modules/my-module/versions/0.1.0",
			},
		},
		{
			name:       "no matching version",
			source:     "nullstone/my-module",
			constraint: "9.9.9",
			versions:   versions,
			wantNil:    true,
			wantRequests: []string{
				"/orgs/nullstone/modules/my-module/versions?include=none",
			},
		},
		{
			name:       "module without versions",
			source:     "nullstone/my-module",
			constraint: "latest",
			versions:   []types.ModuleVersion{},
			wantNil:    true,
			wantRequests: []string{
				"/orgs/nullstone/modules/my-module/versions?include=none",
			},
		},
		{
			name:       "module does not exist",
			source:     "nullstone/other-module",
			constraint: "latest",
			versions:   versions,
			wantErr:    "module other-module does not exist in organization nullstone",
			wantRequests: []string{
				"/orgs/nullstone/modules/other-module/versions?include=none",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var mu sync.Mutex
			requests := make([]string, 0)
			router := mux.NewRouter()
			router.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					requests = append(requests, r.URL.RequestURI())
					mu.Unlock()
					next.ServeHTTP(w, r)
				})
			})
			mocks.ListModuleVersions(router, "nullstone", "my-module", test.versions)
			apiClient := mocks.Client(t, "nullstone", router)

			got, err := ModuleVersion(context.Background(), apiClient.Config, test.source, test.constraint)
			assert.Equal(t, test.wantRequests, requests)
			if test.wantErr != "" {
				require.EqualError(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			if test.wantNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, test.wantVersion, got.Version)
			assert.Contains(t, got.Manifest.Outputs, test.wantOutput, "the matching version should carry its manifest")
		})
	}
}
