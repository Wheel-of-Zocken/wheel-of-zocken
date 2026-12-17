"""Developer benchmark for two real EasyTier adapters on one Linux machine.

Requires Python 3.12+, iproute2, iperf3, /dev/net/tun and user namespaces.
Run without sudo, e.g.
  python3 scripts/benchmark-lan.py overlay/target/release/zockrad-lan
"""
import argparse
import base64
import contextlib
import json
import os
import secrets
import socket
import subprocess
import time


def run(*cmd):
    subprocess.run(cmd, check=True, timeout=10)


@contextlib.contextmanager
def process(*cmd):
    with subprocess.Popen(cmd, stdout=subprocess.DEVNULL) as child:
        try:
            yield child
        finally:
            child.terminate()
            try:
                child.wait(timeout=3)
            except subprocess.TimeoutExpired:
                child.kill()


def setup(stack, delay):
    if os.geteuid() == 0:
        raise SystemExit("Run as a normal user")
    # Create both namespaces in this process before starting any helpers.
    uid, gid = os.getuid(), os.getgid()
    os.unshare(os.CLONE_NEWUSER | os.CLONE_NEWNET)
    for name, value in (("setgroups", "deny"), ("uid_map", f"0 {uid} 1"),
                        ("gid_map", f"0 {gid} 1")):
        with open("/proc/self/" + name, "w") as out:
            out.write(value)

    def namespace():
        fd = os.open("/proc/self/ns/net", os.O_RDONLY)
        stack.callback(os.close, fd)
        return fd

    host = namespace()
    os.unshare(os.CLONE_NEWNET)
    guest = namespace()
    # Keep one process in the guest so ip can move the other end by PID.
    child = stack.enter_context(process("sleep", "180"))
    os.setns(host)
    run("ip", "link", "add", "v1", "type", "veth", "peer", "name", "v2")
    run("ip", "link", "set", "v2", "netns", str(child.pid))
    for i, ns in enumerate((host, guest), 1):
        os.setns(ns)
        run("ip", "link", "set", "lo", "up")
        run("ip", "addr", "add", f"192.0.2.{i}/24", "dev", f"v{i}")
        run("ip", "link", "set", f"v{i}", "up")
        if delay:
            run("tc", "qdisc", "add", "dev", f"v{i}", "root", "netem",
                "delay", f"{delay}ms")
    return host, guest


def start(stack, args, network, index, key):
    nonce = secrets.token_hex(32)
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        listener.listen(1)
        listener.settimeout(10)
        stack.enter_context(process(args.helper, str(listener.getsockname()[1]), nonce))
        conn = stack.enter_context(listener.accept()[0])
    conn.settimeout(10)
    reader = stack.enter_context(conn.makefile("rb"))
    if reader.readline().decode().strip() != nonce:
        raise RuntimeError("Helper handshake failed")

    def call(op, **fields):
        conn.sendall((json.dumps(dict(op=op, **fields)) + "\n").encode())
        reply = json.loads(reader.readline())
        if reply.get("error"):
            raise RuntimeError(reply["error"])
        return reply

    protocols = ["udp", "tcp"] if args.transport == "auto" else [args.transport]
    endpoints = [p + "://192.0.2.1:19777" for p in protocols]
    call("start", network=network, address=f"10.77.42.{index}", host=index == 1,
         port=19777, mtu=args.mtu, key=key, broadcast=False, latency=True,
         endpoints=[] if index == 1 else endpoints)
    for _ in range(60):
        time.sleep(0.2)
        status = call("status")
        if status.get("running") and status.get("device"):
            return call
    raise TimeoutError("Adapter startup")


def benchmark(stack, args):
    a, b = setup(stack, args.delay)
    network = secrets.token_hex(16)
    os.setns(a)
    host = start(stack, args, network, 1, base64.b64encode(os.urandom(32)).decode())
    invite = host("invite", guest=secrets.token_hex(8), ttl=120)
    os.setns(b)
    guest = start(stack, args, network, 2, invite["key"])
    stack.enter_context(process("iperf3", "-s", "-B", "10.77.42.2"))
    os.setns(a)
    for _ in range(60):
        time.sleep(0.2)
        if host("status").get("peers") and guest("status").get("peers"):
            break
    else:
        raise TimeoutError("Peer discovery")
    time.sleep(3)
    for flags in (["-P", "1"], ["-P", "4"], ["-u", "-b", "300M", "-l", "1100"]):
        data = subprocess.check_output(
            ["iperf3", "-c", "10.77.42.2", "-J", "-t", "3", "--connect-timeout", "3000",
             *flags], timeout=18)
        end = json.loads(data)["end"]
        rx = end["sum_received"]
        peer = host("status")["peers"][0]
        print(" ".join(flags), peer.get("protocol", "?"),
              round(rx["bits_per_second"] / 1e6, 2), "Mbit/s",
              "loss %", rx.get("lost_percent", "-"),
              "retransmissions", end["sum_sent"].get("retransmits", "-"))
    guest("stop")
    host("stop")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("helper")
    parser.add_argument("--mtu", type=int, default=1360)
    parser.add_argument("--delay", type=int, default=0, help="one-way delay in ms")
    parser.add_argument("--transport", choices=["auto", "udp", "tcp"], default="auto")
    with contextlib.ExitStack() as stack:
        benchmark(stack, parser.parse_args())
