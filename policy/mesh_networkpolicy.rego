package mesh.networkpolicy

import rego.v1

deny contains msg if {
	some entry in input
	doc := entry.contents
	doc.kind == "NetworkPolicy"
	some rule in doc.spec.ingress
	rule.ports
	some peer in rule.from
	not peer.ipBlock
	not mesh_port_admitted(rule)
	msg := sprintf("NetworkPolicy %s admits peers on app ports without 15008/TCP; ambient mesh traffic arrives on HBONE 15008", [doc.metadata.name])
}

mesh_port_admitted(rule) if {
	some port in rule.ports
	port.port == 15008
}
