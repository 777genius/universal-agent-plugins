module github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins

go 1.26.12

toolchain go1.26.12

replace github.com/777genius/plugin-kit-ai/install/integrationctl => ../

require (
	github.com/777genius/plugin-kit-ai/install/integrationctl v0.0.0-20260919103549-148794ac5947
	github.com/Masterminds/semver/v3 v3.5.0
	github.com/creachadair/tomledit v0.0.29
	github.com/dlclark/regexp2 v1.12.0
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/tailscale/hujson v0.0.0-20260302212456-ecc657c15afd
	golang.org/x/mod v0.42.0
	golang.org/x/net v0.63.0
	golang.org/x/sync v0.25.0
	golang.org/x/sys v0.50.0
	golang.org/x/text v0.44.0
	gopkg.in/yaml.v3 v3.0.1
)
