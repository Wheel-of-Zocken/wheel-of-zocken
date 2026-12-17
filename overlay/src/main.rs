// The helper owns one event interface. It has no management listener, shell
// command API, subnet routes, exit node, config-file input or persistent key.
mod broadcast;
mod mapping;
use anyhow::{Context, Result, ensure};
use easytier::{
    common::config::{
        ConfigFileControl, ConfigLoader, NetworkIdentity, PeerConfig, TomlConfigLoader,
        process_secure_mode_cfg,
    },
    instance_manager::NetworkInstanceManager,
    proto::{
        api::instance::{GenerateCredentialRequest, RevokeCredentialRequest},
        common::SecureModeConfig,
    },
};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    io::{BufRead, BufReader, Read, Write},
    net::{Ipv4Addr, TcpStream},
    time::Duration,
};
use uuid::Uuid;

#[derive(Default, Deserialize)]
#[serde(default, deny_unknown_fields)]
struct Request {
    op: String,
    network: String,
    key: String,
    address: String,
    endpoints: Vec<String>,
    host: bool,
    internet: bool,
    broadcast: bool,
    latency: bool,
    mtu: u16,
    port: u16,
    guest: String,
    ttl: u32,
}
fn config(r: &Request) -> Result<TomlConfigLoader> {
    ensure!(
        r.network.len() == 32 && r.network.bytes().all(|c| c.is_ascii_hexdigit()),
        "Invalid event"
    );
    ensure!(r.key.len() == 44, "Invalid key");
    let addr: Ipv4Addr = r.address.parse()?;
    ensure!(
        addr.octets()[0] == 10
            && (1..=254).contains(&addr.octets()[3])
            && r.host == (addr.octets()[3] == 1),
        "Invalid event IP"
    );
    ensure!(
        (1280..=1400).contains(&r.mtu) && r.port >= 1024 && r.endpoints.len() <= 10,
        "Invalid settings"
    );
    let cfg = TomlConfigLoader::default();
    let name = format!("woz-{}", r.network);
    cfg.set_network_identity(if r.host {
        NetworkIdentity::new(name, r.key.clone())
    } else {
        NetworkIdentity::new_credential(name)
    });
    cfg.set_secure_mode(Some(process_secure_mode_cfg(SecureModeConfig {
        enabled: true,
        local_private_key: (!r.host).then(|| r.key.clone()),
        local_public_key: None,
    })?));
    cfg.set_hostname(Some(format!("Zockrad-{}", addr.octets()[3])));
    cfg.set_ipv4(Some(format!("{addr}/24").parse()?));
    cfg.set_routes(Some(vec![]));
    cfg.set_listeners(vec![
        format!("udp://0.0.0.0:{}", r.port).parse()?,
        format!("tcp://0.0.0.0:{}", r.port).parse()?,
    ]);
    let mut peers = vec![];
    for endpoint in &r.endpoints {
        let p = PeerConfig {
            uri: endpoint.parse()?,
            peer_public_key: None,
        };
        let u = &p.uri;
        ensure!(
            matches!(u.scheme(), "udp" | "tcp")
                && u.host().is_some()
                && u.port().unwrap_or(0) >= 1024
                && u.username().is_empty()
                && u.password().is_none()
                && u.query().is_none()
                && u.fragment().is_none()
                && u.path().is_empty(),
            "Invalid peer"
        );
        peers.push(p);
    }
    cfg.set_peers(peers);
    let mut f = cfg.get_flags();
    f.default_protocol = "udp".into();
    f.enable_ipv6 = false;
    f.private_mode = true;
    f.disable_upnp = !(r.host && r.internet);
    f.relay_network_whitelist = String::new();
    f.mtu = r.mtu.into();
    f.latency_first = r.latency;
    f.enable_udp_broadcast_relay = cfg!(windows) && r.broadcast;
    if !cfg!(target_os = "macos") {
        f.dev_name = format!("woz{}", &r.network[..8]);
    }
    cfg.set_flags(f);
    Ok(cfg)
}

