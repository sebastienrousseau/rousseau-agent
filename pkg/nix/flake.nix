# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
{
  description = "rousseau-agent: self-hosted governed AI agent daemon";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in {
      packages = forAllSystems (pkgs: {
        default = pkgs.buildGoModule {
          pname = "rousseau-agent";
          version = "0.0.22";
          src = ../..;
          subPackages = [ "cmd/rousseau" ];
          vendorHash = null;
          env.CGO_ENABLED = "0";
          ldflags = [
            "-s"
            "-w"
            "-X github.com/sebastienrousseau/rousseau-agent/internal/cli.version=0.0.22"
          ];
          meta = with pkgs.lib; {
            description = "Self-hosted governed AI agent daemon for regulated environments";
            homepage = "https://rousseau-agent.com";
            license = with licenses; [ asl20 mit ];
            mainProgram = "rousseau";
          };
        };
      });
    };
}
