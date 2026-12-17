# Zockrad on NixOS

Add Zockrad to your system flake. Keep its pinned nixpkgs input so Nix requests the same store paths as CI.

```nix
inputs.zockrad.url = "github:Zockrad/Zockrad";
```

Pass `inputs` to your NixOS modules using `specialArgs = { inherit inputs; };`. Include this module on the gaming machine.

```nix
{ inputs, pkgs, ... }:
{
  environment.systemPackages = [
    inputs.zockrad.packages.${pkgs.stdenv.hostPlatform.system}.default
  ];

  nix.settings.substituters = [ "https://zockrad.cachix.org" ];
  nix.settings.trusted-public-keys = [
    "zockrad.cachix.org-1:SVtea/dy/arKbA3EiLPCft+AlkRMUtYpIiuAE6FFvwg="
  ];
}
```

Activate the cache settings before adding the package if you want the first rebuild to use Cachix. The signing key allows Nix to trust outputs signed by this cache. Omit both settings to build locally. Readers need no token.

Run `nix flake update zockrad` in your configuration and rebuild to upgrade. Use `zockrad -version` to see the pinned commit. Nix builds use the Git revision so the same source produces the same derivation locally and in CI, independently of GitHub's run number.

## Maintainers

Run `nix build -L .#zockrad` to build and test both components. The Rust helper is also available as `.#zockrad-lan`. When dependency locks change, use `lib.fakeHash` for the affected vendor hash in `nix/`, rebuild and verify the resulting hash before committing it.

CI tests both Linux architectures. Only pushes to the upstream main branch receive the cache-scoped `CACHIX_AUTH_TOKEN` during upload. To check a published commit, run `nix path-info --store https://zockrad.cachix.org "$(nix eval --raw .#zockrad.outPath)"` from its clean checkout.

## Optional LAN service

Import `inputs.zockrad.nixosModules.lan` on a host that has Zockrad in `environment.systemPackages`. Rebuild and choose **Virtuelles LAN → Dienst einrichten** to pair the desktop profile. The service stays inactive until paired. The module runs the current system package, so NixOS upgrades update the helper too.
