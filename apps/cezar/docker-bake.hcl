variable "CEZAR_VERSION" {
  // renovate: datasource=npm depName=@open-mercato/cezar
  default = "0.15.0"
}

variable "CLAUDE_CODE_VERSION" {
  // renovate: datasource=npm depName=@anthropic-ai/claude-code
  default = "2.1.296"
}

variable "CODEX_VERSION" {
  // renovate: datasource=npm depName=@openai/codex
  default = "0.162.1"
}

variable "GIT_SHA" {
  default = "0000000"
}

group "default" {
  targets = ["image-local"]
}

target "image" {
  args = {
    CEZAR_VERSION       = CEZAR_VERSION
    CLAUDE_CODE_VERSION = CLAUDE_CODE_VERSION
    CODEX_VERSION       = CODEX_VERSION
  }
  labels = {
    "org.opencontainers.image.source"   = "https://github.com/zocimek/dockerfiles"
    "org.opencontainers.image.revision" = GIT_SHA
    "org.opencontainers.image.version"  = CEZAR_VERSION
  }
  secret = ["id=github_token,env=GITHUB_TOKEN"]
}

target "image-local" {
  inherits = ["image"]
  output   = ["type=docker"]
  tags     = ["cezar:local"]
}

target "image-push" {
  inherits  = ["image"]
  platforms = ["linux/amd64"]
  output    = ["type=registry"]
  tags = [
    "ghcr.io/zocimek/cezar:${CEZAR_VERSION}",
    "ghcr.io/zocimek/cezar:sha-${substr(GIT_SHA, 0, 7)}",
  ]
}
