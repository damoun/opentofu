// Copyright (c) The OpenTofu Authors
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2023 HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package command

import (
	"strings"
	"testing"

	"github.com/opentofu/svchost"

	"github.com/opentofu/opentofu/internal/addrs"
)

func TestParseOCIMirrorURITemplate(t *testing.T) {
	tests := map[string]struct {
		template string
		wantErr  string
	}{
		"valid with namespace and type": {
			template: "example.com/providers/{namespace}/{type}",
		},
		"valid with hostname namespace and type": {
			template: "example.com/{hostname}/{namespace}/{type}",
		},
		"missing type": {
			template: "example.com/providers/{namespace}/fixed",
			wantErr:  "template must include both {namespace} and {type}",
		},
		"missing namespace": {
			template: "example.com/providers/fixed/{type}",
			wantErr:  "template must include both {namespace} and {type}",
		},
		"missing both": {
			template: "example.com/providers/fixed/fixed",
			wantErr:  "template must include both {namespace} and {type}",
		},
		"invalid uri template syntax": {
			template: "example.com/{bad operator}/{type}",
			wantErr:  "invalid URI template for -oci-mirror",
		},
		"no registry domain": {
			template: "{namespace}:{type}",
			wantErr:  "valid OCI repository address",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			fn, err := parseOCIMirrorURITemplate(tc.template)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if got := err.Error(); !strings.Contains(got, tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if fn == nil {
				t.Fatal("expected non-nil mapping function")
			}
		})
	}
}

func TestParseOCIMirrorURITemplate_expansion(t *testing.T) {
	tests := map[string]struct {
		template   string
		provider   addrs.Provider
		wantDomain string
		wantRepo   string
		wantErr    string
	}{
		"default registry without hostname": {
			template:   "mirror.example.com/providers/{namespace}/{type}",
			provider:   addrs.MustParseProviderSourceString("hashicorp/aws"),
			wantDomain: "mirror.example.com",
			wantRepo:   "providers/hashicorp/aws",
		},
		"default registry with hostname in template": {
			template:   "mirror.example.com/{hostname}/{namespace}/{type}",
			provider:   addrs.MustParseProviderSourceString("hashicorp/aws"),
			wantDomain: "mirror.example.com",
			wantRepo:   "registry.opentofu.org/hashicorp/aws",
		},
		"non-default registry with hostname": {
			template: "mirror.example.com/{hostname}/{namespace}/{type}",
			provider: addrs.Provider{
				Hostname:  svchost.Hostname("custom.registry.example.com"),
				Namespace: "myns",
				Type:      "myprovider",
			},
			wantDomain: "mirror.example.com",
			wantRepo:   "custom.registry.example.com/myns/myprovider",
		},
		"registry with port in hostname": {
			template: "{hostname}/{namespace}/{type}",
			provider: addrs.Provider{
				Hostname:  svchost.Hostname("localhost:8080"),
				Namespace: "myns",
				Type:      "myprovider",
			},
			wantDomain: "localhost:8080",
			wantRepo:   "myns/myprovider",
		},
		"non-default registry without hostname errors": {
			template: "mirror.example.com/providers/{namespace}/{type}",
			provider: addrs.Provider{
				Hostname:  svchost.Hostname("custom.registry.example.com"),
				Namespace: "myns",
				Type:      "myprovider",
			},
			wantErr: "must include {hostname}",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			fn, err := parseOCIMirrorURITemplate(tc.template)
			if err != nil {
				t.Fatalf("unexpected parse error: %s", err)
			}

			domain, repo, err := fn(tc.provider)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected expansion error: %s", err)
			}
			if domain != tc.wantDomain {
				t.Errorf("domain: got %q, want %q", domain, tc.wantDomain)
			}
			if repo != tc.wantRepo {
				t.Errorf("repo: got %q, want %q", repo, tc.wantRepo)
			}
		})
	}
}
