{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      forAllSystems =
        f:
        nixpkgs.lib.genAttrs [
          "x86_64-linux"
          "aarch64-linux"
          "x86_64-darwin"
          "aarch64-darwin"
        ] (system: f system nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (
        _: pkgs:
        let
          libghostty-vt =
            (pkgs.libghostty-vt.override {
              optimize = "ReleaseSmall";
              simd = false;
            }).overrideAttrs
              (old: {
                outputs = [ "out" ];
                # Keep nixpkgs' -Dcpu=baseline so Ghostty's Config.zig does not
                # auto-enable wasm simd128 (unsupported by wasm2go).
                zigBuildFlags = old.zigBuildFlags ++ [
                  "-Dtarget=wasm32-freestanding"
                  "-Dvt-features=-all,+grid-introspection"
                ];
                postInstall = "";
                postFixup = "";
              });
        in
        {
          default =
            pkgs.runCommand "ghostty-vt-slim.wasm"
              {
                nativeBuildInputs = libghostty-vt.nativeBuildInputs;
              }
              ''
                ZIG_GLOBAL_CACHE_DIR="$TMPDIR" zig build-exe ${./main.c} \
                  -target wasm32-freestanding \
                  -mcpu baseline \
                  -Osmall \
                  -fno-entry \
                  -DGHOSTTY_STATIC \
                  -I${libghostty-vt.src}/include \
                  ${libghostty-vt}/lib/libghostty-vt.a \
                  -femit-bin="$out"
              '';
        }
      );

      apps = forAllSystems (
        system: pkgs: {
          default = {
            type = "app";
            program = "${pkgs.writeShellScript "copy-ghostty-vt-slim" ''
              ${pkgs.coreutils}/bin/install -m 0644 ${self.packages.${system}.default} "''${1:-ghostty-vt-slim.wasm}"
            ''}";
          };
        }
      );
    };
}
