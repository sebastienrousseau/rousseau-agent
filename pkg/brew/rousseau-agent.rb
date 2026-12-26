# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT

class RousseauAgent < Formula
  desc "Self-hosted governed AI agent daemon for regulated environments"
  homepage "https://rousseau-agent.com"
  url "https://github.com/sebastienrousseau/rousseau-agent/archive/refs/tags/v0.0.21.tar.gz"
  license any_of: ["Apache-2.0", "MIT"]
  head "https://github.com/sebastienrousseau/rousseau-agent.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = %W[
      -s -w
      -X github.com/sebastienrousseau/rousseau-agent/internal/cli.version=#{version}
    ]
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", "-trimpath", *std_go_args(output: bin/"rousseau", ldflags:), "./cmd/rousseau"
    generate_completions_from_executable(bin/"rousseau", "completion")
  end

  test do
    assert_match "rousseau", shell_output("#{bin}/rousseau version")
  end
end
