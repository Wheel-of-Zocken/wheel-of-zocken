use anyhow::{Result, ensure};
#[cfg(unix)]
use std::process::Command;

pub struct Route(String);
impl Route {
    pub fn apply(dev: &str) -> Result<Self> {
        ensure!(
            !dev.is_empty() && dev.len() < 32 && dev.bytes().all(|c| c.is_ascii_alphanumeric()),
            "Ungültiger Adapter"
        );
        #[cfg(unix)]
        {
            let output = command(dev, "add")?.output()?;
            ensure!(
                output.status.success(),
                "Broadcast-Route: {}",
                String::from_utf8_lossy(&output.stderr).trim()
            );
        }
        Ok(Self(dev.into()))
    }
}
// Only add a route owned by this adapter. Never overwrite another route.
// The kernel also drops the route when the temporary TUN disappears.
#[cfg(target_os = "linux")]
fn command(dev: &str, op: &str) -> Result<Command> {
    let ip = [
        "/usr/sbin/ip",
        "/sbin/ip",
        "/usr/bin/ip",
        "/run/current-system/sw/bin/ip",
    ]
    .into_iter()
    .find(|p| std::path::Path::new(p).exists())
    .ok_or_else(|| anyhow::anyhow!("iproute2 fehlt"))?;
    let mut c = Command::new(ip);
    c.args([
        "route",
        op,
        "broadcast",
        "255.255.255.255/32",
        "dev",
        dev,
        "table",
        "local",
        "proto",
        "static",
    ]);
    Ok(c)
}
#[cfg(target_os = "macos")]
fn command(dev: &str, op: &str) -> Result<Command> {
    let mut c = Command::new("/sbin/route");
    c.args([
        "-n",
        if op == "del" { "delete" } else { "add" },
        "-host",
        "255.255.255.255",
        "-interface",
        dev,
    ]);
    Ok(c)
}
impl Drop for Route {
    fn drop(&mut self) {
        #[cfg(unix)]
        if let Ok(mut c) = command(&self.0, "del") {
            let _ = c.output();
        }
    }
}
