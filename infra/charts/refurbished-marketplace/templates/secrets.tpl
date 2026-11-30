{{- range $name, $svc := .Values.services }}
{{- if and $svc.enabled $svc.db }}
{{- range $credential := list (dict "name" $svc.db.secretName "user" (default (printf "%s_app" $name) $svc.db.owner)) (dict "name" $svc.db.runtimeSecretName "user" $svc.db.runtimeRole) (dict "name" $svc.db.cdcSecretName "user" $svc.db.cdcRole) }}
---
apiVersion: generators.external-secrets.io/v1alpha1
kind: Password
metadata:
  name: {{ $credential.name }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "2"
spec:
  length: 32
  symbols: 0
  allowRepeat: true
---
apiVersion: external-secrets.io/v1
kind: ExternalSecret
metadata:
  name: {{ $credential.name }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "2"
spec:
  refreshInterval: "0"
  target:
    name: {{ $credential.name }}
    creationPolicy: Owner
    template:
      metadata:
        labels:
          cnpg.io/reload: "true"
      type: kubernetes.io/basic-auth
      engineVersion: v2
      data:
        username: {{ $credential.user | quote }}
        password: '{{ "{{ .password }}" }}'
  dataFrom:
    - sourceRef:
        generatorRef:
          apiVersion: generators.external-secrets.io/v1alpha1
          kind: Password
          name: {{ $credential.name }}
{{- end }}
{{- end }}
{{- end }}
{{- $authSecrets := dict }}
{{- range $name, $svc := .Values.services }}
{{- if and $svc.enabled $svc.auth }}
{{- $_ := set $authSecrets $svc.auth.secretName $svc.auth.secretKey }}
{{- end }}
{{- end }}
{{- range $secretName, $secretKey := $authSecrets }}
---
apiVersion: generators.external-secrets.io/v1alpha1
kind: Password
metadata:
  name: {{ $secretName }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "2"
spec:
  length: 64
  symbols: 0
  allowRepeat: true
---
apiVersion: external-secrets.io/v1
kind: ExternalSecret
metadata:
  name: {{ $secretName }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "2"
spec:
  refreshInterval: "0"
  target:
    name: {{ $secretName }}
    creationPolicy: Owner
    template:
      engineVersion: v2
      data:
        {{ $secretKey }}: '{{ "{{ .password }}" }}'
  dataFrom:
    - sourceRef:
        generatorRef:
          apiVersion: generators.external-secrets.io/v1alpha1
          kind: Password
          name: {{ $secretName }}
{{- end }}
