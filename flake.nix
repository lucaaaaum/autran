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

          poppler-utils
          tesseract
          imagemagick
          epubcheck
          readest
        ];
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "autran";
          version = "0.0.0-alfa";
          src = ./.;
          vendorHash = null;
          nativeBuildInput = with pkgs; [
            go
            gopls
            gotools
            go-tools

            poppler-utils
            tesseract
            imagemagick
          ];
        };

        devShells.default = pkgs.mkShell {
          buildInputs = shellPackages;
        };
      }
    );
}
