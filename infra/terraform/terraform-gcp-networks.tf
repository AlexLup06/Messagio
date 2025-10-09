# Create a custom VPC network for the Kubernetes cluster
resource "google_compute_network" "vpc_network" {
  name                    = "k8s-vpc"
  auto_create_subnetworks = false
}

# Create a subnetwork inside the VPC
resource "google_compute_subnetwork" "vpc_subnet" {
  name          = "k8s-subnet"
  ip_cidr_range = "10.10.0.0/16"
  region        = var.GCP_REGION
  network       = google_compute_network.vpc_network.id
}

# Allow inbound and outbound traffic necessary for Kubernetes + SSH + HTTP(S)
resource "google_compute_firewall" "cluster_rules" {
  name    = "k8s-cluster-firewall"
  network = google_compute_network.vpc_network.name

  allow {
    protocol = "tcp"
    ports = [
      "22",      # SSH
      "80",      # HTTP
      "443",     # HTTPS
      "6443",    # Kubernetes API server
      "10250",   # Kubelet API
      "30000-32767" # NodePort services
    ]
  }

  allow {
    protocol = "ipip" # Calico IP-in-IP encapsulation
  }

  source_ranges = ["0.0.0.0/0"]
  target_tags   = ["k8s-master", "k8s-worker"]
}

# Optional: allow internal communication within the cluster network
resource "google_compute_firewall" "internal" {
  name    = "k8s-internal"
  network = google_compute_network.vpc_network.name

  allow {
    protocol = "all"
  }

  source_ranges = ["10.10.0.0/16"]
  target_tags   = ["k8s-master", "k8s-worker"]
}
