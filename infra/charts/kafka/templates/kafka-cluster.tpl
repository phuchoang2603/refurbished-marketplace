---
apiVersion: kafka.strimzi.io/v1
kind: KafkaNodePool
metadata:
  name: {{ printf "%s-dual-role" .Values.kafka.clusterName }}
  namespace: {{ $.Release.Namespace }}
  labels:
    strimzi.io/cluster: {{ .Values.kafka.clusterName }}
spec:
  replicas: {{ .Values.kafka.replicas }}
  roles:
    - controller
    - broker
  template:
    pod:
      securityContext:
{{- include "kafka.restrictedPodSecurityContext" . | nindent 8 }}
        fsGroup: 0
    kafkaContainer:
      securityContext:
{{- include "kafka.restrictedContainerSecurityContext" . | nindent 8 }}
    initContainer:
      securityContext:
{{- include "kafka.restrictedContainerSecurityContext" . | nindent 8 }}
{{- with .Values.kafka.jvmOptions }}
  jvmOptions:
{{ toYaml . | nindent 4 }}
{{- end }}
{{- with .Values.kafka.resources }}
  resources:
{{ toYaml . | nindent 4 }}
{{- end }}
  storage:
      type: jbod
      volumes:
        - id: 0
          type: persistent-claim
          size: {{ .Values.kafka.storage.size }}
          kraftMetadata: shared

---
apiVersion: kafka.strimzi.io/v1
kind: Kafka
metadata:
  name: {{ .Values.kafka.clusterName }}
  namespace: {{ $.Release.Namespace }}
  annotations:
    strimzi.io/node-pools: enabled
    strimzi.io/kraft: enabled
spec:
  kafka:
    version: {{ .Values.kafka.version }}
    metadataVersion: {{ .Values.kafka.metadataVersion }}
    listeners:
      - name: plain
        port: 9092
        type: internal
        tls: false
        networkPolicyPeers:
{{- include "kafka.clientPeers" . | nindent 10 }}
      - name: tls
        port: 9093
        type: internal
        tls: true
        networkPolicyPeers:
{{- include "kafka.clientPeers" . | nindent 10 }}
    config:
      auto.create.topics.enable: "false"
      offsets.topic.replication.factor: {{ .Values.kafka.replicationFactor }}
      transaction.state.log.replication.factor: {{ .Values.kafka.replicationFactor }}
      transaction.state.log.min.isr: {{ .Values.kafka.minInsyncReplicas }}
      default.replication.factor: {{ .Values.kafka.replicationFactor }}
      min.insync.replicas: {{ .Values.kafka.minInsyncReplicas }}
  entityOperator:
    template:
      pod:
        securityContext:
{{- include "kafka.restrictedPodSecurityContext" . | nindent 10 }}
      topicOperatorContainer:
        securityContext:
{{- include "kafka.restrictedContainerSecurityContext" . | nindent 10 }}
    topicOperator:
      reconciliationIntervalMs: 120000
{{- with .Values.entityOperator.topicOperator.jvmOptions }}
      jvmOptions:
{{ toYaml . | nindent 8 }}
{{- end }}
{{- with .Values.entityOperator.topicOperator.resources }}
      resources:
{{ toYaml . | nindent 8 }}
{{- end }}
