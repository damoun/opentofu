// Copyright (c) The OpenTofu Authors
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2023 HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package command

import (
	"fmt"
	"strings"

	"github.com/opentofu/svchost/uritemplates"

	"github.com/opentofu/opentofu/internal/addrs"
	"github.com/opentofu/opentofu/internal/command/cliconfig/ociauthconfig"
)

// parseOCIMirrorURITemplate parses an RFC 6570 Level 1 URI template for use
// with the -oci-mirror flag of tofu providers lock.
//
// The template must include {namespace} and {type}. {hostname} is optional
// but will be required at expansion time if any provider belongs to a registry
// other than registry.opentofu.org.
func parseOCIMirrorURITemplate(template string) (func(addrs.Provider) (registryDomain, repositoryName string, err error), error) {
	if err := uritemplates.ValidateLevel1(template); err != nil {
		return nil, fmt.Errorf("invalid URI template for -oci-mirror: %w", err)
	}

	if !strings.Contains(template, "{namespace}") || !strings.Contains(template, "{type}") {
		return nil, fmt.Errorf("invalid URI template for -oci-mirror: template must include both {namespace} and {type}")
	}

	hasHostname := strings.Contains(template, "{hostname}")

	trial, err := uritemplates.ExpandLevel1(template, map[string]string{
		"hostname":  "example.com",
		"namespace": "example-namespace",
		"type":      "example-type",
	})
	if err != nil {
		return nil, fmt.Errorf("invalid URI template for -oci-mirror: %w", err)
	}
	if _, _, err := ociauthconfig.ParseRepositoryAddressPrefix(trial); err != nil {
		return nil, fmt.Errorf("invalid URI template for -oci-mirror: template must produce a valid OCI repository address, e.g. \"registry.example.com/{namespace}/{type}\"")
	}

	return func(provider addrs.Provider) (string, string, error) {
		if !hasHostname && provider.Hostname != addrs.DefaultProviderRegistryHost {
			return "", "", fmt.Errorf(
				"-oci-mirror template must include {hostname} when locking providers from registries other than %s, but provider %s belongs to %s",
				addrs.DefaultProviderRegistryHost, provider, provider.Hostname,
			)
		}

		// Substitute {hostname} directly to avoid RFC 6570 percent-encoding
		// the colon in registry addresses that include a port (e.g. localhost:8080).
		withHost := strings.ReplaceAll(template, "{hostname}", provider.Hostname.String())
		expanded, err := uritemplates.ExpandLevel1(withHost, map[string]string{
			"namespace": provider.Namespace,
			"type":      provider.Type,
		})
		if err != nil {
			return "", "", fmt.Errorf("failed to expand -oci-mirror template for provider %s: %w", provider, err)
		}

		registryDomain, repositoryName, err := ociauthconfig.ParseRepositoryAddressPrefix(expanded)
		if err != nil {
			return "", "", fmt.Errorf("expanded -oci-mirror template %q is not a valid OCI repository address: %w", expanded, err)
		}
		return registryDomain, repositoryName, nil
	}, nil
}
