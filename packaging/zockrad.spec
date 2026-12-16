Name: zockrad
Version: %{appversion}
Release: 1
Summary: Zockrad LAN party companion
License: MIT AND LGPL-3.0-only
URL: https://github.com/Zockrad/Zockrad
AutoReqProv: no
%global debug_package %{nil}
%global __os_install_post %{nil}

%description
Desktop client and controller for LAN parties.

%install
mkdir -p "%{buildroot}"
cp -a "%{source_tree}/." "%{buildroot}/"

%files
/opt/zockrad
/usr/bin/zockrad
/usr/share/applications/zockrad.desktop
/usr/share/icons/hicolor/scalable/apps/zockrad.svg
