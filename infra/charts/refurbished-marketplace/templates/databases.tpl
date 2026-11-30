{{- $dbServices := dict }}
{{- range $name, $svc := .Values.services }}
{{- if and $svc.enabled $svc.db }}
{{- $_ := set $dbServices $name $svc }}
{{- end }}
{{- end }}
{{- $initName := first (keys $dbServices | sortAlpha) }}
{{- $initService := index $dbServices $initName }}
---
apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata:
  name: {{ $.Values.database.clusterName }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "3"
spec:
  {{- with $.Values.databaseNodeSelector }}
  affinity:
    nodeSelector:
      {{- toYaml . | nindent 6 }}
  {{- end }}
  instances: {{ $.Values.database.instances }}
  postgresql:
    parameters:
      wal_level: "logical"
      shared_buffers: {{ $.Values.database.sharedBuffers | quote }}
      max_connections: {{ $.Values.database.maxConnections | quote }}
  managed:
    roles:
{{- range $name, $svc := $dbServices }}
      - name: {{ default (printf "%s_app" $name) $svc.db.owner | quote }}
        login: true
        passwordSecret:
          name: {{ $svc.db.secretName }}
      - name: {{ $svc.db.runtimeRole | quote }}
        login: true
        passwordSecret:
          name: {{ $svc.db.runtimeSecretName }}
      - name: {{ $svc.db.cdcRole | quote }}
        login: true
        replication: true
        passwordSecret:
          name: {{ $svc.db.cdcSecretName }}
{{- end }}
  storage:
    size: {{ $.Values.database.storageSize | quote }}
  resources:
    {{- toYaml $.Values.database.resources | nindent 4 }}
  bootstrap:
    initdb:
      database: {{ $initService.db.name | quote }}
      owner: {{ default (printf "%s_app" $initName) $initService.db.owner | quote }}
      secret:
        name: {{ $initService.db.secretName }}
{{- range $name, $svc := $dbServices }}
{{- if ne $name $initName }}
---
apiVersion: postgresql.cnpg.io/v1
kind: Database
metadata:
  name: {{ printf "%s-%s" $.Values.database.clusterName $name }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    argocd.argoproj.io/sync-wave: "4"
spec:
  cluster:
    name: {{ $.Values.database.clusterName }}
  name: {{ $svc.db.name | quote }}
  owner: {{ default (printf "%s_app" $name) $svc.db.owner | quote }}
  ensure: present
{{- end }}
{{- end }}
