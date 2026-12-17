{ lib, buildGo126Module, helper, revision, gtk3, webkitgtk_4_1, vulkan-loader, makeDesktopItem, copyDesktopItems }:

buildGo126Module (finalAttrs: {
  pname = "zockrad";
  version = "${lib.removeSuffix "\n" (builtins.readFile ../VERSION)}-unstable-${revision}";
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod ../go.sum ../ui ../scripts/tray.png ../LICENSE ../packaging/zockrad.asc ../testdata
      (lib.fileset.fileFilter (file: file.hasExt "go") ../.)
    ];
  };
  vendorHash = "sha256-O4nyl5ij8NuDUtjPdvQD4FmrU526umo00vNSOMN3vcI=";
  subPackages = [ "." ];
  tags = [ "noassets" ];
  env.CGO_ENABLED = 1;
  # WebKit and Vulkan are loaded with dlopen. Keep both in the runtime path.
  dontPatchELF = true;
  nativeBuildInputs = [ copyDesktopItems ];
  ldflags = [
    "-X=main.gtkSchemaDir=${gtk3}/share/gsettings-schemas/${gtk3.name}"
    "-X=main.version=${finalAttrs.version}"
    "-X=github.com/syncthing/syncthing/lib/build.Version=v2.2.0"
  ];
  overrideModAttrs = _: { name = "zockrad-go-modules"; };
  postConfigure = ''
    ldflags+=" -X=main.helperHash=$(sha256sum ${helper}/bin/zockrad-lan | cut -d' ' -f1)"
    export CGO_LDFLAGS="-Wl,-rpath,${lib.makeLibraryPath [ webkitgtk_4_1 vulkan-loader ]}"
  '';
  postInstall = ''
    mv "$out/bin/Zockrad" "$out/bin/zockrad"
    install -Dm644 ui/mark.svg "$out/share/icons/hicolor/scalable/apps/zockrad.svg"
  '';
  # The Go client pins this exact file by SHA-256. A separately substituted
  # Rust build can have different bytes at the same input-addressed store
  # path. Bundle the file after stripping so it travels intact with the pin.
  postFixup = ''
    install -m755 ${helper}/bin/zockrad-lan "$out/bin/zockrad-lan"
  '';
  doInstallCheck = true;
  installCheckPhase = ''
    test "$("$out/bin/zockrad" -version)" = "$version"
    test -f ${gtk3}/share/gsettings-schemas/${gtk3.name}/glib-2.0/schemas/gschemas.compiled
    test -f "$out/share/applications/org.zockrad.Zockrad.desktop"
    digest=$(sha256sum "$out/bin/zockrad-lan" | cut -d' ' -f1)
    grep -aFq "$digest" "$out/bin/zockrad"
    output=$("$out/bin/zockrad-lan" 2>&1 || true)
    grep -q 'Start from Zockrad' <<< "$output"
    rpath=$(patchelf --print-rpath "$out/bin/zockrad")
    [[ "$rpath" == *"${webkitgtk_4_1}/lib"* && "$rpath" == *"${vulkan-loader}/lib"* ]]
  '';
  desktopItems = [
    (makeDesktopItem {
      name = "org.zockrad.Zockrad";
      desktopName = "Zockrad";
      exec = "zockrad";
      icon = "zockrad";
      categories = [ "Game" ];
      startupWMClass = "zockrad";
    })
  ];
  meta = {
    description = "Desktop companion for LAN gaming events";
    homepage = "https://github.com/Zockrad/Zockrad";
    mainProgram = "zockrad";
    platforms = [ "x86_64-linux" "aarch64-linux" ];
    license = lib.licenses.mit;
  };
})
