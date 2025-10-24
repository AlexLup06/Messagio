# AGISIT 2025 Project Report

**Group Number:** 47  
**Group Member:** Alexander Lupatsiy (IST1117011)

---

## Local Development

run `docker compose -f docker-compose.dev.yaml up` to start the containers in one terminal and `make dev` inside another.

This will start up the applicaiton which will be available on `localhost:3000`.

## Running production application on GCP

First make sure to create a serivce account on GCP with the role **Owner**. Copy the JSON token file into `/infra/credentials`. Next change `PROJECT_ID`,`REGION` and `KEY_FILE` inside the build script. Finally build and push the images by running `./scripts/build_and_push.sh` in the project root. You have now successfully uploaded the images to GCP artifact registry.

First run `just start` and `just mgmt`. Now you need to build the infrastructure on GCP by going into `infra/terraform` and running `terraform validate`,`terraform plan` and `terraform apply`. This will porvision the infrastructure and print the IPs of the master and the workers. Paste them into `infra/ansible/gcphost`.

To now set up the VMs and start the deployment first open up `infra/ansible/global_vars.cfg` and change the values according to yours. Now you can finally run `./scripts/run-full-ansible.sh` from the project root. I encoutered some ssh timeout issues. Just restart the playbook. This is just network issues. You have now successfully started the application and visit it on `http://<any-worker-node-ip>:30080` and check out grafana on `http://<any-worker-node-ip>:30300`.

---

## 📺 Project Videos

- **Uncut version (45 min)** – includes full infrastructure setup and deployment:  
  [https://youtu.be/5uFe-1PtRFQ](https://youtu.be/5uFe-1PtRFQ)
- **Cut version (9 min)** – short overview of the project:  
  [https://youtu.be/t1l7ggZTOSA](https://youtu.be/t1l7ggZTOSA)

---

## 🧠 Introduction

This project was developed for the AGISIT course to put into practice what we’ve learned about cloud infrastructure, automation, and containerization.  
The goal was to design and deploy a simple but functional web application using a **microservices architecture** on a **public cloud provider**.

I built an **instant messaging web app** where users can register, log in, and chat with others in private or group conversations.  
The backend was developed in **Go** using the **Gin framework**, and the frontend was built with **HTMX** and **Templ** to keep everything server-driven and lightweight.  
Data is stored in **PostgreSQL** databases managed through **GORM**.

For local development, I used **Docker Compose**, and for production, the system was deployed on a **self-hosted Kubernetes cluster** managed entirely with **Infrastructure as Code** tools.  
This project helped me understand how different technologies like Docker, Kubernetes, Terraform, and Ansible work together to create a scalable and reproducible system.

---

## 🏗️ Architecture

The system follows a **microservices architecture**, where each main component runs as an independent service.  
The user interacts with the app through the **Ingress Controller**, which routes incoming HTTP requests into the cluster.

### Core Services:

- **Gateway:** Handles authentication checks and routes traffic to the correct service.
- **Auth Service:** Manages login, registration, token validation, and refresh.
- **Frontend Service:** Handles user interactions and communicates with backend services via gRPC.
- **Messaging Service:** Manages conversations, messages, and participants stored in its own database.
- **Monitoring Stack:** Prometheus and Grafana for real-time system health visualization.

This architecture keeps the system modular, secure, and easy to scale or extend with new features.

---

## ⚙️ Tools and Technologies

### 🖥️ Web Stack

- **Backend:** Go with Gin framework
- **Frontend:** HTMX + Templ (server-driven SPA)
- **Database:** PostgreSQL with GORM ORM
- **Communication:** gRPC between services

Each service runs as a separate Go server that communicates internally through gRPC.

---

### 🐳 Docker

Docker is used to containerize all components for a consistent development environment.  
Each service runs in its own container, ensuring clean isolation and easy dependency management.

#### Containers

- `postgres-auth` – PostgreSQL for the Auth service
- `postgres-messaging` – PostgreSQL for the Messaging service
- `dev-frontend` – Node.js container for frontend development
- `backend-migrations` – Runs DB migrations before backend startup
- `auth` – Go service for authentication
- `messaging` – Go service for message storage and delivery
- `frontend` – Go frontend service (HTMX + Templ)
- `gateway` – API gateway for request routing and authentication

For **local development**, `docker-compose` orchestrates everything.  
For **production**, images are pushed to a registry and deployed via Kubernetes.

---

## ☁️ Infrastructure

Infrastructure provisioning is fully automated using **Terraform** and **Ansible**.

### Terraform creates:

- Kubernetes **Master Node** (control plane)
- Two **Worker Nodes** for workloads
- **VPC Network** and **Subnetwork**
- **Firewall rules** for cluster and external access
- **Persistent Disks**:
  - `postgres-auth-disk` – 2 GiB (Auth DB)
  - `postgres-messaging-disk` – 2 GiB (Messaging DB)
  - `grafana-disk` – 5 GiB (Monitoring data)

Once the infrastructure is provisioned, **Ansible** handles the setup:

- Installs dependencies
- Configures Kubernetes
- Deploys all services

Kubernetes then manages deployment, scaling, and load balancing across the cluster.

---

## 📊 Monitoring

For monitoring, I deployed **Prometheus** and **Grafana** using an Ansible playbook.  
Prometheus collects metrics from all services and nodes, while Grafana visualizes them through dashboards.  
Grafana is exposed via **NodePort 30300** and uses a **persistent volume** to store its configuration and dashboards.

Imported Grafana dashboards:

- **315** – Kubernetes Cluster Monitoring
- **1860** – Node Exporter Full
- **6417** – Prometheus 2.0 Overview
- **3662** – Kubernetes Pods Overview

This gives a clear view of system performance and helps quickly detect potential issues.

---

## 💾 Advanced Feature: Persistent State

To ensure data persistence, I implemented **Persistent Volumes (PVs)** with the **Google Cloud CSI driver** and **Terraform**.  
Three persistent disks were provisioned:

- 2 GiB for Auth DB
- 2 GiB for Messaging DB
- 5 GiB for Grafana

Each service uses a **Persistent Volume Claim (PVC)** to automatically attach the right disk.  
If a pod or node fails, Kubernetes reattaches the same volume, keeping data safe and consistent.

This makes the system fault-tolerant and ensures continuous service availability, even after restarts or rescheduling.

---

## ✅ Summary

This project demonstrates a full cloud-native deployment pipeline — from infrastructure provisioning with Terraform, configuration with Ansible, and container orchestration with Kubernetes, to monitoring and persistent data storage.  
It shows how automation and containerization can be combined to build a reliable, scalable, and maintainable microservices-based web application.

---
