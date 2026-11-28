{
  description = "deck-dimmer: dim an Elgato Stream Deck while the Mac is locked";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs { inherit system; };
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            # Go toolchain + editor tooling
            go
            gopls
            delve
            golangci-lint
            ginkgo

            # Task runner
            go-task

            # pre-commit and the hooks it runs (talisman is not in nixpkgs;
            # pre-commit builds it for its hook)
            pre-commit
            yamllint
            markdownlint-cli
            commitizen
          ];
        };
      });
}