struct Session {
    manager: NetworkInstanceManager,
    runtime: tokio::runtime::Runtime,
    id: Option<Uuid>,
    host: bool,
    automatic: bool,
    mapping: Option<mapping::Mapping>,
    route: Option<broadcast::Route>,
    relay: Option<String>,
}
impl Session {
    fn stop(&mut self) -> Result<()> {
        self.mapping.take();
        self.route.take();
        self.relay = None;
        self.manager.retain_network_instance(vec![])?;
        self.id = None;
        Ok(())
    }
    fn handle(&mut self, r: Request) -> Result<Value> {
        match r.op.as_str() {
            "start" => {
                ensure!(self.id.is_none(), "Already connected");
                let cfg = config(&r)?;
                self.host = r.host;
                self.automatic = r.broadcast;
                self.id = Some(self.manager.run_network_instance(
                    cfg,
                    false,
                    ConfigFileControl::STATIC_CONFIG,
                )?);
                if r.host && r.internet {
                    self.mapping = Some(mapping::Mapping::start(&self.runtime, r.port));
                }
                Ok(json!({}))
            }
            "stop" => {
                self.stop()?;
                Ok(json!({}))
            }
            "status" => {
                let id = self.id.context("No session")?;
                let info = self
                    .runtime
                    .block_on(self.manager.get_network_info(&id))
                    .context("Network starting")?;
                if let Some(e) = info.error_msg {
                    anyhow::bail!("{e}")
                }
                let mut device = info.dev_name;
                let listening = info.my_node_info.as_ref().map(|node| {
                    node.listeners
                        .iter()
                        .any(|listener| listener.url.starts_with("udp://"))
                });
                // The configured adapter name can be empty on macOS, where the OS
                // selects an available utun number. Use the actual ready event.
                let mapped = self
                    .mapping
                    .as_ref()
                    .and_then(mapping::Mapping::address)
                    .map(|a| a.to_string());
                let mut relay = None;
                // EasyTier stores the newest event first and trims older entries.
                for entry in info.events.into_iter().rev() {
                    let Ok(item) = serde_json::from_str::<Value>(&entry) else {
                        continue;
                    };
                    let event = &item["event"];
                    if let Some(name) = event["TunDeviceReady"].as_str() {
                        device = name.into()
                    }
                    let result = &event["UdpBroadcastRelayStartResult"];
                    if let Some(error) = result["error"].as_str() {
                        relay = Some(format!("Broadcast: {error}"))
                    } else if result["capture_backend"].is_string() {
                        relay = Some("relay".to_string())
                    }
                }
                if relay.is_some() {
                    self.relay = relay;
                }
                let mut routing = if self.automatic { "pending" } else { "off" }.to_owned();
                if self.automatic && info.running && !device.is_empty() {
                    if self.route.is_none() {
                        match broadcast::Route::apply(&device) {
                            Ok(route) => self.route = Some(route),
                            Err(e) => routing = e.to_string(),
                        }
                    }
                    if self.route.is_some() {
                        routing = if cfg!(windows) {
                            self.relay.clone().unwrap_or_else(|| "pending".into())
                        } else {
                            "route".into()
                        };
                    }
                }
                let mut peers = Vec::new();
                for route in info.routes {
                    let Some(ip) = route.ipv4_addr else { continue };
                    let peer = info.peers.iter().find(|p| p.peer_id == route.peer_id);
                    // EasyTier may maintain both TCP and UDP to one peer. Report
                    // latency on its selected connection and traffic on both.
                    let default_id = peer
                        .and_then(|p| p.default_conn_id)
                        .map(|id| id.to_string());
                    let live = peer
                        .into_iter()
                        .flat_map(|p| &p.conns)
                        .filter(|c| !c.is_closed);
                    let direct = live
                        .clone()
                        .find(|c| Some(c.conn_id.as_str()) == default_id.as_deref())
                        .or_else(|| live.clone().next());
                    let stats = direct.and_then(|c| c.stats.as_ref());
                    let totals = live
                        .filter_map(|c| c.stats.as_ref())
                        .map(|s| (s.rx_bytes, s.tx_bytes))
                        .reduce(|(rx, tx), (r, t)| (rx + r, tx + t));
                    peers.push(json!({
                        "ip": ip.to_string().split('/').next(),
                        "direct": direct.is_some(),
                        "protocol": direct.and_then(|c| c.tunnel.as_ref()).map(|t| &t.tunnel_type),
                        "ms": stats.map(|s|s.latency_us as f64/1000.0),
                        "loss": direct.map(|c|100.0*c.loss_rate),
                        "rx": totals.map(|t|t.0), "tx": totals.map(|t|t.1)
                    }));
                }
                Ok(
                    json!({"device":device,"udpListening":listening,"mapped":mapped,"running":info.running,"routing":routing,"peers":peers}),
                )
            }
            "invite" | "revoke" => {
                ensure!(
                    self.host
                        && r.guest.len() == 16
                        && r.guest.bytes().all(|v| v.is_ascii_hexdigit()),
                    "Invalid guest"
                );
                let api = self
                    .manager
                    .get_instance_service(&self.id.context("No session")?)
                    .context("Network starting")?;
                let service = api.get_credential_manage_service();
                if r.op == "invite" {
                    ensure!((60..=86400).contains(&r.ttl), "Invalid lifetime");
                    let grant = self.runtime.block_on(service.generate_credential(
                        Default::default(),
                        GenerateCredentialRequest {
                            ttl_seconds: r.ttl as _,
                            credential_id: Some(r.guest),
                            reusable: Some(false),
                            ..Default::default()
                        },
                    ))?;
                    Ok(json!({"key":grant.credential_secret}))
                } else {
                    let result = self.runtime.block_on(service.revoke_credential(
                        Default::default(),
                        RevokeCredentialRequest {
                            credential_id: r.guest,
                            ..Default::default()
                        },
                    ))?;
                    ensure!(result.success, "Unknown guest");
                    Ok(json!({}))
                }
            }
            _ => anyhow::bail!("Unknown operation"),
        }
    }
}

