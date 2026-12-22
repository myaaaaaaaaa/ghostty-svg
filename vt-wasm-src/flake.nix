{
  description = "Slim freestanding wasm32 build of libghostty-vt using overridden nixpkgs#libghostty-vt";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};

          # Override nixpkgs' libghostty-vt to build a slim wasm32-freestanding
          # static archive and install its public C headers into $dev/include.
          libghostty-vt-wasm =
            (pkgs.libghostty-vt.override {
              optimize = "ReleaseSmall";
              simd = false;
            }).overrideAttrs
              (old: {
                pname = "libghostty-vt-wasm";

                # Keep nixpkgs' -Dcpu=baseline so Ghostty's Config.zig does not
                # auto-enable wasm simd128 (better compatibility with runtimes
                # like wasm2go).
                zigBuildFlags = old.zigBuildFlags ++ [
                  "-Dtarget=wasm32-freestanding"
                  "-Dvt-features=-all,+grid-introspection"
                ];

                # On wasm32-freestanding, Ghostty skips installing headers,
                # pkg-config files, and CMake config files.
                postInstall = ''
                  mkdir -p "$dev/lib" "$dev/include"
                  mv "$out/lib/libghostty-vt.a" "$dev/lib/"
                  cp -r include/ghostty "$dev/include/"
                '';
                postFixup = "";
              });

          ghostty-vt-slim = pkgs.stdenvNoCC.mkDerivation {
            pname = "ghostty-vt-slim";
            version = "0.1.0";
            src = pkgs.lib.fileset.toSource {
              root = ./.;
              fileset = pkgs.lib.fileset.unions [
                ./main.c
              ];
            };

            nativeBuildInputs = [ pkgs.zig_0_17 ];

            dontConfigure = true;
            buildPhase = ''
              runHook preBuild
              export ZIG_GLOBAL_CACHE_DIR="$TMPDIR/zig-cache"
              zig build-exe main.c \
                -target wasm32-freestanding \
                -mcpu baseline \
                -Osmall \
                -fno-entry \
                -DGHOSTTY_STATIC \
                -I${libghostty-vt-wasm.dev}/include \
                ${libghostty-vt-wasm.dev}/lib/libghostty-vt.a \
                -femit-bin="$out"
              runHook postBuild
            '';
            dontInstall = true;
            dontFixup = true;
          };
        in
        {
          default = ghostty-vt-slim;
          inherit libghostty-vt-wasm;
        }
      );

      apps = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          wasm = self.packages.${system}.default;
        in
        {
          default = {
            type = "app";
            program = "${pkgs.writeShellScript "copy-ghostty-vt-slim" ''
              set -euo pipefail
              out="''${1:-ghostty-vt-slim.wasm}"
              ${pkgs.coreutils}/bin/install -m 0644 "${wasm}" "$out"
            ''}";
          };
        }
      );
    };
}
