{
  description = "autran, the CLI tool to OCR PDFs and convert them to epubs";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
        shellPackages = with pkgs; [
          go
          gopls
          gotools
          go-tools
          nixfmt

          poppler-utils
          tesseract
          imagemagick
          epubcheck
          readest
        ];
      in
      {
        packages = rec {
          autran = pkgs.callPackage ./nix/packages/autran/default.nix { src = self; };
          default = autran;
        };
        devShells = {
          default = pkgs.mkShell {
            buildInputs = shellPackages;
          };
          # Only what `go test` needs, so CI doesn't build or fetch the rest.
          ci = pkgs.mkShell {
            buildInputs = [ pkgs.go ];
          };
        };
      }
    );
}
