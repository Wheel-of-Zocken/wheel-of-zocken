{
  description = "Zockrad LAN party desktop client and controller";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  nixConfig = {
    extra-substituters = [ "https://zockrad.cachix.org" ];
    extra-trusted-public-keys = [ "zockrad.cachix.org-1:SVtea/dy/arKbA3EiLPCft+AlkRMUtYpIiuAE6FFvwg=" ];
  };

  outputs = { self, nixpkgs }:
    let
      forLinux = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" ];
    in {
      nixosModules.lan = import ./nix/lan-service.nix;
      packages = forLinux (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          helper = pkgs.callPackage ./nix/helper.nix { };
          zockrad = pkgs.callPackage ./nix/package.nix {
            inherit helper;
            revision = self.shortRev or "dirty";
          };
        in {
          inherit zockrad;
          zockrad-lan = helper;
          default = zockrad;
        });
    };
}
