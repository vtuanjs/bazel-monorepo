include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "env" {
  path   = find_in_parent_folders("env.hcl")
  expose = true
}

include "group" {
  path   = find_in_parent_folders("observability.hcl")
  expose = true
}

dependency "namespace" {
  config_path = "../namespace"

  mock_outputs = {
    name = "monitoring"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

dependency "loki" {
  config_path = "../loki"

  mock_outputs                            = {}
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/observability//alloy"
}

inputs = {
  namespace = dependency.namespace.outputs.name
  loki_url  = "http://loki.${include.group.locals.monitoring_ns}.svc.cluster.local:3100/loki/api/v1/push"

  alloy_config = <<-ALLOY
    // Discover pods with the label app=iam-service and tail their stdout/stderr.
    discovery.kubernetes "pods" {
      role = "pod"
      namespaces {
        names = ["develop"]
      }
      selectors {
        role  = "pod"
        label = "app=iam-service"
      }
    }

    discovery.relabel "pods" {
      targets = discovery.kubernetes.pods.targets

      rule {
        source_labels = ["__meta_kubernetes_pod_name"]
        target_label  = "pod"
      }
      rule {
        source_labels = ["__meta_kubernetes_namespace"]
        target_label  = "namespace"
      }
      rule {
        source_labels = ["__meta_kubernetes_pod_label_app"]
        target_label  = "app"
      }
    }

    loki.source.kubernetes "pods" {
      targets    = discovery.relabel.pods.output
      forward_to = [loki.process.json_logs.receiver]
    }

    loki.process "json_logs" {
      stage.json {
        expressions = {
          level = "level",
          msg   = "msg",
          time  = "time",
        }
      }

      stage.timestamp {
        source = "time"
        format = "RFC3339Nano"
      }

      stage.labels {
        values = {
          level = "",
        }
      }

      forward_to = [loki.write.default.receiver]
    }

    loki.write "default" {
      endpoint {
        url = "http://loki.${include.group.locals.monitoring_ns}.svc.cluster.local:3100/loki/api/v1/push"
      }
    }
  ALLOY
}
