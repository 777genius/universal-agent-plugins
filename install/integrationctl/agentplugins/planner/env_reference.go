package planner

import "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"

// withholdEnvReference refuses an MCP server that carries a ${NAME} reference
// for a client that would read it as literal text. The entry is written
// verbatim, a bound one included, so every server the client would otherwise
// receive is checked. The value itself is never rewritten.
func withholdEnvReference(value domain.ComponentDecision, traits domain.ClientTraits, server domain.MCPServer) domain.ComponentDecision {
	if value.Support != domain.SupportUnsupported && ((traits.RefusesMCPEnvReferences && domain.HasMCPEnvReference(server.Decoded)) ||
		(traits.RefusesMCPEnvDefaultReferences && domain.HasMCPEnvDefaultReference(server.Decoded))) {
		value.Support, value.Reason = domain.SupportUnsupported, envInterpolationNotSupported
	}
	return value
}
