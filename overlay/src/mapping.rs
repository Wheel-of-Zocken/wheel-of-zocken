// EasyTier can map temporary hole-punch sockets after discovery. Invitations
// need the actual event listener before either participant knows a peer.
use anyhow::{Result, bail, ensure};
use igd_next::{PortMappingProtocol::UDP, aio::tokio::search_gateway};
use natpmp::{Protocol, Response, new_tokio_natpmp};
use std::net::{IpAddr, Ipv4Addr, SocketAddr};
use std::time::Duration;
use tokio::{
    net::UdpSocket,
    runtime::Runtime,
    sync::watch,
    task::JoinHandle,
    time::{sleep, timeout},
};

const LEASE: u32 = 120;

pub struct Mapping {
    current: watch::Receiver<Option<SocketAddr>>,
    task: JoinHandle<()>,
}
impl Mapping {
    pub fn start(runtime: &Runtime, port: u16) -> Self {
        let (tx, current) = watch::channel(None);
        let task = runtime.spawn(async move {
            loop {
                let (endpoint, retry) = match timeout(Duration::from_secs(3), pmp(port)).await {
                    Ok(Ok((external, lifetime))) => (Some(external), lifetime / 2),
                    _ => match timeout(Duration::from_secs(5), igd(port)).await {
                        Ok(Ok(external)) => {
                            (Some(external), Duration::from_secs((LEASE / 2).into()))
                        }
                        _ => (None, Duration::from_secs(30)),
                    },
                };
                if tx.send(endpoint).is_err() {
                    break;
                }
                sleep(retry).await;
            }
        });
        Self { current, task }
    }

    pub fn address(&self) -> Option<SocketAddr> {
        *self.current.borrow()
    }
}
impl Drop for Mapping {
    fn drop(&mut self) {
        // No permanent lease requests. Let the short lease expire rather
        // than deleting a port that a restarted session may have renewed.
        self.task.abort();
    }
}

fn public(ip: Ipv4Addr) -> bool {
    !ip.is_private()
        && !ip.is_loopback()
        && !ip.is_link_local()
        && !ip.is_multicast()
        && !ip.is_documentation()
        && !matches!(
            ip.octets(),
            [0, ..] | [100, 64..=127, ..] | [224..=255, ..] | [198, 18..=19, ..]
        )
}

async fn pmp(port: u16) -> Result<(SocketAddr, Duration)> {
    let mut client = new_tokio_natpmp().await?;
    client.send_public_address_request().await?;
    let Response::Gateway(gateway) = client.read_response_or_retry().await? else {
        bail!("No gateway")
    };
    let ip = *gateway.public_address();
    ensure!(public(ip), "No public IPv4");
    client
        .send_port_mapping_request(Protocol::UDP, port, port, LEASE)
        .await?;
    let Response::UDP(reply) = client.read_response_or_retry().await? else {
        bail!("No UDP mapping")
    };
    ensure!(
        reply.private_port() == port
            && reply.public_port() >= 1024
            && reply.lifetime().as_secs() >= 30,
        "Invalid lease"
    );
    Ok((
        SocketAddr::new(ip.into(), reply.public_port()),
        *reply.lifetime(),
    ))
}

async fn igd(port: u16) -> Result<SocketAddr> {
    let gateway = search_gateway(Default::default()).await?;
    let IpAddr::V4(ip) = gateway.get_external_ip().await? else {
        bail!("No IPv4")
    };
    ensure!(public(ip), "No public IPv4");
    let socket = UdpSocket::bind("0.0.0.0:0").await?;
    socket.connect(gateway.addr).await?;
    let local = SocketAddr::new(socket.local_addr()?.ip(), port);
    gateway.add_port(UDP, port, local, LEASE, "Zockrad").await?;
    Ok(SocketAddr::new(ip.into(), port))
}
