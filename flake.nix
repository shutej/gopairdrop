{
  description = "gopairdrop — pure Go PairDrop client with terminal UI";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    gomod2nix.url = "github:nix-community/gomod2nix";
    gomod2nix.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs = {
    self,
    nixpkgs,
    flake-utils,
    gomod2nix,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (
      system: let
        pkgs = import nixpkgs {inherit system;};
        go = pkgs.go_1_26;
        gomod2nixPkg = gomod2nix.packages.${system}.default;
      in {
        devShells.default = pkgs.mkShell {
          name = "gopairdrop-dev-shell";

          packages = with pkgs; [
            go
            gopls
            delve
            golangci-lint
            govulncheck
            gotools
            gotestsum
            go-cover-treemap
            gomod2nixPkg
            # E2E test dependencies
            vhs
            ttyd
            ffmpeg
          ];
        };

        packages.default = gomod2nixPkg.buildGoApplication {
          pname = "gopairdrop";
          version = "0.1.0";
          src = ./.;
          modules = ./gomod2nix.toml;
        };
      }
    );
}
