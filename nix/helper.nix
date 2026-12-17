{ rustPlatform, protobuf }:

rustPlatform.buildRustPackage {
  pname = "zockrad-lan";
  version = (builtins.fromTOML (builtins.readFile ../overlay/Cargo.toml)).package.version;
  src = ../overlay;
  cargoHash = "sha256-S/UjCviCkHjv6M5bHftIu6JsjjPDy/srZehYder9B3s=";
  nativeBuildInputs = [ protobuf ];
  meta.platforms = [ "x86_64-linux" "aarch64-linux" ];
}