fn main() -> Result<()> {
    let mut args = std::env::args().skip(1);
    let port: u16 = args.next().context("Start from Zockrad")?.parse()?;
    let nonce = args.next().context("Missing handshake")?;
    ensure!(
        nonce.len() == 64 && nonce.bytes().all(|c| c.is_ascii_hexdigit()),
        "Invalid handshake"
    );
    let mut socket = TcpStream::connect((Ipv4Addr::LOCALHOST, port))?;
    socket.set_read_timeout(Some(Duration::from_secs(45)))?;
    socket.set_write_timeout(Some(Duration::from_secs(5)))?;
    writeln!(socket, "{nonce}")?;
    let mut reader = BufReader::new(socket.try_clone()?);
    // A socket deadline cannot interrupt a stuck EasyTier RPC or shutdown.
    // Keep an independent supervisor outside both Tokio runtimes. Normal
    // loss of the client still takes the graceful shutdown path below.
    let (heartbeat, monitor) = std::sync::mpsc::channel::<u64>();
    std::thread::spawn(move || {
        let mut seconds = 30;
        loop {
            match monitor.recv_timeout(Duration::from_secs(seconds)) {
                Ok(next) => seconds = next,
                Err(std::sync::mpsc::RecvTimeoutError::Disconnected) => return,
                Err(std::sync::mpsc::RecvTimeoutError::Timeout) => std::process::exit(1),
            }
        }
    });
    let mut state = Session {
        manager: NetworkInstanceManager::new(),
        runtime: tokio::runtime::Builder::new_multi_thread()
            .worker_threads(2)
            .enable_all()
            .build()?,
        id: None,
        host: false,
        automatic: false,
        mapping: None,
        route: None,
        relay: None,
    };
    loop {
        heartbeat.send(55)?;
        let mut line = String::new();
        if reader.by_ref().take(16384).read_line(&mut line).is_err() || !line.ends_with('\n') {
            break;
        }
        heartbeat.send(15)?;
        let result = serde_json::from_str(&line)
            .map_err(anyhow::Error::from)
            .and_then(|r| state.handle(r));
        let reply = result.unwrap_or_else(|e| json!({"error":e.to_string()}));
        if writeln!(socket, "{reply}").is_err() {
            break;
        }
    }
    heartbeat.send(15)?;
    state.stop()
}
