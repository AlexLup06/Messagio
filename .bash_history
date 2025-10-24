ls -l
cd infra/terraform/
terraform init
terraform validate
ssh-keygen -t rsa -b 2048
terraform validate
terraform plan
terraform init
terraform validate
terraform plan
terraform apply
terraform destory
terraform destroy
terraform init
terraform validate
terraform apply
cd ../ansible/
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook -i gcphost ansible-gcp-configure-nodes.yml
ansible-playbook -i gcphost ansible-gcp-configure-nodes.yml
a
a
ansible-playbook -i gcphost ansible-gcp-configure-nodes.yml
ansible-inventory -i gcphost --list
ansible-inventory -i gcphost --list
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook ansible-gcp-configure-nodes.yml
cat gcphosts 
ansible-inventory -i gcphost --list
ansible-inventory -i gcphosts --list
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook -i gcphosts ansible-gcp-configure-nodes.yml
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook ansible-gcp-configure-nodes.yml
clear
clear
ansible-playbook ansible-gcp-configure-nodes.yml
ssh -i /root/.ssh/id_rsa ubuntu@34.65.77.236 uptime
ansible all -m ping
rm -rf /root/.ansible/cp/
mkdir -p /root/.ansible/cp/
chmod 700 /root/.ansible/cp/
ansible all -m ping
ansible-playbook ansible-gcp-configure-nodes.yml
ansible-playbook ansible-k8s-install.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-create-cluster.yml
ansible-playbook ansible-workers-join.yml
ansible-playbook ansible-start-deployment.yml
kubectl get svc -A
ls -l /etc/kubernetes/admin.conf
hostname
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
gcloud auth login
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-start-deployment.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
gcloud container clusters describe <cluster-name> --zone <zone>   --format="value(privateClusterConfig.enablePrivateNodes, network, subnetwork)"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services enable compute.googleapis.com container.googleapis.com
kubectl get svc gateway
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-delete-deployment.yml 
ansible-playbook ansible-gcp-configure-nodes.yml 
ansible-playbook ansible-k8s-install.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-workers-join.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-workers-join.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west6-a" "worker1" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
echo "kubeadm join 10.172.0.15:6443 --token abcdef.0123456789abcdef --discovery-token-ca-cert-hash sha256:xxxx" > /tmp/kubernetes_join_command
ansible-playbook ansible-workers-join.yml
echo "kubeadm join 10.172.0.15:6443 --token teh9o5.q2w5f3qoz9w34gf8 --discovery-token-ca-cert-hash sha256:e32c80c9b5318dbb963fe15b37baa957286c66acb54bf7b374307b6f5382793c" > /tmp/kubernetes_join_command
ansible-playbook ansible-workers-join.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-start-deployment.yml 
ansible-playbook ansible-start-deployment.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
kubectl get svc -n ingress-nginx
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-install-ingress.yml
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-start-deployment.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
PROJECT_ID=$(gcloud config get-value project)
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format='value(projectNumber)')
echo "Project ID: $PROJECT_ID"
echo "Project Number: $PROJECT_NUMBER"
gcloud projects describe agisit-2526-website-1117011 --format='value(projectNumber)'
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-galaxy collection install google.cloud
ansible-galaxy collection list | grep google.cloud
ansible-galaxy collection list | grep google.cloud
ansible-playbook ansible-grant-gcp-iam.yml 
ansible --version
ansible-galaxy collection install google.cloud --upgrade
ansible-galaxy collection list | grep google.cloud
ansible-doc google.cloud.gcp_iam_policy
ansible-galaxy collection install google.cloud.iam
ansible-galaxy collection install google.cloud
ansible-galaxy collection list | grep google
ansible-doc -l | grep google.cloud
ansible-playbook ansible-grant-gcp-iam.yml 
apt update && apt install -y jq
ansible-playbook ansible-grant-gcp-iam.yml
ansible-playbook ansible-grant-gcp-iam.yml
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-create-cluster.yml 
kubectl get nodes -o wide
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
sudo grep -n -- "--cloud-provider" /etc/kubernetes/manifests/kube-controller-manager.yaml || true
grep -n -- "--cloud-provider" /etc/kubernetes/manifests/kube-controller-manager.yaml || true
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-workers-join.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-workers-join.yml 
cat /etc/host
cat /etc/hosts
ansible-playbook ansible-workers-join.yml 
gcloud compute ssh --zone "europe-west6-a" "worker1" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-workers-join.yml 
ansible-playbook ansible-workers-join.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-start-deployment.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-start-deployment.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml 
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
mkdir -p /root/gce-pd-sa
cp /root/infra/terraform/*.json /root/gce-pd-sa/cloud-sa.json
cp /root/infra/terraform/*.json /root/gce-pd-sa/cloud-sa.json
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
gcloud auth login
gcloud auth application-default login
gcloud auth login
gcloud projects get-iam-policy agisit-2526-website-1117011   --flatten="bindings[].members"   --filter="bindings.members:1096631271235-compute@developer.gserviceaccount.com"   --format="table(bindings.role)"
ansible-playbook ansible-install-gce-csi-driver.yml
gcloud projects get-iam-policy
gcloud auth list
clear
ansible-playbook ansible-install-gce-csi-driver.yml
clear
clear
ansible-playbook ansible-install-gce-csi-driver.yml
ansible-playbook ansible-install-gce-csi-driver.yml
clear
ansible-playbook ansible-install-gce-csi-driver.yml
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
clear
ansible-playbook ansible-install-gce-csi-driver.yml
clear
ansible-playbook ansible-install-gce-csi-driver.yml
ansible-playbook ansible-install-gce-csi-driver.yml
clear
ansible-playbook ansible-install-gce-csi-driver.yml
clear
ansible-playbook ansible-install-gce-csi-driver.yml
ansible-playbook ansible-install-gce-csi-driver.yml
clear
gcloud compute ssh --zone "europe-west6-a" "master" --project "agisit-2526-website-1117011"
echo $GOOGLE_APPLICATION_CREDENTIALS
export GOOGLE_APPLICATION_CREDENTIALS="/root/infra/terraform/agisit-2526-website-1117011-0b26c8f42f6e.json"
gcloud auth activate-service-account --key-file=$GOOGLE_APPLICATION_CREDENTIALS
jq -r '.client_email' $GOOGLE_APPLICATION_CREDENTIALS
SA_EMAIL=gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com
gcloud projects get-iam-policy agisit-2526-website-1117011   --flatten="bindings[].members"   --format='table(bindings.role)'   --filter="bindings.members:$SA_EMAIL"
cat /root/infra/terraform/agisit-2526-website-1117011-0b26c8f42f6e.json
echo $SA_EMAIL
gcloud projects get-iam-policy agisit-2526-website-1117011   --flatten="bindings[].members"   --format='table(bindings.role)'   --filter="bindings.members:$SA_EMAIL"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:$SA_EMAIL"   --role="roles/compute.storageAdmin"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:$SA_EMAIL"   --role="roles/compute.instanceAdmin.v1"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:$SA_EMAIL"   --role="roles/iam.serviceAccountUser"
gcloud auth list 
gcloud auth login
gcloud auth list
gcloud projects get-iam-policy agisit-2526-website-1117011   --flatten="bindings[].members"   --format='table(bindings.role)'   --filter="bindings.members:$SA_EMAIL"
export GOOGLE_APPLICATION_CREDENTIALS="/root/infra/terraform/agisit-2526-website-1117011-0b26c8f42f6e.json"
export SA_EMAIL=$(jq -r '.client_email' $GOOGLE_APPLICATION_CREDENTIALS)
echo "Using service account: $SA_EMAIL"
gcloud config set account alexander.lupatsiy@tecnico.ulisboa.pt
export GOOGLE_APPLICATION_CREDENTIALS="/root/infra/terraform/agisit-2526-website-1117011-0b26c8f42f6e.json"
export SA_EMAIL=$(jq -r '.client_email' $GOOGLE_APPLICATION_CREDENTIALS)
echo "Using service account: $SA_EMAIL"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com"   --role="roles/compute.storageAdmin"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com"   --role="roles/compute.instanceAdmin.v1"
gcloud projects add-iam-policy-binding agisit-2526-website-1117011   --member="serviceAccount:gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com"   --role="roles/iam.serviceAccountUser"
mkdir -p /root/gce-pd-sa
gcloud iam service-accounts keys create /root/gce-pd-sa/gce-pd-csi-driver-key.json   --iam-account=gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com
export GOOGLE_APPLICATION_CREDENTIALS="/root/gce-pd-sa/gce-pd-csi-driver-key.json"
export SA_EMAIL=$(jq -r '.client_email' $GOOGLE_APPLICATION_CREDENTIALS)
echo "Using service account: $SA_EMAIL"
gcloud iam service-accounts test-iam-permissions   $SA_EMAIL   --permissions compute.instances.get,compute.instances.attachDisk,compute.instances.detachDisk
gcloud iam service-accounts test-permissions
gcloud iam service-accounts test-iam-permissions   gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com   --permissions=compute.instances.get,compute.instances.attachDisk,compute.instances.detachDisk
gcloud iam service-accounts test-iam-permissions   "$SA_EMAIL"   --permissions=compute.instances.get,compute.instances.attachDisk,compute.instances.detachDisk
gcloud policy-troubleshoot iam   --principal=$SA_EMAIL   --full-resource-name=//compute.googleapis.com/projects/agisit-2526-website-1117011/zones/us-central1-a/instances/example-instance
gcloud policy-troubleshoot iam   --principal=$SA_EMAIL   --full-resource-name=//cloudresourcemanager.googleapis.com/projects/agisit-2526-website-1117011
gcloud iam list-testable-permissions   //compute.googleapis.com/projects/agisit-2526-website-1117011/zones/us-central1-a/instances/example-instance
gcloud policy-troubleshoot iam   --principal=gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com   --full-resource-name=//compute.googleapis.com/projects/agisit-2526-website-1117011/zones/us-central1-a/instances/<INSTANCE_NAME>
gcloud policy-troubleshoot iam   --principal=gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com   --full-resource-name=//compute.googleapis.com/projects/agisit-2526-website-1117011/zones/us-central1-a/instances/<INSTANCE_NAME>
gcloud policy-troubleshoot iam   --principal=gce-pd-csi-driver@agisit-2526-website-1117011.iam.gserviceaccount.com   --full-resource-name=//compute.googleapis.com/projects/agisit-2526-website-1117011/zones/us-central1-a/instances/<INSTANCE_NAME>
terraform destroy
cd ../terraform/
terraform destroy
terraform init
terraform plan
terraform apply
terraform apply
terraform init
terraform plan
terraform apply
terraform apply
terraform plan
terraform apply
cd ../ansible/
ansible-playbook ansible-confiure-nodes.yml
ansible-playbook ansible-gcp-configure-nodes.yml 
ansible-playbook ansible-k8s-install.yml 
gcloud auth list
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
gcloud auth login
gcloud config set project agisit-2526-website-1117011
ansible-playbook ansible-grant-gcp-iam.yml
gcloud auth list
gcloud auth list
gcloud auth list
gcloud auth activate-service-account --key-file=agisit-2526-website-1117011-9c83fd12e588.json
gcloud auth list
ansible-playbook ansible-grant-gcp-iam.yml
ansible-playbook ansible-grant-gcp-iam.yml
clear
ansible-playbook ansible-grant-gcp-iam.yml
  $ gcloud auth login
gcloud auth login
gcloud auth list
gcloud auth activate-service-account --key-file=agisit-2526-website-1117011-9c83fd12e588.json
gcloud auth list
ansible-playbook ansible-grant-gcp-iam.yml
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
clear
ansible-playbook ansible-grant-gcp-iam.yml
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-grant-gcp-iam.yml
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-workers-join.yml 
ansible-playbook ansible-install-nginx-ingress.yml 
ansible-playbook ansible-install-nginx-ingress.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
terraform destroy
cd ../terraform/
terraform destory
terraform destroy
terraform apply
cd ../ansible/
ansible-playbook ansible-gcp-configure-nodes.yml 
ansible-playbook ansible-k8s-install.yml 
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-workers-join.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
pip install google-auth google-auth-httplib2 google-api-python-client google-cloud-storage
sudo apt install python3-googleapi python3-google-auth python3-google-auth-httplib2
apt install python3-googleapi python3-google-auth python3-google-auth-httplib2
ansible-playbook ansible-grant-gcp-iam.yml 
clear
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-grant-gcp-iam.yml 
ls -l /root/infra/ansible/agisit-2526-website-1117011-9c83fd12e588.json
ls -l /root/infra/ansible/agisit-2526-website-1117011-9c83fd12e588.json
ansible-playbook ansible-grant-gcp-iam.yml  
ansible-playbook ansible-grant-gcp-iam.yml 
ansible-playbook ansible-activate-gcp-sa.yml 
kubectl get nodes -o wide
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
gcloud auth list
clear
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ls /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver/deploy/kubernetes/overlays
ls /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver/deploy/kubernetes/overlays
ansible-playbook ansible-install-gce-csi-driver.yml 
ls /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver/deploy/kubernetes/overlays
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
ls -ld /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver/deploy/kubernetes/overlays/stable-1-24
file /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver/deploy/kubernetes/overlays/stable-1-24
ansible-playbook ansible-install-gce-csi-driver.yml 
cd ../terraform/
terraform destroy
terraform apply
cd ../ansible/
ansible-playbook ansible-gcp-configure-nodes.yml 
ansible-playbook ansible-k8s-install.yml 
ansible-playbook ansible-create-cluster.yml 
ansible-playbook ansible-workers-join.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-setup-gcepd.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
clear
ansible-playbook ansible-setup-gcepd.yml 
cd /root/go/src/sigs.k8s.io/gcp-compute-persistent-disk-csi-driver
git fetch --tags
git tag -l
git status
git checkout release-1.21
git status
cd /
ls -l
cd /root/infra/ansible/
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-install-gce-csi-driver.yml 
ansible-playbook ansible-create-standard-storageclass.yml 
ansible-playbook ansible-create-standard-storageclass.yml 
ansible-playbook ansible-create-standard-storageclass.yml 
ansible-playbook ansible-create-standard-storageclass.yml 
ssh-keygen -f /root/.ssh/known_hosts -R 34.76.83.216
ansible-playbook ansible-create-standard-storageclass.yml 
ssh root@34.76.83.216
ssh ubuntu@34.76.83.216
ssh-keygen -f /root/.ssh/known_hosts -R 34.76.83.216
ansible-playbook ansible-create-standard-storageclass.yml 
ansible master -m ping -i inventory.ini
ansible master -m ping -i gcphosts
clear
ansible-playbook ansible-create-standard-storageclass.yml 
cd ../..
./scripts/build_and_push.sh 
chmod +x ./scripts/build_and_push.sh 
./scripts/build_and_push.sh 
PROJECT_ID=$(gcloud config get-value project)
gcloud iam service-accounts create gitlab-ci   --display-name="GitLab CI/CD Service Account"
gcloud projects add-iam-policy-binding $PROJECT_ID   --member="serviceAccount:gitlab-ci@$PROJECT_ID.iam.gserviceaccount.com"   --role="roles/artifactregistry.writer"
gcloud iam service-accounts keys create key.json   --iam-account=gitlab-ci@$PROJECT_ID.iam.gserviceaccount.com
ls -l
cat key.json 
sudo apt update
sudo apt install -y curl
curl -L https://packages.gitlab.com/install/repositories/runner/gitlab-runner/script.deb.sh | sudo bash
sudo apt install -y gitlab-runner
apt install -y curl
curl -L https://packages.gitlab.com/install/repositories/runner/gitlab-runner/script.deb.sh | sudo bash
curl -L https://packages.gitlab.com/install/repositories/runner/gitlab-runner/script.deb.sh | bash
apt install -y gitlab-runner
gitlab-runner --version
gitlab-runner register  --url https://gitlab.rnl.tecnico.ulisboa.pt  --token glrt-t3_psATXghEFvUi_dUQFzAk
gitlab-runner run
gitlab-runner list
gitlab-runner list
systemctl status gitlab-runner
gitlab-runner run
ls -l
./scripts/build_and_push.sh 
apt install -y ca-certificates curl gnupg lsb-release
mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg
echo   "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] \
  https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" |   tee /etc/apt/sources.list.d/docker.list > /dev/null
apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
docker --version
apt update
apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
docker --version
./scripts/build_and_push.sh 
systemctl enable docker
systemctl start docker
dockerd &
./scripts/build_and_push.sh 
sudo dockerd --storage-driver=vfs &
apt install -y fuse-overlayfs
dockerd --storage-driver=fuse-overlayfs &
whoami
./scripts/build_and_push.sh 
systemctl start docker
nohup dockerd --iptables=false --storage-driver=vfs > /var/log/dockerd.log 2>&1 &
docker ps
./scripts/build_and_push.sh 
exit
cd infra/terraform/
terraform destroy
exit
ls -l
gcloud auth list
exit
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
gcloud compute instances list --project=agisit-2526-website-1117011
gcloud compute ssh master --zone=europe-west1-b --project=agisit-2526-website-111701111
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
ssh ubuntu@34.52.148.11 -i ~/.ssh/id_rsa
ssh ubuntu@34.52.148.11 -i ~/.ssh/id_rsa
gcloud compute firewall-rules list --project=agisit-2526-website-111701111
gcloud compute firewall-rules list --project=agisit-2526-website-1117011
ping 34.52.148.11
gcloud compute instances describe master   --zone=europe-west1-b   --project=agisit-2526-website-1117011   --format="value(tags.items)"
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
kubectl get ingress
kubectl describe ingress gateway-ingress
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
ip route | grep 10.96
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
exit
gcloud compute ssh --zone "europe-west1-b" "master" --project "agisit-2526-website-1117011"
quit
exit
