set shell := ["bash", "-uc"]

start:
  docker build -t mgmt-messaging-app .
  docker run --rm --name mgmt-messaging-app --hostname mgmt-messaging-app -v "$(pwd):/root" -d mgmt

mgmt:
  docker exec -it mgmt-messaging-app bash
