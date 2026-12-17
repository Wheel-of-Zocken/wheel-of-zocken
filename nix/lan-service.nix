# Optional. Registration still requires an explicit administrator action
# in the desktop app. The service follows the immutable flake package.
{ config, ... }:
{
  systemd.services.zockrad-lan = {
    description = "Zockrad virtual LAN";
    environment.HOME = "/var/lib/zockrad-lan";
    wantedBy = [ "multi-user.target" ];
    unitConfig.ConditionPathExists = "/var/lib/zockrad-lan/service.json";
    serviceConfig = {
      ExecStart = "/run/current-system/sw/bin/zockrad -lan-service";
      Restart = "on-failure";
      RestartSec = 3;
      NoNewPrivileges = true;
      ProtectHome = true;
      PrivateTmp = true;
      ProtectSystem = "strict";
      CapabilityBoundingSet = [ "CAP_NET_ADMIN" "CAP_NET_RAW" ];
    };
    restartTriggers = builtins.filter (p: (p.pname or "") == "zockrad") config.environment.systemPackages;
  };
}
