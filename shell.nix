# Development environment: `nix-shell`, or `direnv allow` to load it automatically.
# To update nixpkgs: `nix flake metadata github:NixOS/nixpkgs/nixos-unstable --json`
# and copy `locked.rev` and `locked.narHash` below.
{
  pkgs ? import (fetchTarball {
    url = "https://github.com/NixOS/nixpkgs/archive/c555305170f8bdcc9d420912c04cdf3d6d61d08c.tar.gz";
    sha256 = "sha256-P2MPChVGraSc3Lt8RCUpTwu07reSinLxqmVV/rzq2io=";
  }) { },
}:

pkgs.mkShell {
  packages = [
    pkgs.nodejs_22
    pkgs.go
  ];
  ASTRO_TELEMETRY_DISABLED = "1";
}
