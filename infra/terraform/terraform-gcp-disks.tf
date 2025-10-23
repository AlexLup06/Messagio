resource "google_compute_disk" "postgres_auth" {
  name  = "postgres-auth-disk"
  type  = "pd-standard"
  zone  = "europe-west1-b"
  size  = 2

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_compute_disk" "postgres_messaging" {
  name  = "postgres-messaging-disk"
  type  = "pd-standard"
  zone  = "europe-west1-b"
  size  = 2

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_compute_disk" "grafana" {
  name  = "grafana-disk"
  type  = "pd-standard"
  zone  = "europe-west1-b"
  size  = 5  # or whatever you need in GiB

  lifecycle {
    prevent_destroy = true
  }
}