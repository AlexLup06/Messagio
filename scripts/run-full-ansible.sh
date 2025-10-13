#!/bin/bash
set -euo pipefail

cd ~/infra/ansible

for file in \
  ansible-gcp-configure-nodes.yml \
  ansible-k8s-install.yml \
  ansible-create-cluster.yml \
  ansible-workers-join.yml \
  ansible-install-nginx-ingress.yml \
  ansible-setup-gcepd.yml \
  ansible-install-gce-csi-driver.yml \
  ansible-create-standard-storageclass.yml \
  ansible-setup-artifact-pull-access.yml \
  ansible-start-deployment.yml \

  echo -e "\nRunning $file ..."
  ansible-playbook "$file"
  echo -e "\nCompleted $file\n---------------------------------------------"
done
