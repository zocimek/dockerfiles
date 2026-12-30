// CI sets it from versions.sh.
variable "HOMEBOX_MCP_VERSION" {
  default = "dev"
}

variable "GIT_SHA" {
  default = "0000000"
}

group "default" {
  targets = ["image-local"]
}

target "image" {
  labels = {
    "org.opencontainers.image.source"   = "https://github.com/zocimek/dockerfiles"
    "org.opencontainers.image.revision" = GIT_SHA
    "org.opencontainers.image.version"  = HOMEBOX_MCP_VERSION
  }
}

target "image-local" {
  inherits = ["image"]
  output   = ["type=docker"]
  tags     = ["homebox-mcp:local"]
}

target "image-push" {
  inherits  = ["image"]
  platforms = ["linux/amd64"]
  output    = ["type=registry"]
  tags = [
    "ghcr.io/zocimek/homebox-mcp:${HOMEBOX_MCP_VERSION}",
    "ghcr.io/zocimek/homebox-mcp:sha-${substr(GIT_SHA, 0, 7)}",
  ]
}
