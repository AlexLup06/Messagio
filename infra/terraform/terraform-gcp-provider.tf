# Terraform google cloud multi tier deployment

# check how configure the provider here:
# https://www.terraform.io/docs/providers/google/index.html
provider "google" {
    credentials = file("../credentials/default-agisit-2526-website-1117011-0b26c8f42f6e.json")
    project = var.GCP_PROJECT_ID
    zone = var.GCP_ZONE
}
