{{- define "flash-sale.name" -}}
{{- .Chart.Name -}}
{{- end -}}

{{- define "flash-sale.fullname" -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "flash-sale.labels" -}}
app.kubernetes.io/name: {{ include "flash-sale.name" . }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

