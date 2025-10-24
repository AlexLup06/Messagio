#!/bin/bash
set -e


cd infra/terraform && terraform destroy \
  -target=google_compute_firewall.cluster_rules \
  -target=google_compute_firewall.internal \
  -target=google_compute_instance.master \
  -target=google_compute_instance.worker[0] \
  -target=google_compute_instance.worker[1] \
  -target=google_compute_network.vpc_network \
  -target=google_compute_subnetwork.vpc_subnet
