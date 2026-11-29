package secrets

import rego.v1

deny contains msg if {
	some entry in input
	doc := entry.contents
	regex.match(`DOPPLER_(CONFIG|PROJECT|TOKEN)`, json.marshal(doc))
	msg := sprintf("%s %s must not set Doppler config in Helm or Argo values", [doc.kind, doc.metadata.name])
}

deny contains msg if {
	some entry in input
	doc := entry.contents
	doc.kind in {"SecretStore", "ClusterSecretStore"}
	msg := sprintf("%s %s: the marketplace has no secret store; secrets are generated", [doc.kind, doc.metadata.name])
}

deny contains msg if {
	some entry in input
	doc := entry.contents
	doc.kind == "ExternalSecret"
	doc.spec.secretStoreRef
	msg := sprintf("ExternalSecret %s must generate its data and not read a store", [doc.metadata.name])
}
