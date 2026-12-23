{
  buildGoModule,
  makeWrapper,
  lib,
  poppler-utils,
  tesseract,
  imagemagick,
  src,
  ...
}:
buildGoModule {
  pname = "autran";
  version = "dev";
  inherit src;
  vendorHash = null;
  # Static, so the binary attached to each GitHub release runs outside Nix.
  env.CGO_ENABLED = 0;
  nativeBuildInputs = [ makeWrapper ];
  # autran runs these programs instead of linking their libraries.
  postInstall = ''
    wrapProgram $out/bin/autran \
      --prefix PATH : ${
        lib.makeBinPath [
          poppler-utils
          tesseract
          imagemagick
        ]
      }
  '';
  meta.mainProgram = "autran";
}
