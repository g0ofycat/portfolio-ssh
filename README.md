# portfolio-ssh

My portfolio, served over SSH. No shell, no password, no command execution —
connecting just launches the TUI.

## Local

```sh
make run                 # PORT=2222
ssh -p 2222 localhost
```

## Deploy

The app listens on `2222` by default so it never collides with `sshd` on `22`.

### systemd

```sh
sudo install -m 0755 portfolio-ssh /usr/local/bin/portfolio-ssh
sudo install -m 0644 deploy/portfolio-ssh.service /etc/systemd/system/portfolio-ssh.service
sudo useradd --system --home /var/lib/portfolio-ssh --shell /usr/sbin/nologin portfolio
sudo install -d -o portfolio -g portfolio -m 0700 /var/lib/portfolio-ssh
sudo systemctl daemon-reload
sudo systemctl enable --now portfolio-ssh
make fingerprint HOST_KEY_PATH=/var/lib/portfolio-ssh/host_key
```

### Docker

```sh
docker compose up -d --build
```

The container runs as UID 65532 with all capabilities dropped, a read-only
root filesystem, no-new-privileges, and memory/CPU limits. If you are
upgrading an existing `host_keys` volume that was created by the old
root-owned image, fix its ownership first:

```sh
docker run --rm -v <project>_host_keys:/data alpine sh -c 'chown -R 65532:65532 /data'
```

## Connect through Serveo

The public route is a Serveo tunnel: alias `rax` → `localhost:2222`, SSH user
`mov`. `103.134.177.169` does **not** accept direct connections for the
portfolio.

Pin the portfolio host key so a reclaimed Serveo alias cannot impersonate it:

```sh
printf 'rax ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIE5tm8F4WJKrekVkfPE7UXb5qEgU5NW1w/IderLS4wa9\n' >> ~/.ssh/known_hosts
```

Then:

```sh
ssh -tt -o StrictHostKeyChecking=yes \
  -o "ProxyCommand=ssh -o StrictHostKeyChecking=accept-new -W rax:22 serveo.net" \
  mov@rax
```

If outbound port 22 is blocked, use `ssh -p 443 -W rax:22 serveo.net` as the
`ProxyCommand` instead. Do not use `StrictHostKeyChecking=accept-new` for
`rax` itself — it is a free alias and can change hands.

Host key fingerprint:

```
SHA256:Y+dvT1mfuZ8Jf3ywhKB2xyBo2c60WI4ThHvlfRDPRoA
```

## Security notes

- PTY required; 2-minute idle and 15-minute absolute session timeouts.
- Structured connection logging with bounded logs.
- Session rate limit: 5/s with a burst of 20. All Serveo visitors arrive from
  `127.0.0.1`, so this is a shared budget, not a per-person limit.
- Container and systemd unit apply resource caps and filesystem hardening.
- Admin SSH is key-only on port `7272`; the portfolio itself is never exposed
  directly to the internet.
- Application hardening cannot stop a volumetric DDoS. That still depends on
  the VPS provider's upstream filtering.
