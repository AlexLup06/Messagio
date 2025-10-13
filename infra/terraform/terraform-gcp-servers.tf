###########  Workers #############
resource "google_compute_instance" "worker" {
  count = 2
  name  = "worker${count.index + 1}"
  machine_type = var.GCP_MACHINE_TYPE
  zone         = var.GCP_ZONE

  allow_stopping_for_update = true

  boot_disk {
    initialize_params {
      image = "ubuntu-2004-focal-v20240830"
    }
  }

  network_interface {
    # ✅ FIXED: use Terraform references instead of string literals
    network    = google_compute_network.vpc_network.id
    subnetwork = google_compute_subnetwork.vpc_subnet.id
    access_config {}
  }

  metadata = {
    ssh-keys = "ubuntu:${file("/root/.ssh/id_rsa.pub")}"
  }

  tags = ["cluster", "k8s-worker"]
}

###########  Master #############
resource "google_compute_instance" "master" {
  name         = "master"
  machine_type = var.GCP_MACHINE_TYPE_MASTER
  zone         = var.GCP_ZONE

  boot_disk {
    initialize_params {
      image = "ubuntu-2004-focal-v20240830"
    }
  }

  network_interface {
    # ✅ FIXED: use Terraform references instead of string literals
    network    = google_compute_network.vpc_network.id
    subnetwork = google_compute_subnetwork.vpc_subnet.id
    access_config {}
  }

  metadata = {
    ssh-keys = "ubuntu:${file("/root/.ssh/id_rsa.pub")}"
  }

  tags = ["cluster", "k8s-master"]
}
