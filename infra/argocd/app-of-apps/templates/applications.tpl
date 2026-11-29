{{- with .Files.Get "release.yaml" }}
{{- $_ := set $ "Values" (mergeOverwrite (deepCopy $.Values) (fromJson .)) }}
{{- end }}
{{- range $name, $app := .Values.apps }}
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: {{ $name }}
  namespace: {{ $.Values.tenant }}
  finalizers:
    - resources-finalizer.argocd.argoproj.io/foreground
  annotations:
    argocd.argoproj.io/sync-wave: {{ $app.syncWave | quote }}
spec:
  project: {{ $.Values.tenant }}
  source:
    repoURL: {{ $.Values.repoURL | quote }}
    targetRevision: {{ $.Values.targetRevision | quote }}
    path: {{ $app.path }}
    helm:
      releaseName: {{ $app.releaseName }}
{{- with $app.valueFiles }}
      valueFiles:
{{- range . }}
        - {{ . | quote }}
{{- end }}
{{- end }}
{{- if $app.injectGlobalImages }}
      values: |
        global:
          imageRegistry: {{ $.Values.global.imageRegistry }}
          imageTags: {{ $.Values.global.imageTags | toJson }}
          imagePullPolicy: {{ $.Values.global.imagePullPolicy | quote }}
{{- end }}
  destination:
    server: https://kubernetes.default.svc
    namespace: {{ $.Values.tenant }}
{{- with $app.ignoreDifferences }}
  ignoreDifferences:
{{- toYaml . | nindent 4 }}
{{- end }}
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    retry:
{{- toYaml $.Values.syncRetry | nindent 6 }}
    syncOptions:
      - ServerSideApply=true
      - SkipDryRunOnMissingResource=true
{{- if $app.ignoreDifferences }}
      - RespectIgnoreDifferences=true
{{- end }}
{{- end }}
