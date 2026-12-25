# The images `make docker-build`, `make docker-build-temporal-server` and CI
# build. Release builds each image for two platforms from the same Dockerfiles.

variable "VERSION" {
  default = "local"
}

# Equal to the go.temporal.io/server version in temporal-server/go.mod. CI and
# `make docker-build-temporal-server` read it from there and set it; a bare
# `docker buildx bake temporal-server` leaves it empty and its tag invalid.
variable "TEMPORAL_VERSION" {
  default = ""
}

group "workers" {
  targets = ["worker-infra", "worker-fabric", "worker-fabric-shard"]
}

# Every worker passes the same VERSION, so their shared build stage is one step.
target "worker" {
  context = "."
  args = {
    VERSION = VERSION
  }
}

target "worker-infra" {
  inherits   = ["worker"]
  dockerfile = "cmd/workers/infra/Dockerfile"
  tags       = ["metacensus/worker-infra:local"]
}

target "worker-fabric" {
  inherits   = ["worker"]
  dockerfile = "cmd/workers/fabric/Dockerfile"
  tags       = ["metacensus/worker-fabric:local"]
}

target "worker-fabric-shard" {
  inherits   = ["worker"]
  dockerfile = "cmd/workers/shard/Dockerfile"
  tags       = ["metacensus/worker-fabric-shard:local"]
}

target "temporal-server" {
  context = "temporal-server"
  args = {
    TEMPORAL_VERSION = TEMPORAL_VERSION
  }
  tags = ["docker.io/metacensus/temporal-server:${TEMPORAL_VERSION}"]
}
