{ rustPlatform, protobuf }:

rustPlatform.buildRustPackage {
  pname = "zockrad-lan";
  version = (builtins.fromTOML (builtins.readFile ../overlay/Cargo.toml)).package.version;
  src = ../overlay;
  cargoHash = "sha256-HQudIiWUSz8c1Ug/hxkyScR22zTUoxAn5PzMSJXyYiw=";
  nativeBuildInputs = [ protobuf ];
  meta.platforms = [ "x86_64-linux" "aarch64-linux" ];
}
