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
          tesseract4
          leptonica
          pkg-config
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
          ];
        };

        devShells.default = pkgs.mkShell {
          buildInputs = shellPackages;
          shellHook = ''
            # gosseract hardcodes "-llept", but nixpkgs' leptonica ships
            # libleptonica.so (no liblept.so). Shim a symlink so the
            # linker can resolve it.
            export AUTRAN_LIBSHIM_DIR="$PWD/.libshim"
            mkdir -p "$AUTRAN_LIBSHIM_DIR"
            ln -sf ${pkgs.leptonica}/lib/libleptonica.so "$AUTRAN_LIBSHIM_DIR/liblept.so"

            export CGO_CFLAGS="-I${pkgs.tesseract4}/include -I${pkgs.leptonica}/include"
            export CGO_LDFLAGS="-L$AUTRAN_LIBSHIM_DIR -L${pkgs.tesseract4}/lib -L${pkgs.leptonica}/lib"

            # runtime linker also needs to find libleptonica.so.6 / libtesseract.so.4
            export LD_LIBRARY_PATH="${pkgs.lib.makeLibraryPath [ pkgs.tesseract4 pkgs.leptonica ]}''${LD_LIBRARY_PATH:+:}$LD_LIBRARY_PATH"

            export TESSDATA_PREFIX="${pkgs.tesseract4}/share/tessdata"
          '';
        };
      }
    );
}
