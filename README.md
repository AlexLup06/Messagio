# Cloud-Native Messaging Platform

This project is a personal exploration into building and deploying a highly available, microservices-based messaging application. The primary goal was to gain hands-on experience with modern DevOps practices, specifically focusing on Infrastructure as Code (IaC) with Terraform, automated configuration with Ansible, and container orchestration with Kubernetes on Google Cloud Platform (GCP).

## System Architecture

The application is built using a microservices approach to ensure modularity and independent scalability. Each service is written in Go and designed to handle specific domain logic:

* **Auth Service**: A centralized identity provider managing user registrations, JWT-based session handling, and credential storage. It supports extensible authentication methods, including 2FA.
* **Messaging Service**: The core engine for communication, handling the creation of conversation threads, participant management, and real-time message delivery.
* **Gateway Service**: Acts as the single point of entry for the system, providing a reverse proxy that routes traffic to the internal microservices while managing request validation.
* **Web Frontend**: A server-side rendered interface built with Go templates, using HTMX and Alpine.js to provide a dynamic, single-page application feel without the complexity of a heavy JavaScript framework.

## Infrastructure and Automation

The project emphasizes a fully automated deployment pipeline, moving from raw cloud resources to a functional cluster with minimal manual intervention.

### Infrastructure as Code (Terraform)
The underlying GCP environment is provisioned using Terraform. This includes the creation of a custom Virtual Private Cloud (VPC), subnets, and firewall rules. The compute layer consists of dedicated Virtual Machines for a Kubernetes control plane and worker nodes, with GCE Persistent Disks attached for stateful data storage.

### Configuration Management (Ansible)
Once the virtual hardware is provisioned, Ansible playbooks are used to:
* Bootstrap the Kubernetes cluster by installing Docker, Kubeadm, and Kubelet.
* Configure the networking layer using the Calico Container Network Interface (CNI).
* Set up the GCE Persistent Disk CSI driver to allow Kubernetes pods to dynamically claim cloud storage.
* Deploy the NGINX Ingress Controller to manage external HTTP(S) traffic.

### Containerization and Management
Every component is containerized using multi-stage Docker builds to ensure small, secure production images. To maintain a consistent development and deployment environment, a specialized "Management Container" is used. This container comes pre-loaded with the Google Cloud SDK, Terraform, and Ansible, ensuring that deployment commands work identically regardless of the host machine.

## Data Persistence

State is managed through two isolated PostgreSQL databases, with schema migrations handled by `sql-migrate`:
* **Auth Database**: Stores user profiles, hashed credentials, and active session tokens.
* **Messaging Database**: Stores the social graph (conversations and participants) and the full history of exchanged messages.

## Deployment Workflow

The workflow for this project follows a structured path:
1.  **Build**: Binaries are compiled and Docker images are pushed to the Google Artifact Registry.
2.  **Provision**: Terraform is initialized and applied to create the GCP infrastructure.
3.  **Bootstrap**: Ansible playbooks are executed against the newly created VMs to initialize the Kubernetes cluster.
4.  **Orchestrate**: Kubernetes manifests are applied to deploy the databases, microservices, and ingress rules into the cluster.
